package httpapi

import (
	"net/http"
	"strconv"
)

type Pagination struct {
	Page     int
	PageSize int
	Offset   int
	Q        string
	Status   string
}

func ParsePagination(r *http.Request) (Pagination, error) {
	page := 1
	pageSize := 20
	if raw := r.URL.Query().Get("page"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			return Pagination{}, errInvalidPagination
		}
		page = parsed
	}
	if raw := r.URL.Query().Get("page_size"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 200 {
			return Pagination{}, errInvalidPagination
		}
		pageSize = parsed
	}
	return Pagination{
		Page: page, PageSize: pageSize, Offset: (page - 1) * pageSize,
		Q: r.URL.Query().Get("q"), Status: r.URL.Query().Get("status"),
	}, nil
}

var errInvalidPagination = &paginationError{}

type paginationError struct{}

func (*paginationError) Error() string { return "invalid pagination" }
