package httpx

import (
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParsePagination(t *testing.T) {
	for _, tc := range []struct {
		query       string
		page, limit int
	}{
		{"", 1, 20},
		{"page=3", 3, 20},
		{"limit=1", 1, 1},
		{"page=2&limit=100&status=open", 2, 100},
	} {
		r := httptest.NewRequest(http.MethodGet, "/?"+tc.query, nil)
		page, limit, err := ParsePagination(r)
		require.NoError(t, err)
		require.Equal(t, tc.page, page)
		require.Equal(t, tc.limit, limit)
	}
}

func TestParsePaginationRejectsInvalidQueries(t *testing.T) {
	for _, query := range []string{
		"page=", "page=0", "page=-1", "page=1.5", "page=1&page=2",
		"limit=", "limit=0", "limit=-1", "limit=101", "limit=all", "limit=1&limit=2",
		"page=%ZZ", "page=" + strconv.Itoa(math.MaxInt), "page=99999999999999999999",
	} {
		r := httptest.NewRequest(http.MethodGet, "/?"+query, nil)
		_, _, err := ParsePagination(r)
		require.Error(t, err, "%s", query)
	}
}
