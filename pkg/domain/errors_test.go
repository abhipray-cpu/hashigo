package domain_test

import (
	"errors"
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestDomainErrors_Unwrap(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantBase error
	}{
		{
			name:     "ErrInvalidRecipient",
			err:      domain.ErrInvalidRecipient,
			wantBase: domain.ErrInvalidRecipient,
		},
		{
			name:     "ErrInvalidPriority",
			err:      domain.ErrInvalidPriority,
			wantBase: domain.ErrInvalidPriority,
		},
		{
			name:     "ErrInvalidStatus",
			err:      domain.ErrInvalidStatus,
			wantBase: domain.ErrInvalidStatus,
		},
		{
			name:     "ErrInvalidChannel",
			err:      domain.ErrInvalidChannel,
			wantBase: domain.ErrInvalidChannel,
		},
		{
			name:     "ErrInvalidTransition",
			err:      domain.ErrInvalidTransition,
			wantBase: domain.ErrInvalidTransition,
		},
		{
			name:     "ErrNotificationExpired",
			err:      domain.ErrNotificationExpired,
			wantBase: domain.ErrNotificationExpired,
		},
		{
			name:     "ErrMaxRetriesExceeded",
			err:      domain.ErrMaxRetriesExceeded,
			wantBase: domain.ErrMaxRetriesExceeded,
		},
		{
			name:     "ErrInvalidAttachment",
			err:      domain.ErrInvalidAttachment,
			wantBase: domain.ErrInvalidAttachment,
		},
		{
			name:     "ErrProviderNotFound",
			err:      domain.ErrProviderNotFound,
			wantBase: domain.ErrProviderNotFound,
		},
		{
			name:     "ErrProviderUnavailable",
			err:      domain.ErrProviderUnavailable,
			wantBase: domain.ErrProviderUnavailable,
		},
		{
			name:     "ErrRateLimitExceeded",
			err:      domain.ErrRateLimitExceeded,
			wantBase: domain.ErrRateLimitExceeded,
		},
		{
			name:     "ErrCircuitOpen",
			err:      domain.ErrCircuitOpen,
			wantBase: domain.ErrCircuitOpen,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !errors.Is(tt.err, tt.wantBase) {
				t.Errorf("errors.Is() failed for %v", tt.name)
			}
		})
	}
}

func TestDomainErrors_Messages(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		wantMsg string
	}{
		{
			name:    "ErrInvalidRecipient message",
			err:     domain.ErrInvalidRecipient,
			wantMsg: "invalid recipient",
		},
		{
			name:    "ErrInvalidPriority message",
			err:     domain.ErrInvalidPriority,
			wantMsg: "invalid priority",
		},
		{
			name:    "ErrInvalidStatus message",
			err:     domain.ErrInvalidStatus,
			wantMsg: "invalid status",
		},
		{
			name:    "ErrInvalidChannel message",
			err:     domain.ErrInvalidChannel,
			wantMsg: "invalid channel",
		},
		{
			name:    "ErrInvalidTransition message",
			err:     domain.ErrInvalidTransition,
			wantMsg: "invalid status transition",
		},
		{
			name:    "ErrNotificationExpired message",
			err:     domain.ErrNotificationExpired,
			wantMsg: "notification has expired",
		},
		{
			name:    "ErrMaxRetriesExceeded message",
			err:     domain.ErrMaxRetriesExceeded,
			wantMsg: "max retries exceeded",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.wantMsg {
				t.Errorf("Error message = %v, want %v", tt.err.Error(), tt.wantMsg)
			}
		})
	}
}

func TestValidationError(t *testing.T) {
	tests := []struct {
		name      string
		field     string
		reason    string
		wantMsg   string
		wantField string
	}{
		{
			name:      "Email validation error",
			field:     "email",
			reason:    "invalid format",
			wantMsg:   "validation failed for field 'email': invalid format",
			wantField: "email",
		},
		{
			name:      "Phone validation error",
			field:     "phone",
			reason:    "must be E.164 format",
			wantMsg:   "validation failed for field 'phone': must be E.164 format",
			wantField: "phone",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := domain.NewValidationError(tt.field, tt.reason)

			if err.Error() != tt.wantMsg {
				t.Errorf("ValidationError.Error() = %v, want %v", err.Error(), tt.wantMsg)
			}

			if err.Field != tt.wantField {
				t.Errorf("ValidationError.Field = %v, want %v", err.Field, tt.wantField)
			}
		})
	}
}

func TestValidationError_Is(t *testing.T) {
	err1 := domain.NewValidationError("email", "invalid")
	err2 := domain.NewValidationError("email", "invalid")
	err3 := domain.NewValidationError("phone", "invalid")

	if !errors.Is(err1, err2) {
		t.Error("errors.Is() should return true for same field validation errors")
	}

	if errors.Is(err1, err3) {
		t.Error("errors.Is() should return false for different field validation errors")
	}
}

