package retry

import (
	"errors"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestClassify_TransientHTTPErrors verifies transient HTTP errors are classified correctly
func TestClassify_TransientHTTPErrors(t *testing.T) {
	testCases := []struct {
		name       string
		statusCode int
		wantRetry  bool
		category   ErrorCategory
	}{
		{"HTTP 429 Too Many Requests", 429, true, ErrorCategoryRateLimit},
		{"HTTP 500 Internal Server Error", 500, true, ErrorCategoryTransient},
		{"HTTP 502 Bad Gateway", 502, true, ErrorCategoryTransient},
		{"HTTP 503 Service Unavailable", 503, true, ErrorCategoryTransient},
		{"HTTP 504 Gateway Timeout", 504, true, ErrorCategoryTransient},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := &HTTPError{
				StatusCode: tc.statusCode,
				Message:    fmt.Sprintf("HTTP %d error", tc.statusCode),
			}

			result := Classify(err)

			assert.Equal(t, tc.category, result.Category)
			assert.Equal(t, tc.wantRetry, result.Retryable)
			assert.NotEmpty(t, result.Reason)
		})
	}
}

// TestClassify_PermanentHTTPErrors verifies permanent HTTP errors are classified correctly
func TestClassify_PermanentHTTPErrors(t *testing.T) {
	testCases := []struct {
		name       string
		statusCode int
		wantRetry  bool
		category   ErrorCategory
	}{
		{"HTTP 400 Bad Request", 400, false, ErrorCategoryPermanent},
		{"HTTP 401 Unauthorized", 401, false, ErrorCategoryPermanent},
		{"HTTP 403 Forbidden", 403, false, ErrorCategoryPermanent},
		{"HTTP 404 Not Found", 404, false, ErrorCategoryPermanent},
		{"HTTP 422 Unprocessable Entity", 422, false, ErrorCategoryPermanent},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := &HTTPError{
				StatusCode: tc.statusCode,
				Message:    fmt.Sprintf("HTTP %d error", tc.statusCode),
			}

			result := Classify(err)

			assert.Equal(t, tc.category, result.Category)
			assert.Equal(t, tc.wantRetry, result.Retryable)
			assert.NotEmpty(t, result.Reason)
		})
	}
}

// TestClassify_RateLimitWithRetryAfter verifies rate limit with Retry-After header
func TestClassify_RateLimitWithRetryAfter(t *testing.T) {
	retryAfter := 60 * time.Second

	err := &HTTPError{
		StatusCode: 429,
		Message:    "Rate limit exceeded",
		RetryAfter: retryAfter,
	}

	result := Classify(err)

	assert.Equal(t, ErrorCategoryRateLimit, result.Category)
	assert.True(t, result.Retryable)
	assert.Equal(t, retryAfter, result.RetryAfter)
	assert.Contains(t, result.Reason, "rate limit")
}

// TestClassify_NetworkErrors verifies network errors are classified as transient
func TestClassify_NetworkErrors(t *testing.T) {
	testCases := []struct {
		name  string
		err   error
		check func(*testing.T, ClassificationResult)
	}{
		{
			name: "Connection refused",
			err:  &net.OpError{Op: "dial", Err: errors.New("connection refused")},
			check: func(t *testing.T, result ClassificationResult) {
				assert.Equal(t, ErrorCategoryTransient, result.Category)
				assert.True(t, result.Retryable)
				assert.Contains(t, result.Reason, "network")
			},
		},
		{
			name: "DNS lookup failure",
			err:  &net.DNSError{Err: "no such host", IsNotFound: true},
			check: func(t *testing.T, result ClassificationResult) {
				assert.Equal(t, ErrorCategoryTransient, result.Category)
				assert.True(t, result.Retryable)
				assert.Contains(t, result.Reason, "DNS")
			},
		},
		{
			name: "Network timeout",
			err:  &net.OpError{Op: "read", Err: errors.New("i/o timeout")},
			check: func(t *testing.T, result ClassificationResult) {
				assert.Equal(t, ErrorCategoryTimeout, result.Category)
				assert.True(t, result.Retryable)
				assert.Contains(t, result.Reason, "timeout")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := Classify(tc.err)
			tc.check(t, result)
		})
	}
}

