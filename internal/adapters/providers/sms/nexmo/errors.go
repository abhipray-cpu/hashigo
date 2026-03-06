package nexmo

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidPhoneNumber = errors.New("nexmo: invalid phone number format")
	ErrEmptyBody          = errors.New("nexmo: message body is required")
	ErrInvalidRecipient   = errors.New("nexmo: recipient phone number is required")
	ErrNoSender           = errors.New("nexmo: no sender configured (from_name required)")
	ErrRateLimitExceeded  = errors.New("nexmo: rate limit exceeded")
	ErrContextCanceled    = errors.New("nexmo: context canceled")
	ErrMessageFailed      = errors.New("nexmo: message failed to send")
)

// WrapError wraps a Nexmo API error with additional context.
func WrapError(err error, context string) error {
	if err == nil {
		return nil
	}
	if nexmoErr, ok := err.(*ErrorResponse); ok {
		return fmt.Errorf("%s: nexmo error %s: %s", context, nexmoErr.Status, nexmoErr.ErrorText)
	}
	return fmt.Errorf("%s: %w", context, err)
}
