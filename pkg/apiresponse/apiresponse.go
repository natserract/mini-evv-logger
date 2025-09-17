package apiresponse

import (
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/natserract/mini-evv-logger/pkg/pagination"
)

type AppOk string

var (
	CodeStatusOK      AppOk = "ok"
	CodeStatusCreated AppOk = "created"
)

func RespondWithPaginateCursor[T any](message string, data T, meta CursorMeta) OKPaginatedCursorResponse[T] {
	return OKPaginatedCursorResponse[T]{
		Code:    string(CodeStatusOK),
		Status:  consts.StatusOK,
		Message: message,
		Data:    data,
		Meta:    meta,
	}
}

func RespondWithPaginatePage[T any](
	message string,
	data []T,
	opts pagination.PageOptions,
	totalItems *int64,
) OKPaginatedPageResponse[[]T] {
	resp := pagination.NewPage(data, opts, totalItems)

	return OKPaginatedPageResponse[[]T]{
		Code:    string(CodeStatusOK),
		Status:  consts.StatusOK,
		Message: message,
		Data:    resp.Items,
		Meta:    resp.Pagination,
	}
}
