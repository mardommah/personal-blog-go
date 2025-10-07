package utils

import (
	"net/http"
	"strconv"
)

func Pagination(r *http.Request) (limit, offset int) {
	// default values
	limit = 10
	offset = 0

	// check query limit pada request jika terisi ganti default value dari limit
	if lim := r.URL.Query().Get("limit"); lim != "" {
		if parsed, err := strconv.Atoi(lim); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	// check value offset
	offs := r.URL.Query().Get("offset")

	if offs != "" {
		parsed, err := strconv.Atoi(offs)

		if err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	return
}

func PaginationTotalCounter(r http.Request) (limit, offset, page int) {
	limit = 10
	page = 1

	if lim := r.URL.Query().Get("limit"); lim != "" {
		if parsed, err := strconv.Atoi(lim); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	// check value of page
	pg := r.URL.Query().Get("page")

	if pg != "" {
		parsed, err := strconv.Atoi(pg)

		if err == nil && parsed >= 0 {
			page = parsed
		}
	}

	offset = (page - 1) * limit
	return
}
