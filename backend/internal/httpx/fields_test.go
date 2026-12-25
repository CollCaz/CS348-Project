package httpx

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWriteInvalid(t *testing.T) {
	base := errors.New("private detail")
	var fields FieldErrors
	fields.Check(true, "name", "unused")
	require.Empty(t, fields)
	fields.Check(false, "contact_phone", "Required")
	err := InvalidFields(base, fields)
	require.ErrorIs(t, err, base)

	for _, tc := range []struct {
		err  error
		want string
	}{
		{err, `{"error":{"code":"validation_error","message":"Invalid input","fields":{"contact_phone":"Required"}}}`},
		{base, `{"error":{"code":"validation_error","message":"Invalid input"}}`},
	} {
		w := httptest.NewRecorder()
		WriteInvalid(w, tc.err)
		require.Equal(t, http.StatusBadRequest, w.Code)
		require.JSONEq(t, tc.want, w.Body.String())
	}
}
