package pagination

import (
	"github.com/cloudwego/hertz/pkg/app"
	"strconv"
)

// NormalizePaginationParams parses and normalizes the pagination parameters from query strings
func NormalizePaginationParams(c *app.RequestContext) (limit, offset, page int32) {
	// Parse limit parameter
	limitParam := c.Query("limit")
	limitInt64, err := strconv.ParseInt(limitParam, 10, 32)
	if err != nil || limitParam == "" {
		limit = DefaultPageSize
	} else {
		limit = int32(limitInt64)
	}

	// Parse offset parameter
	offsetParam := c.Query("offset")
	offsetInt64, err := strconv.ParseInt(offsetParam, 10, 32)
	if err != nil || offsetParam == "" {
		offset = int32((DefaultPageNumber - 1) * DefaultPageSize)
	} else {
		offset = int32(offsetInt64)
	}

	// Parse page parameter
	pageParam := c.Query("page")
	pageInt64, err := strconv.ParseInt(pageParam, 10, 32)
	if err != nil || pageParam == "" {
		page = DefaultPageNumber
	} else {
		page = int32(pageInt64)
	}

	return
}
