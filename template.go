package routexlimport

import (
	"io"

	"github.com/grando/routeXL-import/internal/parser"
)

// Template is a compiled template that can be rendered multiple times.
type Template struct {
	nodes []parser.Node
}

// Parse compiles a template string for repeated rendering.
func Parse(template string) (*Template, error) {
	nodes, err := parser.Parse(template)
	if err != nil {
		return nil, &TemplateError{Message: err.Error(), Offset: err.(*parser.TemplateError).Offset}
	}
	return &Template{nodes: nodes}, nil
}

// RenderString renders rows into a RouteXL-compatible multiline import string.
func (t *Template) RenderString(rows []map[string]any, opts Options) (RenderResult, error) {
	opts = normalizeOptions(opts)
	return renderNodes(t.nodes, rows, opts)
}

// RenderLines renders rows into a slice of generated lines with warnings.
func (t *Template) RenderLines(rows []map[string]any, opts Options) ([]string, []Warning, error) {
	opts = normalizeOptions(opts)
	result, err := renderNodes(t.nodes, rows, opts)
	return result.Lines, result.Warnings, err
}

// WriteTo renders rows and writes the output to w.
func (t *Template) WriteTo(w io.Writer, rows []map[string]any, opts Options) (int64, []Warning, error) {
	opts = normalizeOptions(opts)
	result, err := renderNodes(t.nodes, rows, opts)
	if err != nil {
		return 0, result.Warnings, err
	}
	n, writeErr := io.WriteString(w, result.Output)
	return int64(n), result.Warnings, writeErr
}
