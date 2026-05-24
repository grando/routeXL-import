package parser

import (
	"fmt"
	"strings"
)

func Parse(template string) ([]Node, error) {
	nodes, _, err := parseNodes(template, 0, "")
	if err != nil {
		return nil, err
	}
	detectWrappers(nodes)
	return nodes, nil
}

func parseNodes(template string, start int, closingField string) ([]Node, int, error) {
	var nodes []Node
	i := start
	textStart := start

	flushText := func(end int) {
		if end > textStart {
			nodes = append(nodes, &TextNode{Text: template[textStart:end]})
		}
		textStart = end
	}

	for i < len(template) {
		if strings.HasPrefix(template[i:], "\\{{") {
			flushText(i)
			nodes = append(nodes, &TextNode{Text: "{{"})
			i += 3
			textStart = i
			continue
		}
		if strings.HasPrefix(template[i:], "\\}}") {
			flushText(i)
			nodes = append(nodes, &TextNode{Text: "}}"})
			i += 3
			textStart = i
			continue
		}
		if strings.HasPrefix(template[i:], "{{") {
			flushText(i)
			offset := i

			j := strings.Index(template[i+2:], "}}")
			if j == -1 {
				return nil, 0, &TemplateError{Message: "unclosed placeholder", Offset: offset}
			}
			content := strings.TrimSpace(template[i+2 : i+2+j])
			i = i + 2 + j + 2

			if content == "" {
				return nil, 0, &TemplateError{Message: "empty placeholder name", Offset: offset}
			}

			if strings.HasPrefix(content, "#") {
				field := strings.TrimSpace(content[1:])
				if field == "" {
					return nil, 0, &TemplateError{Message: "empty optional block name", Offset: offset}
				}
				if closingField != "" {
					return nil, 0, &TemplateError{
						Message: fmt.Sprintf("nested optional blocks are not supported: %q inside %q", field, closingField),
						Offset:  offset,
					}
				}
				children, newI, err := parseNodes(template, i, field)
				if err != nil {
					return nil, 0, err
				}
				i = newI
				nodes = append(nodes, &OptionalBlockNode{Field: field, Children: children})
				textStart = i
			} else if strings.HasPrefix(content, "/") {
				field := strings.TrimSpace(content[1:])
				if field == "" {
					return nil, 0, &TemplateError{Message: "empty closing block name", Offset: offset}
				}
				if closingField == "" {
					return nil, 0, &TemplateError{Message: fmt.Sprintf("unexpected closing block %q without matching opening block", field), Offset: offset}
				}
				if field != closingField {
					return nil, 0, &TemplateError{
						Message: fmt.Sprintf("mismatched closing block: expected %q but got %q", closingField, field),
						Offset:  offset,
					}
				}
				textStart = i
				return nodes, i, nil
			} else {
				nodes = append(nodes, &PlaceholderNode{Field: content})
				textStart = i
			}
			continue
		}
		i++
	}

	flushText(i)

	if closingField != "" {
		return nil, 0, &TemplateError{
			Message: fmt.Sprintf("unclosed optional block %q", closingField),
			Offset:  len(template),
		}
	}

	return nodes, i, nil
}

type wrapperPair struct {
	start, end byte
	context    WrapperContext
}

var wrapperPairs = []wrapperPair{
	{'@', '@', WrapperName},
	{'(', ')', WrapperServiceTime},
	{'{', '}', WrapperComment},
	{'^', '^', WrapperDemand},
	{'*', '*', WrapperHeading},
}

func detectWrappers(nodes []Node) {
	for i, n := range nodes {
		switch node := n.(type) {
		case *PlaceholderNode:
			if i > 0 && i < len(nodes)-1 {
				prev, ok1 := nodes[i-1].(*TextNode)
				next, ok2 := nodes[i+1].(*TextNode)
				if ok1 && ok2 {
					last := lastChar(prev.Text)
					first := firstChar(next.Text)
					for _, p := range wrapperPairs {
						if last == p.start && first == p.end {
							node.Wrapper = p.context
							break
						}
					}
				}
			}
		case *OptionalBlockNode:
			detectWrappers(node.Children)
		}
	}
}

func lastChar(s string) byte {
	for i := len(s) - 1; i >= 0; i-- {
		c := s[i]
		if c != ' ' && c != '\t' {
			return c
		}
	}
	return 0
}

func firstChar(s string) byte {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != ' ' && c != '\t' {
			return c
		}
	}
	return 0
}
