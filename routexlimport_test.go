package routexlimport_test

import (
	"bytes"
	"strings"
	"testing"

	routexlimport "github.com/grando/routeXL-import"
	"github.com/grando/routeXL-import/internal/parser"
	"github.com/grando/routeXL-import/testdata/golden"
)

func TestParsePlainText(t *testing.T) {
	nodes, err := parser.Parse("hello world")
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(nodes))
	}
	tn, ok := nodes[0].(*parser.TextNode)
	if !ok || tn.Text != "hello world" {
		t.Fatalf("expected text node 'hello world', got %T", nodes[0])
	}
}

func TestParsePlaceholder(t *testing.T) {
	nodes, err := parser.Parse("{{field}}")
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(nodes))
	}
	pn, ok := nodes[0].(*parser.PlaceholderNode)
	if !ok || pn.Field != "field" {
		t.Fatalf("expected placeholder 'field', got %T", nodes[0])
	}
}

func TestParseMultiplePlaceholders(t *testing.T) {
	nodes, err := parser.Parse("{{a}} {{b}}")
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 3 {
		t.Fatalf("expected 3 nodes, got %d", len(nodes))
	}
}

func TestParseOptionalBlock(t *testing.T) {
	nodes, err := parser.Parse("{{#name}}@{{name}}@{{/name}}")
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(nodes))
	}
	ob, ok := nodes[0].(*parser.OptionalBlockNode)
	if !ok || ob.Field != "name" {
		t.Fatalf("expected optional block 'name', got %T", nodes[0])
	}
	if len(ob.Children) != 3 {
		t.Fatalf("expected 3 children, got %d", len(ob.Children))
	}
}

func TestParseUnclosedOptionalBlock(t *testing.T) {
	_, err := parser.Parse("{{#name}}something")
	if err == nil {
		t.Fatal("expected error for unclosed optional block")
	}
}

func TestParseMismatchedOptionalBlock(t *testing.T) {
	_, err := parser.Parse("{{#name}}something{{/other}}")
	if err == nil {
		t.Fatal("expected error for mismatched block name")
	}
}

func TestParseEmptyPlaceholder(t *testing.T) {
	_, err := parser.Parse("{{}}")
	if err == nil {
		t.Fatal("expected error for empty placeholder")
	}
}

func TestParseUnclosedPlaceholder(t *testing.T) {
	_, err := parser.Parse("{{field")
	if err == nil {
		t.Fatal("expected error for unclosed placeholder")
	}
}

func TestParseNestedOptionalBlockError(t *testing.T) {
	_, err := parser.Parse("{{#a}}{{#b}}x{{/b}}{{/a}}")
	if err == nil {
		t.Fatal("expected error for nested optional blocks")
	}
}

func TestParseBraceEscaping(t *testing.T) {
	nodes, err := parser.Parse(`\{{not_a_placeholder\}}`)
	if err != nil {
		t.Fatal(err)
	}
	var text strings.Builder
	for _, n := range nodes {
		if tn, ok := n.(*parser.TextNode); ok {
			text.WriteString(tn.Text)
		}
	}
	if text.String() != "{{not_a_placeholder}}" {
		t.Fatalf("expected '{{not_a_placeholder}}', got %q", text.String())
	}
}

func TestParseMixedEscaping(t *testing.T) {
	template := `\{{escaped\}} {{real}}`
	rows := []map[string]any{
		{"real": "value"},
	}
	opts := routexlimport.DefaultOptions()
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "{{escaped}} value" {
		t.Fatalf("expected '{{escaped}} value', got %q", result.Output)
	}
}

func TestWrapperDetectionName(t *testing.T) {
	nodes, err := parser.Parse("@{{name}}@")
	if err != nil {
		t.Fatal(err)
	}
	pn := nodes[1].(*parser.PlaceholderNode)
	if pn.Wrapper != parser.WrapperName {
		t.Fatalf("expected WrapperName, got %v", pn.Wrapper)
	}
}

func TestWrapperDetectionServiceTime(t *testing.T) {
	nodes, err := parser.Parse("({{svc}})")
	if err != nil {
		t.Fatal(err)
	}
	pn := nodes[1].(*parser.PlaceholderNode)
	if pn.Wrapper != parser.WrapperServiceTime {
		t.Fatalf("expected WrapperServiceTime, got %v", pn.Wrapper)
	}
}

