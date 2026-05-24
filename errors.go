package routexlimport

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidTemplate = errors.New("invalid template")
	ErrMissingField    = errors.New("missing field")
	ErrValidation      = errors.New("validation error")
)

type TemplateError struct {
	Message string
	Offset  int
}

func (e *TemplateError) Error() string {
	return fmt.Sprintf("template error at offset %d: %s", e.Offset, e.Message)
}

func (e *TemplateError) Unwrap() error {
	return ErrInvalidTemplate
}

type FieldError struct {
	RowIndex int
	Field    string
	Message  string
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("field error at row %d, field %q: %s", e.RowIndex, e.Field, e.Message)
}

func (e *FieldError) Unwrap() error {
	return ErrMissingField
}

type ValidationError struct {
	RowIndex int
	Field    string
	Value    string
	Message  string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error at row %d, field %q (value %q): %s", e.RowIndex, e.Field, e.Value, e.Message)
}

func (e *ValidationError) Unwrap() error {
	return ErrValidation
}
