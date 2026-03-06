// internal/adapters/providers/push_message/fcm/errors.go
package fcm

import (
	"fmt"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// FCM error codes
const (
	ErrorCodeInvalidRegistration       = "InvalidRegistration"
	ErrorCodeNotRegistered             = "NotRegistered"
	ErrorCodeInvalidPackageName        = "InvalidPackageName"
	ErrorCodeMismatchSenderID          = "MismatchSenderId"
	ErrorCodeMessageTooBig             = "MessageTooBig"
	ErrorCodeInvalidDataKey            = "InvalidDataKey"
	ErrorCodeInvalidTTL                = "InvalidTtl"
	ErrorCodeUnavailable               = "Unavailable"
	ErrorCodeInternalServerError       = "InternalServerError"
	ErrorCodeDeviceMessageRateExceeded = "DeviceMessageRateExceeded"
	ErrorCodeTopicsMessageRateExceeded = "TopicsMessageRateExceeded"
	ErrorCodeInvalidParameters         = "InvalidParameters"
)

// FCMError represents an FCM-specific error.
type FCMError struct {
	Code       string
	Message    string
	StatusCode int
	Retryable  bool
}

// Error implements the error interface.
func (e *FCMError) Error() string {
	return fmt.Sprintf("FCM error [%s]: %s (status: %d)", e.Code, e.Message, e.StatusCode)
}

// IsRetryable returns true if the error is retryable.
func (e *FCMError) IsRetryable() bool {
	return e.Retryable
}

// ParseFCMError parses an FCM error response.
func ParseFCMError(errorCode string, statusCode int) error {
	switch errorCode {
	case ErrorCodeInvalidRegistration, ErrorCodeNotRegistered:
		return &FCMError{
			Code:       errorCode,
			Message:    "Invalid or unregistered device token",
			StatusCode: statusCode,
			Retryable:  false,
		}
	case ErrorCodeInvalidPackageName, ErrorCodeMismatchSenderID:
		return &FCMError{
			Code:       errorCode,
			Message:    "Invalid package name or sender ID mismatch",
			StatusCode: statusCode,
			Retryable:  false,
		}
	case ErrorCodeMessageTooBig:
		return &FCMError{
			Code:       errorCode,
			Message:    "Message payload too large",
			StatusCode: statusCode,
			Retryable:  false,
		}
	case ErrorCodeInvalidDataKey, ErrorCodeInvalidTTL, ErrorCodeInvalidParameters:
		return &FCMError{
			Code:       errorCode,
			Message:    "Invalid message parameters",
			StatusCode: statusCode,
			Retryable:  false,
		}
	case ErrorCodeUnavailable, ErrorCodeInternalServerError:
		return domain.NewRetryableError(fmt.Errorf("FCM service unavailable: %s", errorCode), 60)
	case ErrorCodeDeviceMessageRateExceeded, ErrorCodeTopicsMessageRateExceeded:
		return domain.NewRetryableError(fmt.Errorf("FCM rate limit exceeded: %s", errorCode), 120)
	default:
		return &FCMError{
			Code:       errorCode,
			Message:    "Unknown FCM error",
			StatusCode: statusCode,
			Retryable:  false,
		}
	}
}
