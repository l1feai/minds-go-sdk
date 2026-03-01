package akasha

import "fmt"

// Error represents an API error.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.Details != nil {
		return fmt.Sprintf("akasha: %s (code %d, details: %v)", e.Message, e.Code, e.Details)
	}
	return fmt.Sprintf("akasha: %s (code %d)", e.Message, e.Code)
}

// IsNotFound returns true if the error is a 404.
func (e *Error) IsNotFound() bool {
	return e.Code == 404
}

// IsUnauthorized returns true if the error is a 401.
func (e *Error) IsUnauthorized() bool {
	return e.Code == 401
}

// IsForbidden returns true if the error is a 403.
func (e *Error) IsForbidden() bool {
	return e.Code == 403
}

// IsConflict returns true if the error is a 409.
func (e *Error) IsConflict() bool {
	return e.Code == 409
}

// IsRateLimit returns true if the error is a 429.
func (e *Error) IsRateLimit() bool {
	return e.Code == 429
}

// IsServerError returns true if the error is a 5xx.
func (e *Error) IsServerError() bool {
	return e.Code >= 500 && e.Code < 600
}
