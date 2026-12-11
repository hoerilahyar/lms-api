// The response package standardizes the JSON format across all endpoints.
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/hoerilahyar/lms-api/pkg/apperror"
)

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Meta    *Meta  `json:"meta,omitempty"`
}

type ErrorResponse struct {
	Success bool   `json:"success"`
	Code    string `json:"code"`
	Error   string `json:"error"`
	Message string `json:"message"`
	Errors  any    `json:"errors,omitempty"`
	Data    any    `json:"data"`
}

type Meta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

func OK(c *gin.Context, message string, data any) {
	c.JSON(http.StatusOK, Response{Success: true, Message: message, Data: data})
}

func Created(c *gin.Context, message string, data any) {
	c.JSON(http.StatusCreated, Response{Success: true, Message: message, Data: data})
}

// Maps any error to an AppError, then terminates the request.
func Error(c *gin.Context, err error) {
	write(c, err, nil)
}

// ValidationError is the same as Error, with the addition of input error details.
func ValidationError(c *gin.Context, details any) {
	write(c, apperror.ErrValidation, details)
}

func write(c *gin.Context, err error, details any) {
	appErr := apperror.Map(err)

	// The cause of a 5xx error is logged by RequestLogger and is not sent to the client.
	if appErr.HTTPStatus >= http.StatusInternalServerError {
		_ = c.Error(err)
	}

	c.AbortWithStatusJSON(appErr.HTTPStatus, ErrorResponse{
		Code:    appErr.Code,
		Error:   appErr.Name,
		Message: appErr.Message,
		Errors:  details,
	})
}

func Paginated(c *gin.Context, message string, data any, meta *Meta) {
	c.JSON(http.StatusOK, Response{Success: true, Message: message, Data: data, Meta: meta})
}
