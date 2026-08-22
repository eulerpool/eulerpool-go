package eulerpool

import "fmt"

// APIError is the base error type for all Eulerpool API errors.
type APIError struct {
	Status  int    `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("eulerpool: %s (status %d)", e.Message, e.Status)
}

type AuthenticationError struct{ APIError }
type NotFoundError struct{ APIError }
type BadRequestError struct{ APIError }
type ServerError struct{ APIError }

type RateLimitError struct {
	APIError
	RetryAfter int
}

func newError(status int, message string) error {
	switch {
	case status == 400:
		return &BadRequestError{APIError{Status: 400, Code: "bad_request", Message: message}}
	case status == 401:
		return &AuthenticationError{APIError{Status: 401, Code: "authentication_error", Message: message}}
	case status == 404:
		return &NotFoundError{APIError{Status: 404, Code: "not_found", Message: message}}
	case status == 429:
		return &RateLimitError{APIError: APIError{Status: 429, Code: "rate_limit_exceeded", Message: message}}
	case status >= 500:
		return &ServerError{APIError{Status: status, Code: "server_error", Message: message}}
	default:
		return &APIError{Status: status, Code: "api_error", Message: message}
	}
}
