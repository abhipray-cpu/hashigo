package apn

import (
	"fmt"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// APNS status codes
const (
	StatusSuccess             = 200
	StatusBadRequest          = 400
	StatusInvalidAuthToken    = 403
	StatusBadMethod           = 405
	StatusDeviceTokenInactive = 410
	StatusPayloadTooLarge     = 413
	StatusTooManyRequests     = 429
	StatusInternalServerError = 500
	StatusServiceUnavailable  = 503
	StatusShutdown            = 504
)

// APNS reason codes
const (
	ReasonBadCollapseID               = "BadCollapseId"
	ReasonBadDeviceToken              = "BadDeviceToken"
	ReasonBadExpirationDate           = "BadExpirationDate"
	ReasonBadMessageID                = "BadMessageId"
	ReasonBadPriority                 = "BadPriority"
	ReasonBadTopic                    = "BadTopic"
	ReasonDeviceTokenNotForTopic      = "DeviceTokenNotForTopic"
	ReasonDuplicateHeaders            = "DuplicateHeaders"
	ReasonIdleTimeout                 = "IdleTimeout"
	ReasonInvalidPushType             = "InvalidPushType"
	ReasonMissingDeviceToken          = "MissingDeviceToken"
	ReasonMissingTopic                = "MissingTopic"
	ReasonPayloadEmpty                = "PayloadEmpty"
	ReasonTopicDisallowed             = "TopicDisallowed"
	ReasonBadCertificate              = "BadCertificate"
	ReasonBadCertificateEnvironment   = "BadCertificateEnvironment"
	ReasonExpiredProviderToken        = "ExpiredProviderToken"
	ReasonForbidden                   = "Forbidden"
	ReasonInvalidProviderToken        = "InvalidProviderToken"
	ReasonMissingProviderToken        = "MissingProviderToken"
	ReasonBadPath                     = "BadPath"
	ReasonMethodNotAllowed            = "MethodNotAllowed"
	ReasonUnregistered                = "Unregistered"
	ReasonPayloadTooLarge             = "PayloadTooLarge"
	ReasonTooManyProviderTokenUpdates = "TooManyProviderTokenUpdates"
	ReasonTooManyRequests             = "TooManyRequests"
	ReasonInternalServerError         = "InternalServerError"
	ReasonServiceUnavailable          = "ServiceUnavailable"
	ReasonShutdown                    = "Shutdown"
)

// APNS Error represents an APNS-specific error
type APNSError struct {
	StatusCode int
	Reason     string
	Timestamp  int64
	Retryable  bool
}

// Error implements the error interface
func (e *APNSError) Error() string {
	return fmt.Sprintf("APNS error (status=%d): %s", e.StatusCode, e.Reason)
}

// ParseAPNSError parses an APNS error response
func ParseAPNSError(statusCode int, reason string, timestamp int64) error {
	apnsErr := &APNSError{
		StatusCode: statusCode,
		Reason:     reason,
		Timestamp:  timestamp,
		Retryable:  false,
	}

	// Determine if error is retryable based on status code and reason
	switch statusCode {
	case StatusTooManyRequests:
		apnsErr.Retryable = true
		return domain.NewRetryableError(apnsErr, 60) // Retry after 60 seconds
	case StatusInternalServerError, StatusServiceUnavailable, StatusShutdown:
		apnsErr.Retryable = true
		return domain.NewRetryableError(apnsErr, 30) // Retry after 30 seconds
	}

	// Check reason-based retryable errors
	switch reason {
	case ReasonIdleTimeout:
		apnsErr.Retryable = true
		return domain.NewRetryableError(apnsErr, 0) // Retry immediately
	}

	// Non-retryable errors
	return apnsErr
}

// IsDeviceTokenInvalid checks if the error indicates an invalid device token
func IsDeviceTokenInvalid(err error) bool {
	if apnsErr, ok := err.(*APNSError); ok {
		return apnsErr.StatusCode == StatusDeviceTokenInactive ||
			apnsErr.Reason == ReasonBadDeviceToken ||
			apnsErr.Reason == ReasonUnregistered
	}
	return false
}
