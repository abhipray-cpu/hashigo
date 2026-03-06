package plivo

import "errors"

var (
	// ErrInvalidRecipient is returned when the recipient is invalid.
	ErrInvalidRecipient = errors.New("plivo: invalid recipient")

	// ErrInvalidPhoneNumber is returned when the phone number is invalid.
	ErrInvalidPhoneNumber = errors.New("plivo: invalid phone number format")

	// ErrEmptyBody is returned when the message body is empty.
	ErrEmptyBody = errors.New("plivo: message body is empty")

	// ErrContextCanceled is returned when the context is canceled.
	ErrContextCanceled = errors.New("plivo: context canceled")
)

// WrapError wraps an error with additional context.
func WrapError(err error, msg string) error {
	if err == nil {
		return nil
	}
	return errors.New(msg + ": " + err.Error())
}
