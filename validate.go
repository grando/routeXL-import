package routexlimport

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/grando/routeXL-import/internal/parser"
)

type renderInfo struct {
	field        string
	rawValue     any
	sanitizedVal string
	wrapper      parser.WrapperContext
}

func validateGeneratedLine(
	output string,
	infos []renderInfo,
	nodes []parser.Node,
	rowIdx int,
	opts Options,
) ([]Warning, []error) {
	var warnings []Warning
	var errs []error

	if strings.Contains(output, "\n") || strings.Contains(output, "\r") {
		errs = append(errs, &ValidationError{
			RowIndex: rowIdx,
			Message:  "generated line contains newline characters",
		})
	}

	if strings.TrimSpace(output) == "" {
		if opts.SkipEmptyLines {
			if opts.CollectWarnings {
				warnings = append(warnings, Warning{
					RowIndex: rowIdx,
					Code:     WarningSkippedEmptyLine,
					Message:  "skipped empty generated line",
				})
			}
		} else {
			errs = append(errs, &ValidationError{
				RowIndex: rowIdx,
				Message:  "generated line is empty",
			})
		}
	}

	if opts.ValidationMode == ValidateNone {
		return warnings, nil
	}

	for _, info := range infos {
		val := info.sanitizedVal
		raw := info.rawValue
		switch info.wrapper {
		case parser.WrapperServiceTime:
			n, err := strconv.Atoi(val)
			if err != nil || n < 0 {
				msg := fmt.Sprintf("service time %q is not a non-negative integer", val)
				if opts.ValidationMode == ValidateStrict {
					errs = append(errs, &ValidationError{
						RowIndex: rowIdx,
						Field:    info.field,
						Value:    val,
						Message:  msg,
					})
				} else if opts.CollectWarnings {
					warnings = append(warnings, Warning{
						RowIndex:      rowIdx,
						Field:         info.field,
						Code:          WarningInvalidButCoercedValue,
						Message:       msg,
						OriginalValue: anyToString(raw),
						FinalValue:    val,
					})
				}
			}
		case parser.WrapperHeading:
			n, err := strconv.ParseFloat(val, 64)
			if err != nil || n < 0 || n > 360 {
				msg := fmt.Sprintf("heading %q is not a valid angle (0-360)", val)
				if opts.ValidationMode == ValidateStrict {
					errs = append(errs, &ValidationError{
						RowIndex: rowIdx,
						Field:    info.field,
						Value:    val,
						Message:  msg,
					})
				} else if opts.CollectWarnings {
					warnings = append(warnings, Warning{
						RowIndex:      rowIdx,
						Field:         info.field,
						Code:          WarningInvalidButCoercedValue,
						Message:       msg,
						OriginalValue: anyToString(raw),
						FinalValue:    val,
					})
				}
			}
		}
	}

	twPairs := timeWindowPairs(nodes)
	for _, pair := range twPairs {
		readyStr := findSanitizedValue(infos, pair.readyField)
		dueStr := findSanitizedValue(infos, pair.dueField)
		if readyStr == "" && dueStr == "" {
			continue
		}
		if !isValidTime(readyStr) || !isValidTime(dueStr) {
			msg := fmt.Sprintf("time window values %q / %q must be HH:MM format", readyStr, dueStr)
			if opts.ValidationMode == ValidateStrict {
				errs = append(errs, &ValidationError{
					RowIndex: rowIdx,
					Field:    pair.readyField + "+" + pair.dueField,
					Value:    readyStr + ">>" + dueStr,
					Message:  msg,
				})
			} else if opts.CollectWarnings {
				warnings = append(warnings, Warning{
					RowIndex: rowIdx,
					Field:    pair.readyField + "+" + pair.dueField,
					Code:     WarningInvalidButCoercedValue,
					Message:  msg,
				})
			}
			continue
		}
		if !opts.AllowOvernightTimeWindow {
			if cmpTimes(readyStr, dueStr) > 0 {
				msg := fmt.Sprintf("due time %q is earlier than ready time %q", dueStr, readyStr)
				errs = append(errs, &ValidationError{
					RowIndex: rowIdx,
					Field:    pair.readyField + "+" + pair.dueField,
					Value:    readyStr + ">>" + dueStr,
					Message:  msg,
				})
			}
		}
	}

	coordPairs := coordinatePairs(nodes)
	for _, pair := range coordPairs {
		latStr := findSanitizedValue(infos, pair.latField)
		lngStr := findSanitizedValue(infos, pair.lngField)
		for _, s := range []struct {
			val   string
			field string
		}{{latStr, pair.latField}, {lngStr, pair.lngField}} {
			if s.val == "" {
				continue
			}
			if !hasMinDecimalPlaces(s.val, 4) {
				msg := fmt.Sprintf("coordinate %q must have at least 4 decimal places", s.val)
				if opts.ValidationMode == ValidateStrict {
					errs = append(errs, &ValidationError{
						RowIndex: rowIdx,
						Field:    s.field,
						Value:    s.val,
						Message:  msg,
					})
				} else if opts.CollectWarnings {
					warnings = append(warnings, Warning{
						RowIndex: rowIdx,
						Field:    s.field,
						Code:     WarningInvalidButCoercedValue,
						Message:  msg,
					})
				}
			}
		}
	}

	return warnings, errs
}

