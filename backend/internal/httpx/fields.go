package httpx

import (
	"errors"
	"fmt"
	"net/http"
)

// FieldErrors maps JSON field paths to public messages. Empty means the input is valid.
type FieldErrors map[string]string

func (e FieldErrors) Error() string { return "invalid fields" }

// Check records the message when the field is not valid.
func (e *FieldErrors) Check(valid bool, field, message string) {
	if valid {
		return
	}
	if *e == nil {
		*e = FieldErrors{}
	}
	(*e)[field] = message
}

// InvalidFields lets callers match base while WriteInvalid still finds the fields.
func InvalidFields(base error, fields FieldErrors) error {
	return fmt.Errorf("%w: %w", base, fields)
}

// WriteInvalid sends HTTP 400 with any field errors wrapped in err.
func WriteInvalid(w http.ResponseWriter, err error) {
	var fields FieldErrors
	errors.As(err, &fields)
	WriteError(w, http.StatusBadRequest, "validation_error", "Invalid input", fields)
}
