package apperror

import (
	"fmt"
)

type AppError struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
	Cause      error  `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

func New(
	code string,
	name string,
	message string,
	status int,
) *AppError {
	return &AppError{
		Code:       code,
		Name:       name,
		Message:    message,
		HTTPStatus: status,
	}
}

func Wrap(
	appErr *AppError,
	cause error,
) *AppError {
	return &AppError{
		Code:       appErr.Code,
		Name:       appErr.Name,
		Message:    appErr.Message,
		HTTPStatus: appErr.HTTPStatus,
		Cause:      cause,
	}
}

func (e *AppError) WithMessage(message string) *AppError {
	return &AppError{
		Code:       e.Code,
		Name:       e.Name,
		Message:    message,
		HTTPStatus: e.HTTPStatus,
		Cause:      e.Cause,
	}
}

func (e *AppError) WithCause(cause error) *AppError {
	return Wrap(e, cause)
}

func (e *AppError) String() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}
