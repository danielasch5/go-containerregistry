package transport

import (
	"net/http"
)

// shouldRetry determines if a request should be retried based on the error and request method.
func shouldRetry(req *http.Request, err error) bool {
	if err == nil {
		return false
	}

	// Only retry idempotent methods or requests with a GetBody function.
	switch req.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	case http.MethodPost, http.MethodPatch, http.MethodPut:
		// If the body is not rewindable, we cannot safely retry.
		return req.GetBody != nil
	default:
		return false
	}
}