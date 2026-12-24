package httpx

import (
	"errors"
	"math"
	"net/http"
	"net/url"
	"strconv"
)

func ParsePagination(r *http.Request) (page, limit int, err error) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return 0, 0, errors.New("invalid query string")
	}

	parse := func(key string, fallback int) int {
		values, ok := query[key]
		if !ok {
			return fallback
		}
		if len(values) != 1 {
			return 0
		}
		n, err := strconv.Atoi(values[0])
		if err != nil {
			return 0
		}
		return n
	}

	page, limit = parse("page", 1), parse("limit", 20)
	// The repository computes its offset as (page - 1) * limit.
	if page < 1 || limit < 1 || limit > 100 || page-1 > math.MaxInt/limit {
		return 0, 0, errors.New("invalid page or limit")
	}
	return page, limit, nil
}
