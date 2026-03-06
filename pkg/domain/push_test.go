package domain

import (
	"strings"
	"testing"
)

func TestDetectPushPlatform(t *testing.T) {
	tests := []struct {
		name  string
		token string
		want  PushPlatform
	}{
		// FCM token tests
		{
			name:  "valid_fcm_token_152_chars",
			token: "dGVzdF90b2tlbl9mb3JfZmNtX3RoYXRfaXNfbG9uZ19lbm91Z2hfYW5kX2NvbnRhaW5zX3ZhcmlvdXNfY2hhcmFjdGVyc19saWtlX3VuZGVyc2NvcmVzX2FuZF9kYXNoZXNfdG9fYmVfY29uc2lkZXJlZF92YWxpZF9mY21fdG9rZW4",
			want:  PushPlatformFCM,
		},
		{
			name:  "valid_fcm_token_minimum_140_chars",
			token: strings.Repeat("a", 140),
			want:  PushPlatformFCM,
		},
		{
			name:  "valid_fcm_token_with_underscores",
			token: strings.Repeat("a_", 70), // 140 chars
			want:  PushPlatformFCM,
		},
		{
			name:  "valid_fcm_token_with_dashes",
			token: strings.Repeat("a-", 70), // 140 chars
			want:  PushPlatformFCM,
		},
		{
			name:  "valid_fcm_token_mixed_case",
			token: strings.Repeat("Aa", 70), // 140 chars
			want:  PushPlatformFCM,
		},
		{
			name:  "valid_fcm_token_with_numbers",
			token: strings.Repeat("a1", 70), // 140 chars
			want:  PushPlatformFCM,
		},

		// APNS token tests
		{
			name:  "valid_apns_token_64_hex",
			token: "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			want:  PushPlatformAPNS,
		},
		{
			name:  "valid_apns_token_uppercase",
			token: "1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF",
			want:  PushPlatformAPNS,
		},
		{
			name:  "valid_apns_token_mixed_case",
			token: "1234567890AbCdEf1234567890aBcDeF1234567890AbCdEf1234567890aBcDeF",
			want:  PushPlatformAPNS,
		},
		{
			name:  "valid_apns_token_with_spaces",
			token: "1234567890abcdef 1234567890abcdef 1234567890abcdef 1234567890abcdef",
			want:  PushPlatformAPNS,
		},
		{
			name:  "valid_apns_token_with_dashes",
			token: "1234567890abcdef-1234567890abcdef-1234567890abcdef-1234567890abcdef",
			want:  PushPlatformAPNS,
		},
		{
			name:  "valid_apns_token_with_mixed_separators",
			token: "1234567890-abcdef 1234567890-abcdef 1234567890-abcdef 1234567890abcdef",
			want:  PushPlatformAPNS,
		},
		{
			name:  "valid_apns_token_all_zeros",
			token: "0000000000000000000000000000000000000000000000000000000000000000",
			want:  PushPlatformAPNS,
		},
		{
			name:  "valid_apns_token_all_fs",
			token: "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff",
			want:  PushPlatformAPNS,
		},

		// Invalid/Unknown token tests
		{
			name:  "empty_token",
			token: "",
			want:  PushPlatformUnknown,
		},
		{
			name:  "too_short_token",
			token: "short",
			want:  PushPlatformUnknown,
		},
		{
			name:  "fcm_token_too_short_139_chars",
			token: strings.Repeat("a", 139),
			want:  PushPlatformUnknown,
		},
		{
			name:  "apns_token_too_short_63_chars",
			token: "123456789012345678901234567890123456789012345678901234567890123",
			want:  PushPlatformUnknown,
		},
		{
			name:  "apns_token_too_long_65_chars",
			token: "12345678901234567890123456789012345678901234567890123456789012345",
			want:  PushPlatformUnknown,
		},
		{
			name:  "apns_token_with_invalid_char_g",
			token: "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdeg",
			want:  PushPlatformUnknown,
		},
		{
			name:  "fcm_token_with_special_chars",
			token: strings.Repeat("a@", 70), // Contains @ which is invalid
			want:  PushPlatformUnknown,
		},
		{
			name:  "random_string",
			token: "this_is_not_a_valid_token",
			want:  PushPlatformUnknown,
		},
		{
			name:  "whitespace_only",
			token: "   ",
			want:  PushPlatformUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DetectPushPlatform(tt.token)
			if got != tt.want {
				t.Errorf("DetectPushPlatform(%q) = %v, want %v", tt.token, got, tt.want)
			}
		})
	}
}

