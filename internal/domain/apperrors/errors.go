package apperrors

import "fmt"

type AppError struct {
    Code    string
    Message string
    Err     error
}

func (appError *AppError) Error() string {
    if appError.Err != nil {
        return fmt.Sprintf("%s: %v", appError.Message, appError.Err)
    }

    return appError.Message
}

func (appError *AppError) Unwrap() error { 
	return appError.Err 
}

func NewAppError(code string, message string, err error) *AppError {
    return &AppError{
        Code:    code,
        Message: message,
        Err:     err,
    }
}
