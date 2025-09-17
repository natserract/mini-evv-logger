package apperrs

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/natserract/mini-evv-logger/pkg/apiresponse"
	"github.com/natserract/mini-evv-logger/pkg/errs"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/pkg/sentryutil"
)

// AppError is a wrapper for custom error messages that retains the original error type.
type AppError struct {
	msg  string
	err  error
	code int
}

// Error implements the error interface for AppError
func (ce *AppError) Error() string {
	return ce.msg
}

// Unwrap returns the original error for comparison with errors.Is
func (ce *AppError) Unwrap() error {
	return ce.err
}

func (ce *AppError) Detail() string {
	return ce.msg
}

// NewAppError creates a new AppError with the given message and original error
func NewAppError(message string, originalErr error, code int) error {
	return &AppError{
		msg:  message,
		err:  originalErr,
		code: code,
	}
}

func HTTPError(c *app.RequestContext, err error, log logger.Logger) {
	log.Errorf(fmt.Sprintf("[error_handler] err: %v", err))

	var appErr *AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.code, apiresponse.ErrResponse{
			Code:    appErr.err.Error(),
			Status:  appErr.code,
			Message: appErr.Detail(),
		})
		c.Abort()

		if appErr.code == 500 {
			sentryutil.SentryErrorWithContext(err, c)
		}
		return
	}

	sentryutil.SentryErrorWithContext(err, c)
	c.JSON(http.StatusInternalServerError, apiresponse.ErrResponse{
		Code:    errs.ErrServerError.Error(),
		Status:  http.StatusInternalServerError,
		Message: errs.ErrorDescriptions[errs.ErrServerError],
	})
	c.Abort()
	return
}
