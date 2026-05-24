package parser

import "strings"

type WrapperContext int

const (
	WrapperNone WrapperContext = iota
	WrapperName
	WrapperServiceTime
	WrapperComment
	WrapperDemand
	WrapperHeading
)

func (w WrapperContext) String() string {
	switch w {
	case WrapperNone:
		return "none"
	case WrapperName:
		return "name"
	case WrapperServiceTime:
		return "service_time"
	case WrapperComment:
		return "comment"
	case WrapperDemand:
		return "demand"
	case WrapperHeading:
		return "heading"
	default:
		return "unknown"
	}
}

type Node interface {
	nodeMarker()
}

type TextNode struct {
	Text string
}

func (n *TextNode) nodeMarker() {}

type PlaceholderNode struct {
	Field   string
	Wrapper WrapperContext
}

func (n *PlaceholderNode) nodeMarker() {}

type OptionalBlockNode struct {
	Field    string
	Children []Node
}

func (n *OptionalBlockNode) nodeMarker() {}

type TemplateError struct {
	Message string
	Offset  int
}

func (e *TemplateError) Error() string {
	return e.Message + " at offset " + formatOffset(e.Offset)
}

func formatOffset(o int) string { return strings.ReplaceAll(strings.TrimSpace(strings.Repeat(" ", 17)+itoa(o)), "\n", "") }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}
