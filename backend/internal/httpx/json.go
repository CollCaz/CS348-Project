package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

const (
	maxRequestBytes  = 64 << 10
	maxResponseBytes = 4 << 20
)

// ReadJSON decodes one object into a request struct. The handler validates its fields.
func ReadJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestBytes))
	if err != nil || !json.Valid(body) || bytes.TrimSpace(body)[0] != '{' {
		return errors.New("invalid JSON body")
	}

	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("invalid JSON fields")
	}
	return nil
}

// WriteJSON always replaces internal server errors with a safe public message.
func WriteJSON(w http.ResponseWriter, status int, value any) {
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}

	// Encode before committing the status so a failed response can still return 500.
	body, err := json.Marshal(value)
	if err != nil || len(body) > maxResponseBytes || status == http.StatusInternalServerError {
		status = http.StatusInternalServerError
		body = []byte(`{"error":{"code":"internal_error","message":"Internal server error"}}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(body)
}

// WriteError takes a public message and optional field errors.
func WriteError(w http.ResponseWriter, status int, code, message string, fields map[string]string) {
	detail := map[string]any{"code": code, "message": message}
	if len(fields) > 0 {
		detail["fields"] = fields
	}
	WriteJSON(w, status, map[string]any{"error": detail})
}
