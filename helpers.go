package routexlimport

import (
	"fmt"
	"strconv"

	"github.com/grando/routeXL-import/internal/parser"
)

func formatDemand(sanitized string, format DemandFormat) string {
	switch format {
	case DemandFormatDecimalDot:
		return convertDecimal(sanitized, ',', '.')
	case DemandFormatDecimalComma:
		return convertDecimal(sanitized, '.', ',')
	default:
		return sanitized
	}
}

// Name returns a RouteXL name field: @value@.
func Name(value any, opts Options) (string, []Warning, error) {
	opts = normalizeOptions(opts)
	raw := anyToString(value)
	var warnings []Warning
	sanitized := sanitizeValue(raw, parser.WrapperName, opts.SanitizeMode, opts.TrimValues, &warnings, "name", -1)
	return "@" + sanitized + "@", warnings, nil
}

// ServiceTime returns a RouteXL service time field: (minutes).
func ServiceTime(minutes any, opts Options) (string, []Warning, error) {
	opts = normalizeOptions(opts)
	raw := anyToString(minutes)
	var warnings []Warning
	sanitized := sanitizeValue(raw, parser.WrapperServiceTime, opts.SanitizeMode, opts.TrimValues, &warnings, "service_time", -1)
	if opts.ValidationMode != ValidateNone {
		n, err := strconv.Atoi(sanitized)
		if err != nil || n < 0 {
			msg := fmt.Sprintf("service time %q is not a non-negative integer", sanitized)
			if opts.ValidationMode == ValidateStrict {
				return "", warnings, &ValidationError{RowIndex: -1, Field: "service_time", Value: sanitized, Message: msg}
			}
			if opts.CollectWarnings {
				warnings = append(warnings, Warning{RowIndex: -1, Field: "service_time", Code: WarningInvalidButCoercedValue, Message: msg, OriginalValue: raw, FinalValue: sanitized})
			}
		}
	}
	return "(" + sanitized + ")", warnings, nil
}

// TimeWindow returns a RouteXL time window: ready>>due.
func TimeWindow(ready any, due any, opts Options) (string, []Warning, error) {
	opts = normalizeOptions(opts)
	readyStr := anyToString(ready)
	dueStr := anyToString(due)
	var warnings []Warning
	readyStr = sanitizeValue(readyStr, parser.WrapperNone, opts.SanitizeMode, opts.TrimValues, &warnings, "ready_time", -1)
	dueStr = sanitizeValue(dueStr, parser.WrapperNone, opts.SanitizeMode, opts.TrimValues, &warnings, "due_time", -1)

	if opts.ValidationMode != ValidateNone {
		if !isValidTime(readyStr) {
			msg := fmt.Sprintf("ready time %q is not valid HH:MM format", readyStr)
			if opts.ValidationMode == ValidateStrict {
				return "", warnings, &ValidationError{RowIndex: -1, Field: "ready_time", Value: readyStr, Message: msg}
			}
			if opts.CollectWarnings {
				warnings = append(warnings, Warning{RowIndex: -1, Field: "ready_time", Code: WarningInvalidButCoercedValue, Message: msg, OriginalValue: readyStr, FinalValue: readyStr})
			}
		}
		if !isValidTime(dueStr) {
			msg := fmt.Sprintf("due time %q is not valid HH:MM format", dueStr)
			if opts.ValidationMode == ValidateStrict {
				return "", warnings, &ValidationError{RowIndex: -1, Field: "due_time", Value: dueStr, Message: msg}
			}
			if opts.CollectWarnings {
				warnings = append(warnings, Warning{RowIndex: -1, Field: "due_time", Code: WarningInvalidButCoercedValue, Message: msg, OriginalValue: dueStr, FinalValue: dueStr})
			}
		}
		if !opts.AllowOvernightTimeWindow && isValidTime(readyStr) && isValidTime(dueStr) && cmpTimes(readyStr, dueStr) > 0 {
			msg := fmt.Sprintf("due time %q is earlier than ready time %q", dueStr, readyStr)
			if opts.ValidationMode == ValidateStrict {
				return "", warnings, &ValidationError{RowIndex: -1, Field: "time_window", Value: readyStr + ">>" + dueStr, Message: msg}
			}
			if opts.CollectWarnings {
				warnings = append(warnings, Warning{RowIndex: -1, Field: "time_window", Code: WarningInvalidButCoercedValue, Message: msg, OriginalValue: readyStr + ">>" + dueStr, FinalValue: readyStr + ">>" + dueStr})
			}
		}
	}

	return readyStr + ">>" + dueStr, warnings, nil
}

