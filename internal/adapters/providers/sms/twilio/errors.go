package twilio

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidPhoneNumber indicates an invalid phone number format
	ErrInvalidPhoneNumber = errors.New("twilio: invalid phone number format")

	// ErrEmptyBody indicates an empty message body
	ErrEmptyBody = errors.New("twilio: message body is required")

	// ErrInvalidRecipient indicates the recipient is not valid for SMS
	ErrInvalidRecipient = errors.New("twilio: recipient phone number is required")

	// ErrNoSender indicates no sender was configured
	ErrNoSender = errors.New("twilio: no sender configured (from_number or messaging_service_sid required)")

	// ErrRateLimitExceeded indicates rate limit was exceeded
	ErrRateLimitExceeded = errors.New("twilio: rate limit exceeded")

	// ErrContextCanceled indicates the context was canceled
	ErrContextCanceled = errors.New("twilio: context canceled")
)

// WrapError wraps a Twilio API error with additional context.
func WrapError(err error, context string) error {
	if err == nil {
		return nil
	}

	if twilioErr, ok := err.(*ErrorResponse); ok {
		return fmt.Errorf("%s: twilio error %d: %s", context, twilioErr.Code, twilioErr.Message)
	}

	return fmt.Errorf("%s: %w", context, err)
}
