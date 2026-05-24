# routeXL-import

Go library that generates RouteXL-compatible import text from structured records and configurable templates.

## Install

```bash
go get github.com/grando/routeXL-import
```

## Usage

```go
import routexlimport "github.com/grando/routeXL-import"

template := "@{{name}}@{{street}}, {{house_number}} {{zip}} {{city}}({{service_time}}){{ready_time}}>>{{due_time}}^{{demand}}^"

rows := []map[string]any{
    {
        "name":         "Mario Rossi",
        "street":       "VIA ROMA",
        "house_number": "10",
        "zip":          "00100",
        "city":         "ROMA",
        "service_time": 15,
        "ready_time":   "09:00",
        "due_time":     "12:00",
        "demand":       "84,00",
    },
}

result, err := routexlimport.RenderString(template, rows, routexlimport.DefaultOptions())
if err != nil {
    log.Fatal(err)
}
fmt.Println(result.Output)
```

Output:

```txt
@Mario Rossi@VIA ROMA, 10 00100 ROMA(15)09:00>>12:00^84,00^
```

## Template Syntax

### Placeholders

`{{field}}` — replaced with the value from the row data.

### Optional Blocks

`{{#field}}...{{/field}}` — rendered only when `field` is present (non-nil, non-empty string, non-false boolean). Numeric `0` is considered present.

```txt
{{street}}, {{house_number}} {{zip}} {{city}}{{#name}} @{{name}}@{{/name}}
```

### Escaping Literal Braces

Use `\{{` and `\}}` to emit literal `{{` and `}}`.

### Nested optional blocks are not supported.

## RouteXL Additional Fields

| Field           | Template Example              | Output Example         |
|-----------------|-------------------------------|------------------------|
| Name            | `@{{name}}@`                  | `@Mario Rossi@`        |
| Service time    | `({{service_time}})`          | `(15)`                 |
| Time window     | `{{ready}}>>{{due}}`          | `09:00>>12:00`         |
| Comment         | `{ {{comment}} }`             | `{ Leave package }`    |
| Demand          | `^{{demand}}^`                | `^84,00^`              |
| Heading         | `*{{heading}}*`               | `*90*`                 |
| Coordinates     | `{{lat}},{{lng}}`             | `41.9281,12.5312`      |

## Sanitization

RouteXL uses special delimiters (`@`, `()`, `{}`, `^`, `*`, `<>`, `>>`). If field values contain these, sanitization removes or replaces them.

| Mode       | Behavior |
|------------|----------|
| `SanitizeNone`   | No sanitization |
| `SanitizeBasic`  | Removes only delimiters relevant to the wrapper context (default) |
| `SanitizeStrict` | Replaces all RouteXL delimiters with spaces, collapses whitespace, removes non-printable chars |

## Helper Functions

For building fragments outside templates:

```go
routexlimport.Name("Mario Rossi", opts)              // "@Mario Rossi@"
routexlimport.ServiceTime(15, opts)                  // "(15)"
routexlimport.TimeWindow("09:00", "12:30", opts)     // "09:00>>12:30"
routexlimport.Comment("Leave package", opts)         // "{Leave package}"
routexlimport.Demand("84,00", opts)                  // "^84,00^"
routexlimport.Heading(90, opts)                      // "*90*"
routexlimport.Coordinates(41.9281, 12.5312, opts)    // "41.9281,12.5312"
```

## Validation

| Mode           | Behavior |
|----------------|----------|
| `ValidateNone`   | Only template syntax checked |
| `ValidateBasic`  | Syntax + basic checks, issues as warnings |
| `ValidateStrict` | Full validation, returns errors for invalid values (default) |

Strict mode validates: service time format, time window format (HH:MM, due ≥ ready), coordinate precision (≥4 decimal places), heading range (0-360).

## Options

```go
opts := routexlimport.Options{
    MissingFieldMode: routexlimport.MissingFieldError,  // error, empty, keep
    ValidationMode:   routexlimport.ValidateStrict,
    SanitizeMode:     routexlimport.SanitizeBasic,      // none, basic, strict
    DemandFormat:     routexlimport.DemandFormatPreserveInput, // preserve_input, decimal_dot, decimal_comma

    CollectWarnings: true,
    TrimValues:      true,
    CollapseSpaces:  false,
    TrimLines:       false,
    SkipEmptyLines:  false,
    LineSeparator:   "\n",
    AllowOvernightTimeWindow: false,
}
```

## Compiled Templates

For repeated use, pre-compile the template:

```go
t, err := routexlimport.Parse(template)
if err != nil {
    log.Fatal(err)
}
for _, batch := range batches {
    result, err := t.RenderString(batch, opts)
    // ...
}
```

## License

MIT