// Comment returns a RouteXL comment field: {comment}.
func Comment(value any, opts Options) (string, []Warning, error) {
	opts = normalizeOptions(opts)
	raw := anyToString(value)
	var warnings []Warning
	sanitized := sanitizeValue(raw, parser.WrapperComment, opts.SanitizeMode, opts.TrimValues, &warnings, "comment", -1)
	return "{" + sanitized + "}", warnings, nil
}

// Demand returns a RouteXL demand field: ^demand^.
func Demand(value any, opts Options) (string, []Warning, error) {
	opts = normalizeOptions(opts)
	raw := anyToString(value)
	var warnings []Warning
	sanitized := sanitizeValue(raw, parser.WrapperDemand, opts.SanitizeMode, opts.TrimValues, &warnings, "demand", -1)

	switch opts.DemandFormat {
	case DemandFormatDecimalDot:
		sanitized = convertDecimal(sanitized, ',', '.')
	case DemandFormatDecimalComma:
		sanitized = convertDecimal(sanitized, '.', ',')
	}

	return "^" + sanitized + "^", warnings, nil
}

// Heading returns a RouteXL heading field: *angle*.
func Heading(value any, opts Options) (string, []Warning, error) {
	opts = normalizeOptions(opts)
	raw := anyToString(value)
	var warnings []Warning
	sanitized := sanitizeValue(raw, parser.WrapperHeading, opts.SanitizeMode, opts.TrimValues, &warnings, "heading", -1)

	if opts.ValidationMode != ValidateNone {
		n, err := parseFloat(sanitized)
		msg := ""
		if err != nil {
			msg = fmt.Sprintf("heading %q is not a valid number", sanitized)
		} else if n < 0 || n > 360 {
			msg = fmt.Sprintf("heading %q is not a valid angle (0-360)", sanitized)
		}
		if msg != "" {
			if opts.ValidationMode == ValidateStrict {
				return "", warnings, &ValidationError{RowIndex: -1, Field: "heading", Value: sanitized, Message: msg}
			}
			if opts.CollectWarnings {
				warnings = append(warnings, Warning{RowIndex: -1, Field: "heading", Code: WarningInvalidButCoercedValue, Message: msg, OriginalValue: raw, FinalValue: sanitized})
			}
		}
	}

	return "*" + sanitized + "*", warnings, nil
}

// Coordinates returns a RouteXL coordinate destination: lat,lng.
func Coordinates(lat any, lng any, opts Options) (string, []Warning, error) {
	opts = normalizeOptions(opts)
	latStr := anyToString(lat)
	lngStr := anyToString(lng)
	var warnings []Warning

	latStr = sanitizeValue(latStr, parser.WrapperNone, opts.SanitizeMode, opts.TrimValues, &warnings, "lat", -1)
	lngStr = sanitizeValue(lngStr, parser.WrapperNone, opts.SanitizeMode, opts.TrimValues, &warnings, "lng", -1)

	if opts.ValidationMode == ValidateStrict {
		for _, s := range []string{latStr, lngStr} {
			if !hasMinDecimalPlaces(s, 4) {
				return "", warnings, &ValidationError{
					RowIndex: -1,
					Field:    "coordinates",
					Value:    s,
					Message:  "coordinate " + s + " must have at least 4 decimal places",
				}
			}
		}
	}

	return latStr + "," + lngStr, warnings, nil
}

func parseFloat(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}

func convertDecimal(s string, from, to rune) string {
	runes := []rune(s)
	for i, r := range runes {
		if r == from {
			runes[i] = to
		}
	}
	return string(runes)
}
