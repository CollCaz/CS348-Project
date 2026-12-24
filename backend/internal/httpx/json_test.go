package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadJSON(t *testing.T) {
	type input struct {
		Item struct {
			ID int `json:"id"`
		} `json:"item"`
	}
	read := func(body string) (input, error) {
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		var dst input
		err := ReadJSON(httptest.NewRecorder(), r, &dst)
		return dst, err
	}

	valid := " " + `{"item":{"id":42}}`
	atLimit := valid + strings.Repeat(" ", maxRequestBytes-len(valid))
	dst, err := read(atLimit)
	require.NoError(t, err)
	require.Equal(t, 42, dst.Item.ID)

	for name, body := range map[string]string{
		"empty":          "",
		"whitespace":     "  \n",
		"malformed":      `{"item":`,
		"null":           "null",
		"array":          "[]",
		"unknown":        `{"secret":1}`,
		"nested unknown": `{"item":{"secret":1}}`,
		"wrong type":     `{"item":{"id":"secret"}}`,
		"second value":   valid + " null",
		"trailing junk":  valid + " xyz",
		"oversized":      atLimit + " ",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := read(body)
			require.Error(t, err)
			require.NotContains(t, err.Error(), "secret")
		})
	}
}

func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()
	WriteJSON(w, http.StatusCreated, map[string]int{"id": 7})
	require.Equal(t, http.StatusCreated, w.Code)
	require.Equal(t, "application/json", w.Header().Get("Content-Type"))
	require.JSONEq(t, `{"id":7}`, w.Body.String())

	w = httptest.NewRecorder()
	WriteJSON(w, http.StatusNoContent, nil)
	require.Equal(t, http.StatusNoContent, w.Code)
	require.Empty(t, w.Body.String())
	require.Empty(t, w.Header().Get("Content-Type"))
}

func TestWriteJSONRejectsInvalidOrOversizedResponses(t *testing.T) {
	for _, value := range []any{make(chan int), strings.Repeat("x", maxResponseBytes)} {
		w := httptest.NewRecorder()
		WriteJSON(w, http.StatusCreated, value)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		require.JSONEq(t, `{"error":{"code":"internal_error","message":"Internal server error"}}`, w.Body.String())
	}
}

func TestWriteError(t *testing.T) {
	w := httptest.NewRecorder()
	WriteError(w, http.StatusBadRequest, "validation_error", "Invalid input", map[string]string{"contact_phone": "Required"})
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.JSONEq(t, `{"error":{"code":"validation_error","message":"Invalid input","fields":{"contact_phone":"Required"}}}`, w.Body.String())

	w = httptest.NewRecorder()
	WriteError(w, http.StatusNotFound, "not_found", "Not found", nil)
	require.Equal(t, http.StatusNotFound, w.Code)
	require.JSONEq(t, `{"error":{"code":"not_found","message":"Not found"}}`, w.Body.String())

	w = httptest.NewRecorder()
	WriteError(w, http.StatusInternalServerError, "sql", "private details", map[string]string{"secret": "value"})
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.JSONEq(t, `{"error":{"code":"internal_error","message":"Internal server error"}}`, w.Body.String())
}
