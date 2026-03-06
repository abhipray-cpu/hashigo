package websocket

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestConfig_Validate_Valid(t *testing.T) {
	config := DefaultConfig()

	err := config.Validate()
	assert.NoError(t, err)
}

func TestConfig_Validate_InvalidReadBufferSize(t *testing.T) {
	config := DefaultConfig()
	config.ReadBufferSize = 0

	err := config.Validate()
	assert.Error(t, err)
	assert.Equal(t, "read buffer size must be positive", err.Error())
}

func TestConfig_Validate_InvalidWriteBufferSize(t *testing.T) {
	config := DefaultConfig()
	config.WriteBufferSize = -1

	err := config.Validate()
	assert.Error(t, err)
	assert.Equal(t, "write buffer size must be positive", err.Error())
}

func TestConfig_Validate_InvalidMaxConnections(t *testing.T) {
	config := DefaultConfig()
	config.MaxConnections = 0

	err := config.Validate()
	assert.Error(t, err)
	assert.Equal(t, "max connections must be positive", err.Error())
}

func TestConfig_Validate_InvalidWriteTimeout(t *testing.T) {
	config := DefaultConfig()
	config.WriteTimeout = 0

	err := config.Validate()
	assert.Error(t, err)
	assert.Equal(t, "write timeout must be positive", err.Error())
}

func TestConfig_Validate_InvalidReadTimeout(t *testing.T) {
	config := DefaultConfig()
	config.ReadTimeout = 0

	err := config.Validate()
	assert.Error(t, err)
	assert.Equal(t, "read timeout must be positive", err.Error())
}

func TestConfig_Validate_InvalidIdleTimeout(t *testing.T) {
	config := DefaultConfig()
	config.IdleTimeout = -1 * time.Second

	err := config.Validate()
	assert.Error(t, err)
	assert.Equal(t, "idle timeout must be positive", err.Error())
}

func TestConfig_Validate_InvalidPingInterval(t *testing.T) {
	config := DefaultConfig()
	config.PingInterval = 0

	err := config.Validate()
	assert.Error(t, err)
	assert.Equal(t, "ping interval must be positive", err.Error())
}

func TestConfig_Validate_InvalidMaxMessageSize(t *testing.T) {
	config := DefaultConfig()
	config.MaxMessageSize = 0

	err := config.Validate()
	assert.Error(t, err)
	assert.Equal(t, "max message size must be positive", err.Error())
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	assert.Equal(t, 1024, config.ReadBufferSize)
	assert.Equal(t, 1024, config.WriteBufferSize)
	assert.Equal(t, 10000, config.MaxConnections)
	assert.Equal(t, 10*time.Second, config.WriteTimeout)
	assert.Equal(t, 60*time.Second, config.ReadTimeout)
	assert.Equal(t, 5*time.Minute, config.IdleTimeout)
	assert.Equal(t, 30*time.Second, config.PingInterval)
	assert.Equal(t, int64(1024*1024), config.MaxMessageSize)
}
