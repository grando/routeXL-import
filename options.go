package routexlimport

// MissingFieldMode controls behavior when a required placeholder references a missing field.
type MissingFieldMode string

const (
	MissingFieldError MissingFieldMode = "error"
	MissingFieldEmpty MissingFieldMode = "empty"
	MissingFieldKeep  MissingFieldMode = "keep"
)

// ValidationMode controls the level of validation applied during rendering.
type ValidationMode string

const (
	ValidateNone   ValidationMode = "none"
	ValidateBasic  ValidationMode = "basic"
	ValidateStrict ValidationMode = "strict"
)

// SanitizeMode controls how RouteXL reserved delimiters are handled in field values.
type SanitizeMode string

const (
	SanitizeNone   SanitizeMode = "none"
	SanitizeBasic  SanitizeMode = "basic"
	SanitizeStrict SanitizeMode = "strict"
)

// DemandFormat controls how demand values are formatted.
type DemandFormat string

const (
	DemandFormatPreserveInput DemandFormat = "preserve_input"
	DemandFormatDecimalDot    DemandFormat = "decimal_dot"
	DemandFormatDecimalComma  DemandFormat = "decimal_comma"
)

// Options configures template rendering behavior.
type Options struct {
	MissingFieldMode MissingFieldMode
	ValidationMode   ValidationMode
	SanitizeMode     SanitizeMode
	DemandFormat     DemandFormat

	CollectWarnings bool

	TrimValues      bool
	CollapseSpaces  bool
	TrimLines       bool
	SkipEmptyLines  bool

	LineSeparator string

	AllowOvernightTimeWindow bool
}

// DefaultOptions returns the recommended default Options.
func DefaultOptions() Options {
	return Options{
		MissingFieldMode: MissingFieldError,
		ValidationMode:   ValidateStrict,
		SanitizeMode:     SanitizeBasic,
		DemandFormat:     DemandFormatPreserveInput,

		CollectWarnings: true,

		TrimValues:      true,
		CollapseSpaces:  false,
		TrimLines:       false,
		SkipEmptyLines:  false,

		LineSeparator: "\n",

		AllowOvernightTimeWindow: false,
	}
}

func normalizeOptions(opts Options) Options {
	if opts.MissingFieldMode == "" {
		opts.MissingFieldMode = MissingFieldError
	}
	if opts.ValidationMode == "" {
		opts.ValidationMode = ValidateStrict
	}
	if opts.SanitizeMode == "" {
		opts.SanitizeMode = SanitizeBasic
	}
	if opts.DemandFormat == "" {
		opts.DemandFormat = DemandFormatPreserveInput
	}
	if opts.LineSeparator == "" {
		opts.LineSeparator = "\n"
	}
	return opts
}
