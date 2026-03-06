package pusher

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_Validate_Valid(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Secure:     true,
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
	}

	err := config.Validate()
	assert.NoError(t, err)
}

func TestConfig_Validate_MissingAppID(t *testing.T) {
	config := &Config{
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
	}

	err := config.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "app ID")
}

func TestConfig_Validate_MissingKey(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Secret:     "test-secret",
		Cluster:    "us2",
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
	}

	err := config.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "key")
}

func TestConfig_Validate_MissingSecret(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Cluster:    "us2",
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
	}

	err := config.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "secret")
}

func TestConfig_Validate_MissingCluster(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
	}

	err := config.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cluster")
}

func TestConfig_Validate_InvalidTimeout(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Timeout:    0,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
	}

	err := config.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "timeout")
}

func TestConfig_Validate_NegativeMaxRetries(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Timeout:    10 * time.Second,
		MaxRetries: -1,
		RetryDelay: 1 * time.Second,
	}

	err := config.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "max retries")
}

func TestConfig_Validate_NegativeRetryDelay(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: -1 * time.Second,
	}

	err := config.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "retry delay")
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	require.NotNil(t, config)
	assert.True(t, config.Secure)
	assert.Equal(t, 10*time.Second, config.Timeout)
	assert.Equal(t, 3, config.MaxRetries)
	assert.Equal(t, 1*time.Second, config.RetryDelay)
}

func TestConfig_Validate_ZeroMaxRetries(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Timeout:    10 * time.Second,
		MaxRetries: 0,
		RetryDelay: 1 * time.Second,
	}

	err := config.Validate()
	assert.NoError(t, err)
}

func TestConfig_Validate_ZeroRetryDelay(t *testing.T) {
	config := &Config{
		AppID:      "123456",
		Key:        "test-key",
		Secret:     "test-secret",
		Cluster:    "us2",
		Timeout:    10 * time.Second,
		MaxRetries: 3,
		RetryDelay: 0,
	}

	err := config.Validate()
	assert.NoError(t, err)
}
