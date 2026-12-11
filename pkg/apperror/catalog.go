package apperror

import "net/http"

var (
	// 400 Bad Request
	ErrBadRequest = New(
		"LMS-400-001",
		"BAD_REQUEST",
		"Bad request",
		http.StatusBadRequest,
	)

	ErrValidation = New(
		"LMS-400-002",
		"VALIDATION_ERROR",
		"Validation failed",
		http.StatusBadRequest,
	)

	ErrInvalidParameter = New(
		"LMS-400-003",
		"INVALID_PARAMETER",
		"Invalid parameter",
		http.StatusBadRequest,
	)

	// 401 Unauthorized
	ErrUnauthorized = New(
		"LMS-401-001",
		"UNAUTHORIZED",
		"Authentication required",
		http.StatusUnauthorized,
	)

	ErrInvalidToken = New(
		"LMS-401-002",
		"INVALID_TOKEN",
		"Invalid authentication token",
		http.StatusUnauthorized,
	)

	ErrTokenExpired = New(
		"LMS-401-003",
		"TOKEN_EXPIRED",
		"Authentication token expired",
		http.StatusUnauthorized,
	)

	// 403 Forbidden
	ErrForbidden = New(
		"LMS-403-001",
		"FORBIDDEN",
		"Access denied",
		http.StatusForbidden,
	)

	ErrPermissionDenied = New(
		"LMS-403-002",
		"PERMISSION_DENIED",
		"Insufficient permission",
		http.StatusForbidden,
	)

	// 404 Not Found
	ErrNotFound = New(
		"LMS-404-001",
		"DATA_NOT_FOUND",
		"Data not found",
		http.StatusNotFound,
	)

	ErrUserNotFound = New(
		"LMS-404-002",
		"USER_NOT_FOUND",
		"User not found",
		http.StatusNotFound,
	)

	ErrRoleNotFound = New(
		"LMS-404-003",
		"ROLE_NOT_FOUND",
		"Role not found",
		http.StatusNotFound,
	)

	ErrPermissionNotFound = New(
		"LMS-404-004",
		"PERMISSION_NOT_FOUND",
		"Permission not found",
		http.StatusNotFound,
	)

	// 409 Conflict
	ErrDuplicate = New(
		"LMS-409-001",
		"DUPLICATE_DATA",
		"Data already exists",
		http.StatusConflict,
	)

	ErrForeignKeyConflict = New(
		"LMS-409-002",
		"FOREIGN_KEY_CONFLICT",
		"Data is still referenced by another record",
		http.StatusConflict,
	)

	ErrAlreadyExists = New(
		"LMS-409-003",
		"ALREADY_EXISTS",
		"Data already exists",
		http.StatusConflict,
	)

	// 422 Unprocessable Entity
	ErrBusinessRule = New(
		"LMS-422-001",
		"INVALID_BUSINESS_RULE",
		"Business rule validation failed",
		http.StatusUnprocessableEntity,
	)

	// 429 Too Many Requests
	ErrTooManyRequests = New(
		"LMS-429-001",
		"TOO_MANY_REQUESTS",
		"Too many requests",
		http.StatusTooManyRequests,
	)

	// 500 Internal Server Error
	ErrInternal = New(
		"LMS-500-001",
		"INTERNAL_ERROR",
		"Internal server error",
		http.StatusInternalServerError,
	)

	ErrDatabase = New(
		"LMS-500-002",
		"DATABASE_ERROR",
		"Database operation failed",
		http.StatusInternalServerError,
	)

	// 503 Service Unavailable
	ErrServiceUnavailable = New(
		"LMS-503-001",
		"SERVICE_UNAVAILABLE",
		"Service temporarily unavailable",
		http.StatusServiceUnavailable,
	)

	// 504 Gateway Timeout
	ErrTimeout = New(
		"LMS-504-001",
		"REQUEST_TIMEOUT",
		"Request timed out",
		http.StatusGatewayTimeout,
	)
)
