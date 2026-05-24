package routexlimport

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/grando/routeXL-import/internal/parser"
)

func sanitizeValue(raw string, wrapper parser.WrapperContext, mode SanitizeMode, trimValues bool, warnings *[]Warning, field string, rowIdx int) string {
	v := raw
	orig := v

	if trimValues {
		trimmed := strings.TrimSpace(v)
		if trimmed != v && len(*warnings) < 1000 {
			*warnings = append(*warnings, Warning{
				RowIndex:      rowIdx,
				Field:         field,
				Code:          WarningTrimmedWhitespace,
				Message:       fmt.Sprintf("whitespace trimmed from field %q", field),
				OriginalValue: v,
				FinalValue:    trimmed,
			})
		}
		v = trimmed
	}

	switch mode {
	case SanitizeNone:
		return v
	case SanitizeBasic:
		v = sanitizeBasic(v, wrapper, field, rowIdx, orig, warnings)
	case SanitizeStrict:
		v = sanitizeStrict(v, field, rowIdx, orig, warnings)
	}

	return v
}

func sanitizeBasic(v string, wrapper parser.WrapperContext, field string, rowIdx int, orig string, warnings *[]Warning) string {
	var toRemove string
	switch wrapper {
	case parser.WrapperName:
		toRemove = "@"
	case parser.WrapperServiceTime:
		toRemove = "()"
	case parser.WrapperComment:
		toRemove = "{}"
	case parser.WrapperDemand:
		toRemove = "^"
	case parser.WrapperHeading:
		toRemove = "*"
	default:
		toRemove = "\n\r"
	}

	if toRemove != "" {
		cleaned := removeChars(v, toRemove)
		cleaned = collapseSpaces(cleaned)
		if cleaned != v {
			addWarning(warnings, Warning{
				RowIndex:      rowIdx,
				Field:         field,
				Code:          WarningSanitizedReservedCharacter,
				Message:       fmt.Sprintf("reserved RouteXL delimiters were removed from field %q", field),
				OriginalValue: orig,
				FinalValue:    cleaned,
			})
			v = cleaned
		}
	}
	return v
}

func sanitizeStrict(v string, field string, rowIdx int, orig string, warnings *[]Warning) string {
	allDelimiters := "@(){}^*<>\n\r\t"
	cleaned := replaceDelimitersWithSpace(v, allDelimiters)
	cleaned = strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) && r != ' ' {
			return -1
		}
		if r == '\t' {
			return ' '
		}
		return r
	}, cleaned)

	var b strings.Builder
	prevSpace := false
	for _, r := range cleaned {
		if r == ' ' {
			if prevSpace {
				continue
			}
			prevSpace = true
		} else {
			prevSpace = false
		}
		b.WriteRune(r)
	}
	cleaned = b.String()

	if cleaned != v || cleaned != orig {
		addWarning(warnings, Warning{
			RowIndex:      rowIdx,
			Field:         field,
			Code:          WarningSanitizedReservedCharacter,
			Message:       fmt.Sprintf("strict sanitization applied to field %q", field),
			OriginalValue: orig,
			FinalValue:    cleaned,
		})
	}
	return cleaned
}

func replaceDelimitersWithSpace(s, chars string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune(chars, r) {
			b.WriteRune(' ')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func removeChars(s, chars string) string {
	var b strings.Builder
	for _, r := range s {
		if !strings.ContainsRune(chars, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func addWarning(warnings *[]Warning, w Warning) {
	if len(*warnings) >= 1000 {
		return
	}
	*warnings = append(*warnings, w)
}

func anyToString(v any) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case int:
		return strconv.Itoa(val)
	case int8:
		return strconv.FormatInt(int64(val), 10)
	case int16:
		return strconv.FormatInt(int64(val), 10)
	case int32:
		return strconv.FormatInt(int64(val), 10)
	case int64:
		return strconv.FormatInt(val, 10)
	case uint:
		return strconv.FormatUint(uint64(val), 10)
	case uint8:
		return strconv.FormatUint(uint64(val), 10)
	case uint16:
		return strconv.FormatUint(uint64(val), 10)
	case uint32:
		return strconv.FormatUint(uint64(val), 10)
	case uint64:
		return strconv.FormatUint(val, 10)
	case float32:
		return strconv.FormatFloat(float64(val), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(val)
	case []byte:
		return string(val)
	default:
		return fmt.Sprintf("%v", val)
	}
}
