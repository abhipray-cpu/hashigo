package domain

import (
	"errors"
	"regexp"
	"strings"
)

// PushPlatform represents the push notification platform
type PushPlatform string

const (
	// PushPlatformFCM represents Firebase Cloud Messaging (Android, iOS, Web)
	PushPlatformFCM PushPlatform = "fcm"

	// PushPlatformAPNS represents Apple Push Notification Service (iOS, macOS, watchOS, tvOS)
	PushPlatformAPNS PushPlatform = "apns"

	// PushPlatformUnknown represents an unrecognized platform
	PushPlatformUnknown PushPlatform = "unknown"
)

var (
	// FCM token: 140+ alphanumeric characters with -_ symbols
	// FCM tokens are typically much longer (152+ chars) and contain various characters
	// Example: "dGVzdF90b2tlbl9mb3JfZmNtX3RoYXRfaXNfbG9uZ19lbm91Z2g..."
	fcmTokenRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{140,}$`)

	// APNS token: exactly 64 hexadecimal characters (after cleaning spaces/dashes)
	// Example: "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
	apnsTokenRegex = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
)

// DetectPushPlatform detects the push platform from device token format.
// It analyzes the token structure to determine if it's an FCM or APNS token.
//
// Token Format Rules:
// - APNS: Exactly 64 hexadecimal characters (may contain spaces/dashes which are cleaned)
// - FCM: 140+ alphanumeric characters with underscores and dashes
// - Unknown: Anything that doesn't match the above patterns
//
// Examples:
//
//	DetectPushPlatform("1234567890abcdef...") // 64 hex chars -> PushPlatformAPNS
//	DetectPushPlatform("dGVzdF90b2tlbl9mb...") // 152+ chars -> PushPlatformFCM
//	DetectPushPlatform("invalid") -> PushPlatformUnknown
func DetectPushPlatform(deviceToken string) PushPlatform {
	if deviceToken == "" {
		return PushPlatformUnknown
	}

	// Clean the token by removing spaces and dashes
	// APNS tokens are sometimes formatted with spaces or dashes for readability
	cleaned := strings.ReplaceAll(deviceToken, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")

	// APNS tokens are exactly 64 hexadecimal characters
	// Check this first as it's more specific
	if apnsTokenRegex.MatchString(cleaned) {
		return PushPlatformAPNS
	}

	// FCM tokens are much longer and contain various characters
	// Check against the original token (not cleaned) as FCM uses -_ as valid chars
	if fcmTokenRegex.MatchString(deviceToken) {
		return PushPlatformFCM
	}

	return PushPlatformUnknown
}

// ValidateDeviceToken validates a device token format.
// It checks if the token matches known FCM or APNS token patterns.
//
// Returns an error if:
// - Token is empty
// - Token doesn't match FCM or APNS format
//
// Example:
//
//	err := ValidateDeviceToken("1234567890abcdef...") // 64 hex chars -> nil
//	err := ValidateDeviceToken("invalid") // -> error
func ValidateDeviceToken(deviceToken string) error {
	if deviceToken == "" {
		return errors.New("device token cannot be empty")
	}

	platform := DetectPushPlatform(deviceToken)
	if platform == PushPlatformUnknown {
		return errors.New("invalid device token format: must be valid FCM or APNS token")
	}

	return nil
}

// IsValid checks if the platform is a known/valid push platform.
// Returns true for FCM and APNS, false for Unknown or invalid values.
func (p PushPlatform) IsValid() bool {
	switch p {
	case PushPlatformFCM, PushPlatformAPNS:
		return true
	default:
		return false
	}
}

// String returns the string representation of the platform.
func (p PushPlatform) String() string {
	return string(p)
}