// TestClassify_TimeoutErrors verifies timeout errors get special handling
func TestClassify_TimeoutErrors(t *testing.T) {
	testCases := []struct {
		name string
		err  error
	}{
		{"Generic timeout", errors.New("request timeout")},
		{"Context deadline exceeded", errors.New("context deadline exceeded")},
		{"Gateway timeout", &HTTPError{StatusCode: 504, Message: "Gateway Timeout"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := Classify(tc.err)

			assert.True(t, result.Retryable)
			if tc.name == "Gateway timeout" {
				assert.Equal(t, ErrorCategoryTransient, result.Category)
			} else {
				assert.Equal(t, ErrorCategoryTimeout, result.Category)
			}
		})
	}
}

// TestClassify_NilError verifies nil error handling
func TestClassify_NilError(t *testing.T) {
	result := Classify(nil)

	assert.Equal(t, ErrorCategoryPermanent, result.Category)
	assert.False(t, result.Retryable)
	assert.Contains(t, result.Reason, "nil")
}

// TestClassify_UnknownErrors verifies unknown errors default to transient
func TestClassify_UnknownErrors(t *testing.T) {
	testCases := []struct {
		name string
		err  error
	}{
		{"Generic error", errors.New("something went wrong")},
		{"Custom error", fmt.Errorf("custom error: %w", errors.New("base"))},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := Classify(tc.err)

			// Unknown errors default to transient (fail-open)
			assert.Equal(t, ErrorCategoryTransient, result.Category)
			assert.True(t, result.Retryable)
			assert.Contains(t, result.Reason, "unknown")
		})
	}
}

// TestClassify_ProviderSpecificErrors verifies provider-specific error handling
func TestClassify_ProviderSpecificErrors(t *testing.T) {
	testCases := []struct {
		name      string
		err       error
		category  ErrorCategory
		retryable bool
	}{
		{
			name: "Provider rate limit",
			err: &ProviderError{
				Code:    "RATE_LIMIT_EXCEEDED",
				Message: "Rate limit exceeded",
			},
			category:  ErrorCategoryRateLimit,
			retryable: true,
		},
		{
			name: "Provider invalid recipient",
			err: &ProviderError{
				Code:    "INVALID_RECIPIENT",
				Message: "Invalid recipient format",
			},
			category:  ErrorCategoryPermanent,
			retryable: false,
		},
		{
			name: "Provider temporary error",
			err: &ProviderError{
				Code:    "TEMPORARY_ERROR",
				Message: "Temporary unavailable",
			},
			category:  ErrorCategoryTransient,
			retryable: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := Classify(tc.err)

			assert.Equal(t, tc.category, result.Category)
			assert.Equal(t, tc.retryable, result.Retryable)
		})
	}
}

// TestClassify_InvalidCredentials verifies credential errors are permanent
func TestClassify_InvalidCredentials(t *testing.T) {
	err := &HTTPError{
		StatusCode: 401,
		Message:    "Invalid API credentials",
	}

	result := Classify(err)

	assert.Equal(t, ErrorCategoryPermanent, result.Category)
	assert.False(t, result.Retryable)
	assert.Contains(t, result.Reason, "authentication")
}

// TestClassify_QuotaExceeded verifies quota errors are rate limits
func TestClassify_QuotaExceeded(t *testing.T) {
	err := &ProviderError{
		Code:    "QUOTA_EXCEEDED",
		Message: "Monthly quota exceeded",
	}

	result := Classify(err)

	assert.Equal(t, ErrorCategoryRateLimit, result.Category)
	assert.True(t, result.Retryable)
	assert.Contains(t, result.Reason, "quota")
}
