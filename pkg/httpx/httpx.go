// Package httpx berisi helper request yang dipakai semua handler.
package httpx

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/hoerilahyar/lms-api/pkg/apperror"
	"github.com/hoerilahyar/lms-api/pkg/response"
)

// BindJSON reads and validates the body. If false, the response has already been sent.
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		response.ValidationError(c, gin.H{"body": err.Error()})
		return false
	}
	return true
}

// ParamID reads a path parameter in the form of a positive ID.
func ParamID(c *gin.Context, name string) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, apperror.ErrInvalidParameter.WithMessage("Invalid "+name))
		return 0, false
	}
	return id, true
}
