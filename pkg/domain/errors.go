package domain

import (
	"errors"
	"fmt"
)

// Sentinel errors for domain validation
var (
	// ErrInvalidRecipient indicates the recipient is invalid or missing required fields
	ErrInvalidRecipient = errors.New("invalid recipient")

	// ErrInvalidPriority indicates an invalid priority value
	ErrInvalidPriority = errors.New("invalid priority")

	// ErrInvalidStatus indicates an invalid status value
	ErrInvalidStatus = errors.New("invalid status")

	// ErrInvalidChannel indicates an invalid channel value
	ErrInvalidChannel = errors.New("invalid channel")

	// ErrInvalidTransition indicates an invalid status transition was attempted
	ErrInvalidTransition = errors.New("invalid status transition")

	// ErrNotificationExpired indicates the notification has expired and cannot be sent
	ErrNotificationExpired = errors.New("notification has expired")

	// ErrMaxRetriesExceeded indicates the notification has exceeded maximum retry attempts
	ErrMaxRetriesExceeded = errors.New("max retries exceeded")

	// ErrInvalidAttachment indicates an attachment is invalid or malformed
	ErrInvalidAttachment = errors.New("invalid attachment")

	// ErrProviderNotFound indicates no provider was found for the requested channel
	ErrProviderNotFound = errors.New("provider not found")

	// ErrProviderUnavailable indicates the provider is temporarily unavailable
	ErrProviderUnavailable = errors.New("provider unavailable")

	// ErrRateLimitExceeded indicates rate limit has been exceeded
	ErrRateLimitExceeded = errors.New("rate limit exceeded")

	// ErrCircuitOpen indicates the circuit breaker is open
	ErrCircuitOpen = errors.New("circuit breaker is open")

	// ErrQueueFull indicates the queue is full and cannot accept more notifications
	ErrQueueFull = errors.New("queue is full")

	// ErrDuplicateNotification indicates a duplicate notification (same idempotency key)
	ErrDuplicateNotification = errors.New("duplicate notification")
)

// ValidationError represents a field validation error
type ValidationError struct {
	Field  string // The field that failed validation
	Reason string // Why the validation failed
}

// NewValidationError creates a new validation error
func NewValidationError(field, reason string) *ValidationError {
	return &ValidationError{
		Field:  field,
		Reason: reason,
	}
}

// Error implements the error interface
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed for field '%s': %s", e.Field, e.Reason)
}

// Is implements error equality for errors.Is()
func (e *ValidationError) Is(target error) bool {
	t, ok := target.(*ValidationError)
	if !ok {
		return false
	}
	return e.Field == t.Field
}

// ProviderError represents an error from a provider adapter
type ProviderError struct {
	Provider  string // The provider that failed (e.g., "smtp", "twilio")
	Operation string // The operation that failed (e.g., "send", "validate")
	Cause     error  // The underlying error
}

// NewProviderError creates a new provider error
func NewProviderError(provider, operation string, cause error) *ProviderError {
	return &ProviderError{
		Provider:  provider,
		Operation: operation,
		Cause:     cause,
	}
}

// Error implements the error interface
func (e *ProviderError) Error() string {
	return fmt.Sprintf("provider '%s' failed operation '%s': %v", e.Provider, e.Operation, e.Cause)
}

// Unwrap implements error unwrapping for errors.Is() and errors.As()
func (e *ProviderError) Unwrap() error {
	return e.Cause
}

// RetryableError indicates an error that can be retried
type RetryableError struct {
	Cause      error // The underlying error
	RetryAfter int   // Suggested retry delay in seconds
}

// NewRetryableError creates a new retryable error
func NewRetryableError(cause error, retryAfter int) *RetryableError {
	return &RetryableError{
		Cause:      cause,
		RetryAfter: retryAfter,
	}
}

// Error implements the error interface
func (e *RetryableError) Error() string {
	return fmt.Sprintf("retryable error (retry after %ds): %v", e.RetryAfter, e.Cause)
}

// Unwrap implements error unwrapping for errors.Is() and errors.As()
func (e *RetryableError) Unwrap() error {
	return e.Cause
}

// IsRetryable checks if an error is retryable
func IsRetryable(err error) bool {
	if err == nil {
		return false
	}

	// Check if error is or wraps a RetryableError
	var retryableErr *RetryableError
	return errors.As(err, &retryableErr)
}

// IsPermanent checks if an error is permanent (not retryable)
func IsPermanent(err error) bool {
	if err == nil {
		return false
	}

	// If it's retryable, it's not permanent
	if IsRetryable(err) {
		return false
	}

	// Validation errors are permanent
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		return true
	}

	// Domain errors are permanent
	switch {
	case errors.Is(err, ErrInvalidRecipient),
		errors.Is(err, ErrInvalidPriority),
		errors.Is(err, ErrInvalidStatus),
		errors.Is(err, ErrInvalidChannel),
		errors.Is(err, ErrInvalidTransition),
		errors.Is(err, ErrNotificationExpired),
		errors.Is(err, ErrMaxRetriesExceeded),
		errors.Is(err, ErrInvalidAttachment),
		errors.Is(err, ErrDuplicateNotification):
		return true
	}

	return false
}

// GetRetryAfter extracts the retry delay from a retryable error
func GetRetryAfter(err error) (int, bool) {
	var retryableErr *RetryableError
	if errors.As(err, &retryableErr) {
		return retryableErr.RetryAfter, true
	}
	return 0, false
}
