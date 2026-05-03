package handler

import (
	"errors"
	"fmt"

	"net/http"
    "github.com/leonardo1317/agent-core/internal/infrastructure/handler/contracts"
	"github.com/leonardo1317/agent-core/internal/domain/apperrors"
)

type HttpError struct {
    Status int
    AppErr *apperrors.AppError
}

func (e *HttpError) Error() string {
    return fmt.Sprintf("%d: %s", e.Status, e.AppErr.Error())
}

func (e *HttpError) Unwrap() error {
    return e.AppErr
}

func NewHttpError(appErr *apperrors.AppError, status int) *HttpError {
    return &HttpError{
        Status: status,
        AppErr: appErr,
    }
}

func HandleError(err error) (int, contracts.ErrorResponse) {
    if httpErr, ok := errors.AsType[*HttpError](err); ok {
        return httpErr.Status, contracts.ErrorResponse{
            Code:    httpErr.AppErr.Code,
            Message: httpErr.AppErr.Message,
            Status:  httpErr.Status,
        }
    }

    return http.StatusInternalServerError, contracts.ErrorResponse{
        Code:    "internal_error",
        Message: "an unexpected error occurred",
        Status:  http.StatusInternalServerError,
    }
}