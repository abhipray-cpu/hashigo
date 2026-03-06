package ably

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_Validate_Valid(t *testing.T) {
	config := &Config{
		APIKey:      "test-key:test-secret",
		Environment: "production",
		Secure:      true,
		Timeout:     10 * time.Second,
		MaxRetries:  3,
		RetryDelay:  1 * time.Second,
	}

	err := config.Validate()
	assert.NoError(t, err)
}

func TestConfig_Validate_MissingAPIKey(t *testing.T) {
	config := &Config{
		Environment: "production",
		Timeout:     10 * time.Second,
	}

	err := config.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "API key")
}

func TestConfig_Validate_InvalidTimeout(t *testing.T) {
	config := &Config{
		APIKey:  "test-key:test-secret",
		Timeout: 0,
	}

	err := config.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "timeout")
}

func TestConfig_Validate_NegativeTimeout(t *testing.T) {
	config := &Config{
		APIKey:  "test-key:test-secret",
		Timeout: -1 * time.Second,
	}

	err := config.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "timeout")
}

func TestConfig_Validate_NegativeMaxRetries(t *testing.T) {
	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    10 * time.Second,
		MaxRetries: -1,
	}

	err := config.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "max retries")
}

func TestConfig_Validate_NegativeRetryDelay(t *testing.T) {
	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: -1 * time.Second,
	}

	err := config.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "retry delay")
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig("test-key:test-secret")

	require.NotNil(t, config)
	assert.Equal(t, "test-key:test-secret", config.APIKey)
	assert.Equal(t, "production", config.Environment)
	assert.True(t, config.Secure)
	assert.Equal(t, 10*time.Second, config.Timeout)
	assert.Equal(t, 3, config.MaxRetries)
	assert.Equal(t, 1*time.Second, config.RetryDelay)
	assert.Equal(t, "", config.ClientID)
}

func TestConfig_Validate_ZeroMaxRetries(t *testing.T) {
	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    10 * time.Second,
		MaxRetries: 0,
		RetryDelay: 1 * time.Second,
	}

	err := config.Validate()
	assert.NoError(t, err)
}

func TestConfig_Validate_ZeroRetryDelay(t *testing.T) {
	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 0,
	}

	err := config.Validate()
	assert.NoError(t, err)
}

func TestConfig_Validate_WithClientID(t *testing.T) {
	config := &Config{
		APIKey:     "test-key:test-secret",
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
		ClientID:   "client123",
	}

	err := config.Validate()
	assert.NoError(t, err)
}
