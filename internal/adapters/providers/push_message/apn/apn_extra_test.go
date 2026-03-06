package apn

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validTokenConfig() *Config {
	return &Config{
		AuthType:   AuthTypeToken,
		KeyID:      "KEYID12345",
		TeamID:     "TEAMID1234",
		KeyData:    []byte("fake-key"),
		BundleID:   "com.test.app",
		Endpoint:   ProductionEndpoint,
		Timeout:    10 * time.Second,
		MaxRetries: 1,
	}
}

func TestProvider_GetStats(t *testing.T) {
	iface, err := NewProvider(validTokenConfig())
	require.NoError(t, err)
	p := iface.(*Provider)

	stats := p.GetStats()
	assert.NotNil(t, stats)
	assert.Contains(t, stats, "send_count")
	assert.Contains(t, stats, "error_count")
}

func TestProvider_Close(t *testing.T) {
	iface, err := NewProvider(validTokenConfig())
	require.NoError(t, err)
	p := iface.(*Provider)

	err = p.Close(context.Background())
	assert.NoError(t, err)
}

func TestAPNSError_Error(t *testing.T) {
	e := &APNSError{StatusCode: 400, Reason: ReasonBadDeviceToken}
	s := e.Error()
	assert.Contains(t, s, "400")
	assert.Contains(t, s, ReasonBadDeviceToken)
}

func TestIsDeviceTokenInvalid_True(t *testing.T) {
	cases := []error{
		&APNSError{StatusCode: StatusDeviceTokenInactive, Reason: ""},
		&APNSError{StatusCode: 400, Reason: ReasonBadDeviceToken},
		&APNSError{StatusCode: 410, Reason: ReasonUnregistered},
	}
	for _, err := range cases {
		assert.True(t, IsDeviceTokenInvalid(err), "expected true for %v", err)
	}
}

func TestIsDeviceTokenInvalid_False(t *testing.T) {
	assert.False(t, IsDeviceTokenInvalid(&APNSError{StatusCode: 500, Reason: ReasonInternalServerError}))
	assert.False(t, IsDeviceTokenInvalid(nil))
}

func TestConfig_LoadCertificate_WrongAuthType(t *testing.T) {
	c := validTokenConfig()
	_, err := c.LoadCertificate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not using certificate authentication")
}

func TestConfig_LoadCertificate_CertAuthType(t *testing.T) {
	c := &Config{
		AuthType:            AuthTypeCertificate,
		CertificateData:     []byte("not-a-real-p12"),
		CertificatePassword: "",
		BundleID:            "com.test.app",
		Endpoint:            ProductionEndpoint,
		Timeout:             10 * time.Second,
	}
	// Should error (not implemented) but not panic.
	_, err := c.LoadCertificate()
	assert.Error(t, err)
}
