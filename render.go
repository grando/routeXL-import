package routexlimport

import (
	"io"
	"strings"

	"github.com/grando/routeXL-import/internal/parser"
)

// RenderResult contains the output of a render operation.
type RenderResult struct {
	Output   string
	Lines    []string
	Warnings []Warning
}

// RenderString renders rows into a RouteXL-compatible multiline import string.
func RenderString(template string, rows []map[string]any, opts Options) (RenderResult, error) {
	opts = normalizeOptions(opts)
	nodes, err := parser.Parse(template)
	if err != nil {
		return RenderResult{}, &TemplateError{Message: err.Error(), Offset: parseOffset(err)}
	}
	return renderNodes(nodes, rows, opts)
}

// RenderLines renders rows into a slice of generated lines with warnings.
func RenderLines(template string, rows []map[string]any, opts Options) ([]string, []Warning, error) {
	opts = normalizeOptions(opts)
	nodes, err := parser.Parse(template)
	if err != nil {
		return nil, nil, &TemplateError{Message: err.Error(), Offset: parseOffset(err)}
	}
	result, err := renderNodes(nodes, rows, opts)
	return result.Lines, result.Warnings, err
}

// WriteTo renders rows and writes the output to w.
func WriteTo(w io.Writer, template string, rows []map[string]any, opts Options) (int64, []Warning, error) {
	opts = normalizeOptions(opts)
	nodes, err := parser.Parse(template)
	if err != nil {
		return 0, nil, &TemplateError{Message: err.Error(), Offset: parseOffset(err)}
	}
	result, err := renderNodes(nodes, rows, opts)
	if err != nil {
		return 0, result.Warnings, err
	}
	n, writeErr := io.WriteString(w, result.Output)
	return int64(n), result.Warnings, writeErr
}

func parseOffset(err error) int {
	if te, ok := err.(*parser.TemplateError); ok {
		return te.Offset
	}
	return 0
}

func renderNodes(nodes []parser.Node, rows []map[string]any, opts Options) (RenderResult, error) {
	var allWarnings []Warning
	var allErrors []error
	var lines []string

	for rowIdx, row := range rows {
		line, infos, rowWarnings, err := renderRow(nodes, row, rowIdx, opts)
		allWarnings = append(allWarnings, rowWarnings...)

		if opts.TrimLines {
			line = strings.TrimSpace(line)
		}
		if opts.CollapseSpaces {
			line = collapseSpaces(line)
		}

		if err != nil {
			allErrors = append(allErrors, err)
			continue
		}

		validateWarnings, validateErrs := validateGeneratedLine(line, infos, nodes, rowIdx, opts)
		allWarnings = append(allWarnings, validateWarnings...)

		if len(validateErrs) > 0 {
			if opts.ValidationMode == ValidateStrict {
				allErrors = append(allErrors, validateErrs...)
				continue
			}
		}

		if strings.TrimSpace(line) == "" && opts.SkipEmptyLines {
			continue
		}

		lines = append(lines, line)
	}

	if len(allErrors) > 0 {
		joined := allErrors[0]
		for i := 1; i < len(allErrors); i++ {
			joined = joinErrors(joined, allErrors[i])
		}
		if !opts.CollectWarnings {
			allWarnings = nil
		}
		return RenderResult{Lines: lines, Warnings: allWarnings}, joined
	}

	output := strings.Join(lines, opts.LineSeparator)
	if !opts.CollectWarnings {
		allWarnings = nil
	}
	return RenderResult{Output: output, Lines: lines, Warnings: allWarnings}, nil
}

func renderRow(nodes []parser.Node, row map[string]any, rowIdx int, opts Options) (string, []renderInfo, []Warning, error) {
	var buf strings.Builder
	var warnings []Warning
	var infos []renderInfo

	err := renderNodesInto(&buf, &warnings, &infos, nodes, row, rowIdx, opts)
	if err != nil {
		return "", infos, warnings, err
	}
	return buf.String(), infos, warnings, nil
}

func renderNodesInto(buf *strings.Builder, warnings *[]Warning, infos *[]renderInfo, nodes []parser.Node, row map[string]any, rowIdx int, opts Options) error {
	for _, node := range nodes {
		switch n := node.(type) {
		case *parser.TextNode:
			buf.WriteString(n.Text)
		case *parser.PlaceholderNode:
			val, ok := row[n.Field]
			if !ok {
				switch opts.MissingFieldMode {
				case MissingFieldError:
					return &FieldError{RowIndex: rowIdx, Field: n.Field, Message: "missing required field"}
				case MissingFieldEmpty:
					if opts.CollectWarnings {
						*warnings = append(*warnings, Warning{
							RowIndex: rowIdx,
							Field:    n.Field,
							Code:     WarningMissingRequiredField,
							Message:  "missing required field " + n.Field + " replaced with empty string",
						})
					}
					val = ""
				case MissingFieldKeep:
					if opts.CollectWarnings {
						*warnings = append(*warnings, Warning{
							RowIndex: rowIdx,
							Field:    n.Field,
							Code:     WarningMissingRequiredField,
							Message:  "missing required field " + n.Field + " kept as placeholder",
						})
					}
					buf.WriteString("{{" + n.Field + "}}")
					continue
				}
			}

			rawStr := anyToString(val)
			sanitized := sanitizeValue(rawStr, n.Wrapper, opts.SanitizeMode, opts.TrimValues, warnings, n.Field, rowIdx)
			if n.Wrapper == parser.WrapperDemand {
				sanitized = formatDemand(sanitized, opts.DemandFormat)
			}
			buf.WriteString(sanitized)
			*infos = append(*infos, renderInfo{
				field:        n.Field,
				rawValue:     val,
				sanitizedVal: sanitized,
				wrapper:      n.Wrapper,
			})

		case *parser.OptionalBlockNode:
			if isPresent(n.Field, row, opts.TrimValues) {
				err := renderNodesInto(buf, warnings, infos, n.Children, row, rowIdx, opts)
				if err != nil {
					return err
				}
			} else {
				if opts.CollectWarnings {
					*warnings = append(*warnings, Warning{
						RowIndex: rowIdx,
						Field:    n.Field,
						Code:     WarningEmptyOptionalBlock,
						Message:  "optional block " + n.Field + " is empty or missing",
					})
				}
			}
		}
	}
	return nil
}

func collapseSpaces(s string) string {
	var b strings.Builder
	prevSpace := false
	for _, r := range s {
		if r == ' ' || r == '\t' {
			if !prevSpace {
				b.WriteRune(' ')
				prevSpace = true
			}
		} else {
			b.WriteRune(r)
			prevSpace = false
		}
	}
	return b.String()
}

func joinErrors(a, b error) error {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	return &joinedError{errs: []error{a, b}}
}

type joinedError struct {
	errs []error
}

func (je *joinedError) Error() string {
	var msgs []string
	for _, e := range je.errs {
		msgs = append(msgs, e.Error())
	}
	return strings.Join(msgs, "; ")
}

func (je *joinedError) Unwrap() []error {
	return je.errs
}