func TestProviderError(t *testing.T) {
	tests := []struct {
		name         string
		provider     string
		operation    string
		cause        error
		wantMsg      string
		wantProvider string
	}{
		{
			name:         "SMTP send error",
			provider:     "smtp",
			operation:    "send",
			cause:        errors.New("connection timeout"),
			wantMsg:      "provider 'smtp' failed operation 'send': connection timeout",
			wantProvider: "smtp",
		},
		{
			name:         "Twilio API error",
			provider:     "twilio",
			operation:    "send_sms",
			cause:        errors.New("invalid phone number"),
			wantMsg:      "provider 'twilio' failed operation 'send_sms': invalid phone number",
			wantProvider: "twilio",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := domain.NewProviderError(tt.provider, tt.operation, tt.cause)

			if err.Error() != tt.wantMsg {
				t.Errorf("ProviderError.Error() = %v, want %v", err.Error(), tt.wantMsg)
			}

			if err.Provider != tt.wantProvider {
				t.Errorf("ProviderError.Provider = %v, want %v", err.Provider, tt.wantProvider)
			}

			if !errors.Is(err, tt.cause) {
				t.Error("ProviderError should wrap the cause error")
			}
		})
	}
}

func TestProviderError_Unwrap(t *testing.T) {
	cause := errors.New("underlying error")
	err := domain.NewProviderError("smtp", "send", cause)

	unwrapped := errors.Unwrap(err)
	if unwrapped != cause {
		t.Errorf("Unwrap() = %v, want %v", unwrapped, cause)
	}
}

func TestRetryableError(t *testing.T) {
	tests := []struct {
		name       string
		cause      error
		retryAfter int
		wantMsg    string
	}{
		{
			name:       "Temporary network error",
			cause:      errors.New("connection refused"),
			retryAfter: 5,
			wantMsg:    "retryable error (retry after 5s): connection refused",
		},
		{
			name:       "Rate limit error",
			cause:      errors.New("rate limit exceeded"),
			retryAfter: 60,
			wantMsg:    "retryable error (retry after 60s): rate limit exceeded",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := domain.NewRetryableError(tt.cause, tt.retryAfter)

			if err.Error() != tt.wantMsg {
				t.Errorf("RetryableError.Error() = %v, want %v", err.Error(), tt.wantMsg)
			}

			if err.RetryAfter != tt.retryAfter {
				t.Errorf("RetryableError.RetryAfter = %v, want %v", err.RetryAfter, tt.retryAfter)
			}

			if !errors.Is(err, tt.cause) {
				t.Error("RetryableError should wrap the cause error")
			}
		})
	}
}

func TestRetryableError_Unwrap(t *testing.T) {
	cause := errors.New("underlying error")
	err := domain.NewRetryableError(cause, 10)

	unwrapped := errors.Unwrap(err)
	if unwrapped != cause {
		t.Errorf("Unwrap() = %v, want %v", unwrapped, cause)
	}
}

func TestIsRetryable(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "RetryableError is retryable",
			err:  domain.NewRetryableError(errors.New("temp error"), 5),
			want: true,
		},
		{
			name: "Regular error is not retryable",
			err:  errors.New("permanent error"),
			want: false,
		},
		{
			name: "Domain error is not retryable",
			err:  domain.ErrInvalidRecipient,
			want: false,
		},
		{
			name: "Wrapped retryable error is retryable",
			err:  domain.NewProviderError("smtp", "send", domain.NewRetryableError(errors.New("temp"), 5)),
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := domain.IsRetryable(tt.err); got != tt.want {
				t.Errorf("IsRetryable() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsPermanent(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "Validation error is permanent",
			err:  domain.NewValidationError("email", "invalid"),
			want: true,
		},
		{
			name: "ErrInvalidRecipient is permanent",
			err:  domain.ErrInvalidRecipient,
			want: true,
		},
		{
			name: "ErrNotificationExpired is permanent",
			err:  domain.ErrNotificationExpired,
			want: true,
		},
		{
			name: "RetryableError is not permanent",
			err:  domain.NewRetryableError(errors.New("temp"), 5),
			want: false,
		},
		{
			name: "Provider error with retryable cause is not permanent",
			err:  domain.NewProviderError("smtp", "send", domain.NewRetryableError(errors.New("temp"), 5)),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := domain.IsPermanent(tt.err); got != tt.want {
				t.Errorf("IsPermanent() = %v, want %v", got, tt.want)
			}
		})
	}
}
