package routexlimport

// WarningCode identifies the type of a warning.
type WarningCode string

const (
	WarningSanitizedReservedCharacter WarningCode = "sanitized_reserved_character"
	WarningTrimmedWhitespace          WarningCode = "trimmed_whitespace"
	WarningCollapsedWhitespace        WarningCode = "collapsed_whitespace"
	WarningMissingOptionalField       WarningCode = "missing_optional_field"
	WarningMissingRequiredField       WarningCode = "missing_required_field"
	WarningEmptyOptionalBlock         WarningCode = "empty_optional_block"
	WarningInvalidButCoercedValue     WarningCode = "invalid_but_coerced_value"
	WarningSkippedEmptyLine           WarningCode = "skipped_empty_line"
)

// Warning describes a non-fatal issue encountered during rendering.
type Warning struct {
	RowIndex      int
	Field         string
	Code          WarningCode
	Message       string
	OriginalValue string
	FinalValue    string
}