func TestValidateDeviceToken(t *testing.T) {
	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		// Valid tokens
		{
			name:    "valid_fcm_token",
			token:   "dGVzdF90b2tlbl9mb3JfZmNtX3RoYXRfaXNfbG9uZ19lbm91Z2hfYW5kX2NvbnRhaW5zX3ZhcmlvdXNfY2hhcmFjdGVyc19saWtlX3VuZGVyc2NvcmVzX2FuZF9kYXNoZXNfdG9fYmVfY29uc2lkZXJlZF92YWxpZF9mY21fdG9rZW4",
			wantErr: false,
		},
		{
			name:    "valid_apns_token",
			token:   "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			wantErr: false,
		},
		{
			name:    "valid_apns_token_with_spaces",
			token:   "1234567890abcdef 1234567890abcdef 1234567890abcdef 1234567890abcdef",
			wantErr: false,
		},
		{
			name:    "valid_fcm_token_minimum_length",
			token:   strings.Repeat("a", 140),
			wantErr: false,
		},

		// Invalid tokens
		{
			name:    "empty_token",
			token:   "",
			wantErr: true,
		},
		{
			name:    "invalid_token_too_short",
			token:   "invalid",
			wantErr: true,
		},
		{
			name:    "invalid_token_special_chars",
			token:   "invalid@token!with#special$chars",
			wantErr: true,
		},
		{
			name:    "fcm_token_too_short",
			token:   strings.Repeat("a", 139),
			wantErr: true,
		},
		{
			name:    "apns_token_invalid_length",
			token:   strings.Repeat("a", 65),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateDeviceToken(tt.token)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateDeviceToken(%q) error = %v, wantErr %v", tt.token, err, tt.wantErr)
			}
		})
	}
}

func TestPushPlatform_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		platform PushPlatform
		want     bool
	}{
		{
			name:     "fcm_platform_valid",
			platform: PushPlatformFCM,
			want:     true,
		},
		{
			name:     "apns_platform_valid",
			platform: PushPlatformAPNS,
			want:     true,
		},
		{
			name:     "unknown_platform_invalid",
			platform: PushPlatformUnknown,
			want:     false,
		},
		{
			name:     "empty_platform_invalid",
			platform: PushPlatform(""),
			want:     false,
		},
		{
			name:     "custom_platform_invalid",
			platform: PushPlatform("custom"),
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.platform.IsValid()
			if got != tt.want {
				t.Errorf("PushPlatform.IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPushPlatform_String(t *testing.T) {
	tests := []struct {
		name     string
		platform PushPlatform
		want     string
	}{
		{
			name:     "fcm_platform",
			platform: PushPlatformFCM,
			want:     "fcm",
		},
		{
			name:     "apns_platform",
			platform: PushPlatformAPNS,
			want:     "apns",
		},
		{
			name:     "unknown_platform",
			platform: PushPlatformUnknown,
			want:     "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.platform.String()
			if got != tt.want {
				t.Errorf("PushPlatform.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Benchmark tests
func BenchmarkDetectPushPlatform_FCM(b *testing.B) {
	token := strings.Repeat("a", 152)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		DetectPushPlatform(token)
	}
}

func BenchmarkDetectPushPlatform_APNS(b *testing.B) {
	token := "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		DetectPushPlatform(token)
	}
}

func BenchmarkValidateDeviceToken(b *testing.B) {
	token := "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateDeviceToken(token)
	}
}
