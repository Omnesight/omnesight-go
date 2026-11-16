package omnesight

import "fmt"

// OmnesightError is the base error type for all SDK errors.
type OmnesightError struct {
	StatusCode int
	Message    string
	RequestID  string
}

func (e *OmnesightError) Error() string {
	if e.RequestID != "" {
		return fmt.Sprintf("omnesight: [%d] %s (request_id: %s)", e.StatusCode, e.Message, e.RequestID)
	}
	return fmt.Sprintf("omnesight: [%d] %s", e.StatusCode, e.Message)
}

// AuthenticationError indicates invalid or missing API credentials.
type AuthenticationError struct {
	OmnesightError
}

// RateLimitError indicates the API rate limit has been exceeded.
type RateLimitError struct {
	OmnesightError
	RetryAfter float64
}

// PolicyViolationError indicates an action was blocked by the governance firewall.
type PolicyViolationError struct {
	OmnesightError
	PolicyID string
	Reason   string
}

// NotFoundError indicates the requested resource was not found.
type NotFoundError struct {
	OmnesightError
}

// ServerError indicates a server-side failure.
type ServerError struct {
	OmnesightError
}

// newAPIError creates the appropriate typed error from an HTTP status code.
func newAPIError(statusCode int, message, requestID string) error {
	base := OmnesightError{
		StatusCode: statusCode,
		Message:    message,
		RequestID:  requestID,
	}
	switch {
	case statusCode == 401:
		return &AuthenticationError{OmnesightError: base}
	case statusCode == 403:
		return &PolicyViolationError{OmnesightError: base}
	case statusCode == 404:
		return &NotFoundError{OmnesightError: base}
	case statusCode == 429:
		return &RateLimitError{OmnesightError: base}
	case statusCode >= 500:
		return &ServerError{OmnesightError: base}
	default:
		return &base
	}
}
