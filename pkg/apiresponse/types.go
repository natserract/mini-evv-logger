package apiresponse

import (
	"fmt"

	"github.com/natserract/mini-evv-logger/pkg/pagination"
)

// Error contains the error code and message returned by the API
type ErrResponse struct {
	Code    string `json:"code"`
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    string `json:"data,omitempty"`
}

// Error returns a string for the error and satisfies the error interface
func (e ErrResponse) Error() string {
	out := fmt.Sprintf("api error %d", e.Status)
	if e.Message != "" {
		out += ": " + e.Message
	}
	if e.Data != "" {
		out += ": " + e.Data
	}
	return out
}

type OKResponse[T interface{}] struct {
	Code    string `json:"code"`
	Status  int    `json:"status"`
	Message string `json:"message,omitempty"`
	Data    T      `json:"data"`
}

type OKPaginatedPageResponse[T any] struct {
	Code    string   `json:"code"`
	Status  int      `json:"status"`
	Message string   `json:"message,omitempty"`
	Data    T        `json:"data"`
	Meta    PageMeta `json:"meta"`
}

type OKPaginatedCursorResponse[T interface{}] struct {
	Code    string     `json:"code"`
	Status  int        `json:"status"`
	Message string     `json:"message,omitempty"`
	Data    T          `json:"data"`
	Meta    CursorMeta `json:"meta"`
}

type CursorMeta struct {
	Cursors Cursors `json:"cursors"`
	Limit   int     `json:"limit"`
}

type PageMeta = *pagination.Pagination

type Cursors struct {
	Previous *string `json:"previous"`
	Current  string  `json:"current"`
	Next     *string `json:"next"`
}
