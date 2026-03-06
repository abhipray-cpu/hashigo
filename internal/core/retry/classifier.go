package retry

import (
	"errors"
	"net"
	"strings"
	"time"
)

// ErrorCategory represents the category of an error for retry logic
type ErrorCategory int

const (
	// ErrorCategoryTransient indicates a temporary error that should be retried
	ErrorCategoryTransient ErrorCategory = iota
	// ErrorCategoryPermanent indicates a permanent error that should go to DLQ
	ErrorCategoryPermanent
	// ErrorCategoryRateLimit indicates rate limiting that requires backoff
	ErrorCategoryRateLimit
	// ErrorCategoryTimeout indicates a timeout error that may need longer duration
	ErrorCategoryTimeout
)

// ClassificationResult contains the result of error classification
type ClassificationResult struct {
	Category   ErrorCategory
	Retryable  bool
	RetryAfter time.Duration // For rate-limit errors
	Reason     string
}

// HTTPError represents an HTTP error with status code
type HTTPError struct {
	StatusCode int
	Message    string
	RetryAfter time.Duration
}

func (e *HTTPError) Error() string {
	return e.Message
}

// ProviderError represents a provider-specific error
type ProviderError struct {
	Code    string
	Message string
}

func (e *ProviderError) Error() string {
	return e.Message
}

// Classify categorizes an error for retry logic
func Classify(err error) ClassificationResult {
	if err == nil {
		return ClassificationResult{
			Category:  ErrorCategoryPermanent,
			Retryable: false,
			Reason:    "nil error provided",
		}
	}

	// Check for HTTP errors
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		return classifyHTTPError(httpErr)
	}

	// Check for provider-specific errors
	var providerErr *ProviderError
	if errors.As(err, &providerErr) {
		return classifyProviderError(providerErr)
	}

	// Check for network errors
	var netOpErr *net.OpError
	if errors.As(err, &netOpErr) {
		return classifyNetworkError(netOpErr)
	}

	// Check for DNS errors
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return ClassificationResult{
			Category:  ErrorCategoryTransient,
			Retryable: true,
			Reason:    "DNS lookup failure - transient network error",
		}
	}

	// Check for timeout errors by message
	if isTimeoutError(err) {
		return ClassificationResult{
			Category:  ErrorCategoryTimeout,
			Retryable: true,
			Reason:    "timeout error - retryable with longer duration",
		}
	}

	// Default: unknown errors are transient (fail-open strategy)
	return ClassificationResult{
		Category:  ErrorCategoryTransient,
		Retryable: true,
		Reason:    "unknown error - defaulting to transient",
	}
}

// classifyHTTPError categorizes HTTP errors
func classifyHTTPError(err *HTTPError) ClassificationResult {
	switch err.StatusCode {
	// Rate limiting
	case 429:
		return ClassificationResult{
			Category:   ErrorCategoryRateLimit,
			Retryable:  true,
			RetryAfter: err.RetryAfter,
			Reason:     "rate limit exceeded - retry after backoff",
		}

	// Transient server errors
	case 500, 502, 503, 504:
		return ClassificationResult{
			Category:  ErrorCategoryTransient,
			Retryable: true,
			Reason:    "server error - transient and retryable",
		}

	// Permanent client errors
	case 400:
		return ClassificationResult{
			Category:  ErrorCategoryPermanent,
			Retryable: false,
			Reason:    "bad request - permanent error",
		}

	case 401:
		return ClassificationResult{
			Category:  ErrorCategoryPermanent,
			Retryable: false,
			Reason:    "authentication failed - permanent error",
		}

	case 403:
		return ClassificationResult{
			Category:  ErrorCategoryPermanent,
			Retryable: false,
			Reason:    "forbidden - permanent error",
		}

	case 404:
		return ClassificationResult{
			Category:  ErrorCategoryPermanent,
			Retryable: false,
			Reason:    "not found - permanent error",
		}

	case 422:
		return ClassificationResult{
			Category:  ErrorCategoryPermanent,
			Retryable: false,
			Reason:    "unprocessable entity - permanent error",
		}

	default:
		// Unknown HTTP status codes default to transient
		return ClassificationResult{
			Category:  ErrorCategoryTransient,
			Retryable: true,
			Reason:    "unknown HTTP status - defaulting to transient",
		}
	}
}

// classifyProviderError categorizes provider-specific errors
func classifyProviderError(err *ProviderError) ClassificationResult {
	code := strings.ToUpper(err.Code)

	switch {
	case strings.Contains(code, "RATE_LIMIT"):
		return ClassificationResult{
			Category:  ErrorCategoryRateLimit,
			Retryable: true,
			Reason:    "provider rate limit - retry with backoff",
		}

	case strings.Contains(code, "QUOTA"):
		return ClassificationResult{
			Category:  ErrorCategoryRateLimit,
			Retryable: true,
			Reason:    "quota exceeded - retry later",
		}

	case strings.Contains(code, "INVALID_RECIPIENT"):
		return ClassificationResult{
			Category:  ErrorCategoryPermanent,
			Retryable: false,
			Reason:    "invalid recipient - permanent error",
		}

	case strings.Contains(code, "TEMPORARY"):
		return ClassificationResult{
			Category:  ErrorCategoryTransient,
			Retryable: true,
			Reason:    "temporary provider error - retryable",
		}

	default:
		// Unknown provider errors default to transient
		return ClassificationResult{
			Category:  ErrorCategoryTransient,
			Retryable: true,
			Reason:    "unknown provider error - defaulting to transient",
		}
	}
}

// classifyNetworkError categorizes network operation errors
func classifyNetworkError(err *net.OpError) ClassificationResult {
	if err.Timeout() {
		return ClassificationResult{
			Category:  ErrorCategoryTimeout,
			Retryable: true,
			Reason:    "network timeout - retryable",
		}
	}

	errStr := strings.ToLower(err.Error())

	if strings.Contains(errStr, "connection refused") {
		return ClassificationResult{
			Category:  ErrorCategoryTransient,
			Retryable: true,
			Reason:    "network connection refused - transient error",
		}
	}

	if strings.Contains(errStr, "timeout") {
		return ClassificationResult{
			Category:  ErrorCategoryTimeout,
			Retryable: true,
			Reason:    "network timeout - retryable",
		}
	}

	// Other network errors are transient
	return ClassificationResult{
		Category:  ErrorCategoryTransient,
		Retryable: true,
		Reason:    "network error - transient and retryable",
	}
}

// isTimeoutError checks if an error is a timeout error based on its message
func isTimeoutError(err error) bool {
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "timeout") ||
		strings.Contains(errStr, "deadline exceeded")
}