func TestWrapperDetectionComment(t *testing.T) {
	nodes, err := parser.Parse("{ {{comment}} }")
	if err != nil {
		t.Fatal(err)
	}
	pn := nodes[1].(*parser.PlaceholderNode)
	if pn.Wrapper != parser.WrapperComment {
		t.Fatalf("expected WrapperComment, got %v", pn.Wrapper)
	}
}

func TestWrapperDetectionDemand(t *testing.T) {
	nodes, err := parser.Parse("^{{demand}}^")
	if err != nil {
		t.Fatal(err)
	}
	pn := nodes[1].(*parser.PlaceholderNode)
	if pn.Wrapper != parser.WrapperDemand {
		t.Fatalf("expected WrapperDemand, got %v", pn.Wrapper)
	}
}

func TestWrapperDetectionHeading(t *testing.T) {
	nodes, err := parser.Parse("*{{heading}}*")
	if err != nil {
		t.Fatal(err)
	}
	pn := nodes[1].(*parser.PlaceholderNode)
	if pn.Wrapper != parser.WrapperHeading {
		t.Fatalf("expected WrapperHeading, got %v", pn.Wrapper)
	}
}

func TestRenderSingleRow(t *testing.T) {
	template := "{{street}}, {{house_number}} {{zip}} {{city}}"
	rows := []map[string]any{
		{
			"street":       "VIA ROMA",
			"house_number": "10",
			"zip":          "00100",
			"city":         "ROMA",
		},
	}
	result, err := routexlimport.RenderString(template, rows, routexlimport.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	expected := "VIA ROMA, 10 00100 ROMA"
	if result.Output != expected {
		t.Fatalf("expected %q, got %q", expected, result.Output)
	}
}

func TestRenderMultipleRows(t *testing.T) {
	template := "{{name}}"
	rows := []map[string]any{
		{"name": "Alice"},
		{"name": "Bob"},
		{"name": "Charlie"},
	}
	result, err := routexlimport.RenderString(template, rows, routexlimport.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	expected := "Alice\nBob\nCharlie"
	if result.Output != expected {
		t.Fatalf("expected %q, got %q", expected, result.Output)
	}
}

func TestRenderCustomLineSeparator(t *testing.T) {
	template := "{{name}}"
	rows := []map[string]any{
		{"name": "A"},
		{"name": "B"},
	}
	opts := routexlimport.DefaultOptions()
	opts.LineSeparator = "\r\n"
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	expected := "A\r\nB"
	if result.Output != expected {
		t.Fatalf("expected %q, got %q", expected, result.Output)
	}
}

func TestRenderToWriter(t *testing.T) {
	template := "{{name}}"
	rows := []map[string]any{
		{"name": "Test"},
	}
	var buf bytes.Buffer
	_, _, err := routexlimport.WriteTo(&buf, template, rows, routexlimport.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if buf.String() != "Test" {
		t.Fatalf("expected 'Test', got %q", buf.String())
	}
}

func TestRenderCompiledTemplate(t *testing.T) {
	tmpl, err := routexlimport.Parse("{{name}}")
	if err != nil {
		t.Fatal(err)
	}
	rows := []map[string]any{{"name": "Compiled"}}
	result, err := tmpl.RenderString(rows, routexlimport.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "Compiled" {
		t.Fatalf("expected 'Compiled', got %q", result.Output)
	}
}

func TestMissingFieldError(t *testing.T) {
	template := "{{name}} {{street}}"
	rows := []map[string]any{
		{"name": "Alice"},
	}
	opts := routexlimport.DefaultOptions()
	opts.MissingFieldMode = routexlimport.MissingFieldError
	_, err := routexlimport.RenderString(template, rows, opts)
	if err == nil {
		t.Fatal("expected error for missing required field")
	}
}

func TestMissingFieldEmpty(t *testing.T) {
	template := "{{name}} {{street}}"
	rows := []map[string]any{
		{"name": "Alice"},
	}
	opts := routexlimport.DefaultOptions()
	opts.MissingFieldMode = routexlimport.MissingFieldEmpty
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "Alice " {
		t.Fatalf("expected 'Alice ', got %q", result.Output)
	}
}

func TestMissingFieldKeep(t *testing.T) {
	template := "{{name}} {{street}}"
	rows := []map[string]any{
		{"name": "Alice"},
	}
	opts := routexlimport.DefaultOptions()
	opts.MissingFieldMode = routexlimport.MissingFieldKeep
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "Alice {{street}}" {
		t.Fatalf("expected 'Alice {{street}}', got %q", result.Output)
	}
}

func TestOptionalBlockEmptyStringFalse(t *testing.T) {
	template := "prefix{{#name}} @{{name}}@{{/name}}suffix"
	rows := []map[string]any{
		{"name": ""},
	}
	result, err := routexlimport.RenderString(template, rows, routexlimport.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "prefixsuffix" {
		t.Fatalf("expected 'prefixsuffix', got %q", result.Output)
	}
}

func TestOptionalBlockNilFalse(t *testing.T) {
	template := "prefix{{#name}} @{{name}}@{{/name}}suffix"
	rows := []map[string]any{
		{"name": nil},
	}
	result, err := routexlimport.RenderString(template, rows, routexlimport.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "prefixsuffix" {
		t.Fatalf("expected 'prefixsuffix', got %q", result.Output)
	}
}

func TestOptionalBlockMissingKeyFalse(t *testing.T) {
	template := "prefix{{#name}} @{{name}}@{{/name}}suffix"
	rows := []map[string]any{
		{"other": "value"},
	}
	opts := routexlimport.DefaultOptions()
	opts.MissingFieldMode = routexlimport.MissingFieldEmpty
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "prefixsuffix" {
		t.Fatalf("expected 'prefixsuffix', got %q", result.Output)
	}
}

func TestOptionalBlockBoolFalseIsFalse(t *testing.T) {
	template := "{{#flag}}yes{{/flag}}"
	rows := []map[string]any{
		{"flag": false},
	}
	opts := routexlimport.DefaultOptions()
	opts.SkipEmptyLines = true
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "" {
		t.Fatalf("expected empty, got %q", result.Output)
	}
}

func TestOptionalBlockBoolTrueIsTrue(t *testing.T) {
	template := "{{#flag}}yes{{/flag}}"
	rows := []map[string]any{
		{"flag": true},
	}
	result, err := routexlimport.RenderString(template, rows, routexlimport.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "yes" {
		t.Fatalf("expected 'yes', got %q", result.Output)
	}
}

func TestOptionalBlockNumericZeroIsTrue(t *testing.T) {
	template := "{{#demand}}^{{demand}}^{{/demand}}"
	rows := []map[string]any{
		{"demand": 0},
	}
	result, err := routexlimport.RenderString(template, rows, routexlimport.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "^0^" {
		t.Fatalf("expected '^0^', got %q", result.Output)
	}
}

func TestOptionalBlockStringZeroIsTrue(t *testing.T) {
	template := "{{#demand}}^{{demand}}^{{/demand}}"
	rows := []map[string]any{
		{"demand": "0"},
	}
	result, err := routexlimport.RenderString(template, rows, routexlimport.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "^0^" {
		t.Fatalf("expected '^0^', got %q", result.Output)
	}
}

func TestSanitizeNameAtSign(t *testing.T) {
	template := "@{{name}}@"
	rows := []map[string]any{
		{"name": "ACME @ Roma"},
	}
	opts := routexlimport.DefaultOptions()
	opts.SanitizeMode = routexlimport.SanitizeBasic
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "@ACME Roma@" {
		t.Fatalf("expected '@ACME Roma@', got %q", result.Output)
	}
}

func TestSanitizeCommentBraces(t *testing.T) {
	template := "{ {{comment}} }"
	rows := []map[string]any{
		{"comment": "hello {world}"},
	}
	opts := routexlimport.DefaultOptions()
	opts.SanitizeMode = routexlimport.SanitizeBasic
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "{ hello world }" {
		t.Fatalf("expected '{ hello world }', got %q", result.Output)
	}
}

func TestSanitizeDemandCaret(t *testing.T) {
	template := "^{{demand}}^"
	rows := []map[string]any{
		{"demand": "84^00"},
	}
	opts := routexlimport.DefaultOptions()
	opts.SanitizeMode = routexlimport.SanitizeBasic
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "^8400^" {
		t.Fatalf("expected '^8400^', got %q", result.Output)
	}
}

func TestSanitizeHeadingAsterisk(t *testing.T) {
	template := "*{{heading}}*"
	rows := []map[string]any{
		{"heading": "90*"},
	}
	opts := routexlimport.DefaultOptions()
	opts.SanitizeMode = routexlimport.SanitizeBasic
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "*90*" {
		t.Fatalf("expected '*90*', got %q", result.Output)
	}
}

func TestSanitizeFieldWithNewline(t *testing.T) {
	template := "{{field}}"
	rows := []map[string]any{
		{"field": "hello\nworld"},
	}
	opts := routexlimport.DefaultOptions()
	opts.SanitizeMode = routexlimport.SanitizeBasic
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "helloworld" {
		t.Fatalf("expected 'helloworld', got %q", result.Output)
	}
}

func TestSanitizeStrictRemovesAllDelimiters(t *testing.T) {
	template := "{{field}}"
	rows := []map[string]any{
		{"field": "test@(^^)*{hello}>>world"},
	}
	opts := routexlimport.DefaultOptions()
	opts.SanitizeMode = routexlimport.SanitizeStrict
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "test hello world" {
		t.Fatalf("expected 'test hello world', got %q", result.Output)
	}
}

func TestValidateServiceTimeStrict(t *testing.T) {
	template := "({{svc}})"
	rows := []map[string]any{
		{"svc": -5},
	}
	opts := routexlimport.DefaultOptions()
	opts.ValidationMode = routexlimport.ValidateStrict
	_, err := routexlimport.RenderString(template, rows, opts)
	if err == nil {
		t.Fatal("expected error for negative service time")
	}
}

func TestValidateServiceTimeValid(t *testing.T) {
	template := "({{svc}})"
	rows := []map[string]any{
		{"svc": 15},
	}
	result, err := routexlimport.RenderString(template, rows, routexlimport.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "(15)" {
		t.Fatalf("expected '(15)', got %q", result.Output)
	}
}

func TestValidateTimeWindowHHMM(t *testing.T) {
	template := "{{ready}}>>{{due}}"
	rows := []map[string]any{
		{"ready": "not a time", "due": "16:00"},
	}
	opts := routexlimport.DefaultOptions()
	opts.ValidationMode = routexlimport.ValidateStrict
	_, err := routexlimport.RenderString(template, rows, opts)
	if err == nil {
		t.Fatal("expected error for invalid time format")
	}
}

func TestValidateTimeWindowDueEarlier(t *testing.T) {
	template := "{{ready}}>>{{due}}"
	rows := []map[string]any{
		{"ready": "12:00", "due": "08:00"},
	}
	opts := routexlimport.DefaultOptions()
	opts.ValidationMode = routexlimport.ValidateStrict
	_, err := routexlimport.RenderString(template, rows, opts)
	if err == nil {
		t.Fatal("expected error for due earlier than ready")
	}
}

func TestValidateTimeWindowValid(t *testing.T) {
	template := "{{ready}}>>{{due}}"
	rows := []map[string]any{
		{"ready": "09:00", "due": "17:30"},
	}
	result, err := routexlimport.RenderString(template, rows, routexlimport.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "09:00>>17:30" {
		t.Fatalf("expected '09:00>>17:30', got %q", result.Output)
	}
}

func TestValidateHeadingStrict(t *testing.T) {
	template := "*{{heading}}*"
	rows := []map[string]any{
		{"heading": 400},
	}
	opts := routexlimport.DefaultOptions()
	opts.ValidationMode = routexlimport.ValidateStrict
	_, err := routexlimport.RenderString(template, rows, opts)
	if err == nil {
		t.Fatal("expected error for invalid heading")
	}
}

func TestValidateHeadingValid(t *testing.T) {
	template := "*{{heading}}*"
	rows := []map[string]any{
		{"heading": 90},
	}
	result, err := routexlimport.RenderString(template, rows, routexlimport.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "*90*" {
		t.Fatalf("expected '*90*', got %q", result.Output)
	}
}

func TestDemandPreserveInput(t *testing.T) {
	template := "^{{demand}}^"
	rows := []map[string]any{
		{"demand": "84,00"},
	}
	opts := routexlimport.DefaultOptions()
	opts.DemandFormat = routexlimport.DemandFormatPreserveInput
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "^84,00^" {
		t.Fatalf("expected '^84,00^', got %q", result.Output)
	}
}

func TestDemandDecimalComma(t *testing.T) {
	template := "^{{demand}}^"
	rows := []map[string]any{
		{"demand": "84.50"},
	}
	opts := routexlimport.DefaultOptions()
	opts.DemandFormat = routexlimport.DemandFormatDecimalComma
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "^84,50^" {
		t.Fatalf("expected '^84,50^', got %q", result.Output)
	}
}

func TestDemandDecimalDot(t *testing.T) {
	template := "^{{demand}}^"
	rows := []map[string]any{
		{"demand": "84,50"},
	}
	opts := routexlimport.DefaultOptions()
	opts.DemandFormat = routexlimport.DemandFormatDecimalDot
	result, err := routexlimport.RenderString(template, rows, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "^84.50^" {
		t.Fatalf("expected '^84.50^', got %q", result.Output)
	}
}

func TestHelperName(t *testing.T) {
	opts := routexlimport.DefaultOptions()
	result, _, err := routexlimport.Name("Mario Rossi", opts)
	if err != nil {
		t.Fatal(err)
	}
	if result != "@Mario Rossi@" {
		t.Fatalf("expected '@Mario Rossi@', got %q", result)
	}
}

func TestHelperServiceTime(t *testing.T) {
	opts := routexlimport.DefaultOptions()
	result, _, err := routexlimport.ServiceTime(15, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result != "(15)" {
		t.Fatalf("expected '(15)', got %q", result)
	}
}

func TestHelperTimeWindow(t *testing.T) {
	opts := routexlimport.DefaultOptions()
	result, _, err := routexlimport.TimeWindow("09:00", "12:30", opts)
	if err != nil {
		t.Fatal(err)
	}
	if result != "09:00>>12:30" {
		t.Fatalf("expected '09:00>>12:30', got %q", result)
	}
}

func TestHelperComment(t *testing.T) {
	opts := routexlimport.DefaultOptions()
	result, _, err := routexlimport.Comment("Leave package", opts)
	if err != nil {
		t.Fatal(err)
	}
	if result != "{Leave package}" {
		t.Fatalf("expected '{Leave package}', got %q", result)
	}
}

func TestHelperDemand(t *testing.T) {
	opts := routexlimport.DefaultOptions()
	result, _, err := routexlimport.Demand("84,00", opts)
	if err != nil {
		t.Fatal(err)
	}
	if result != "^84,00^" {
		t.Fatalf("expected '^84,00^', got %q", result)
	}
}

func TestHelperHeading(t *testing.T) {
	opts := routexlimport.DefaultOptions()
	result, _, err := routexlimport.Heading(90, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result != "*90*" {
		t.Fatalf("expected '*90*', got %q", result)
	}
}

func TestHelperCoordinates(t *testing.T) {
	opts := routexlimport.DefaultOptions()
	result, _, err := routexlimport.Coordinates(41.9281, 12.5312, opts)
	if err != nil {
		t.Fatal(err)
	}
	if result != "41.9281,12.5312" {
		t.Fatalf("expected '41.9281,12.5312', got %q", result)
	}
}

func TestGoldenFixture(t *testing.T) {
	template := "@{{name}}@{{street}}, {{house_number}} {{zip}} {{city}}({{service_time}}){{ready_time}}>>{{due_time}}^{{demand}}^"

	opts := routexlimport.Options{
		MissingFieldMode: routexlimport.MissingFieldError,
		ValidationMode:   routexlimport.ValidateStrict,
		SanitizeMode:     routexlimport.SanitizeBasic,
		DemandFormat:     routexlimport.DemandFormatPreserveInput,
		CollectWarnings:  true,
		TrimValues:       true,
		CollapseSpaces:   false,
		TrimLines:        false,
		SkipEmptyLines:   false,
		LineSeparator:    "\n",
	}

	result, err := routexlimport.RenderString(template, golden.InputRows, opts)
	if err != nil {
		t.Fatal(err)
	}

	if result.Output != golden.ExpectedOutput {
		t.Fatalf("golden output mismatch.\nExpected:\n%s\n\nGot:\n%s", golden.ExpectedOutput, result.Output)
	}
}
