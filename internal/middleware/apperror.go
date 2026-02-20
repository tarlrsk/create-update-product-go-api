package middleware

import "fmt"

// AppError represents an application-level error with an HTTP status code and error code.
// Handlers pass this to c.Error() and the ResponseMiddleware writes the envelope automatically.
type AppError struct {
	Status    int
	ErrorCode string
	Cause     error
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.ErrorCode, e.Cause)
	}
	return e.ErrorCode
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

// NewBadRequest creates an AppError for 400 responses.
func NewBadRequest(errorCode string) *AppError {
	return &AppError{Status: 400, ErrorCode: errorCode}
}

// NewNotFound creates an AppError for 404 responses.
func NewNotFound(errorCode string) *AppError {
	return &AppError{Status: 404, ErrorCode: errorCode}
}

// NewInternalError creates an AppError for 500 responses.
func NewInternalError(cause error) *AppError {
	return &AppError{Status: 500, ErrorCode: "INTERNAL_ERROR", Cause: cause}
}