func findSanitizedValue(infos []renderInfo, field string) string {
	for _, info := range infos {
		if info.field == field {
			return info.sanitizedVal
		}
	}
	return ""
}

type twPair struct {
	readyField string
	dueField   string
}

func timeWindowPairs(nodes []parser.Node) []twPair {
	var pairs []twPair
	for i := 0; i < len(nodes)-2; i++ {
		p1, ok1 := nodes[i].(*parser.PlaceholderNode)
		t, ok2 := nodes[i+1].(*parser.TextNode)
		p2, ok3 := nodes[i+2].(*parser.PlaceholderNode)
		if ok1 && ok2 && ok3 && t.Text == ">>" {
			pairs = append(pairs, twPair{readyField: p1.Field, dueField: p2.Field})
		}
	}
	for _, n := range nodes {
		if o, ok := n.(*parser.OptionalBlockNode); ok {
			pairs = append(pairs, timeWindowPairs(o.Children)...)
		}
	}
	return pairs
}

type coordPair struct {
	latField string
	lngField string
}

func coordinatePairs(nodes []parser.Node) []coordPair {
	var pairs []coordPair
	for i := 0; i < len(nodes)-2; i++ {
		p1, ok1 := nodes[i].(*parser.PlaceholderNode)
		t, ok2 := nodes[i+1].(*parser.TextNode)
		p2, ok3 := nodes[i+2].(*parser.PlaceholderNode)
		if ok1 && ok2 && ok3 && strings.TrimSpace(t.Text) == "," {
			low1 := strings.ToLower(p1.Field)
			low2 := strings.ToLower(p2.Field)
			if (strings.Contains(low1, "lat") && (strings.Contains(low2, "lng") || strings.Contains(low2, "lon"))) ||
				(strings.Contains(low2, "lat") && (strings.Contains(low1, "lng") || strings.Contains(low1, "lon"))) {
				var latField, lngField string
				if strings.Contains(low1, "lat") {
					latField = p1.Field
					lngField = p2.Field
				} else {
					latField = p2.Field
					lngField = p1.Field
				}
				pairs = append(pairs, coordPair{latField: latField, lngField: lngField})
			}
		}
	}
	for _, n := range nodes {
		if o, ok := n.(*parser.OptionalBlockNode); ok {
			pairs = append(pairs, coordinatePairs(o.Children)...)
		}
	}
	return pairs
}

func isValidTime(s string) bool {
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return false
	}
	h, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || h < 0 || h > 23 {
		return false
	}
	m, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || m < 0 || m > 59 {
		return false
	}
	return true
}

func cmpTimes(a, b string) int {
	ha, _ := strconv.Atoi(a[:2])
	ma, _ := strconv.Atoi(a[3:])
	hb, _ := strconv.Atoi(b[:2])
	mb, _ := strconv.Atoi(b[3:])
	if ha != hb {
		return ha - hb
	}
	return ma - mb
}

func hasMinDecimalPlaces(s string, min int) bool {
	dot := strings.LastIndex(s, ".")
	if dot == -1 {
		return false
	}
	return len(s)-dot-1 >= min
}

func isPresent(key string, row map[string]any, trimValues bool) bool {
	v, ok := row[key]
	if !ok {
		return false
	}
	if v == nil {
		return false
	}
	switch val := v.(type) {
	case bool:
		return val
	case string:
		if trimValues {
			return strings.TrimSpace(val) != ""
		}
		return val != ""
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return true
	default:
		s := anyToString(v)
		if trimValues {
			return strings.TrimSpace(s) != ""
		}
		return s != ""
	}
}
