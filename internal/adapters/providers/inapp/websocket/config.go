package websocket

import (
	"errors"
	"time"
)

// Config holds the configuration for the WebSocket provider.
type Config struct {
	// ReadBufferSize is the I/O buffer size for reading from WebSocket connections (in bytes)
	ReadBufferSize int

	// WriteBufferSize is the I/O buffer size for writing to WebSocket connections (in bytes)
	WriteBufferSize int

	// MaxConnections is the maximum number of concurrent WebSocket connections
	MaxConnections int

	// WriteTimeout is the maximum duration for writing a message to a WebSocket connection
	WriteTimeout time.Duration

	// ReadTimeout is the maximum duration for reading a message from a WebSocket connection
	ReadTimeout time.Duration

	// IdleTimeout is the maximum duration a connection can remain idle before being closed
	IdleTimeout time.Duration

	// PingInterval is the interval between sending ping messages to keep connections alive
	PingInterval time.Duration

	// MaxMessageSize is the maximum size of a message (in bytes)
	MaxMessageSize int64
}

// Validate validates the configuration.
func (c *Config) Validate() error {
	if c.ReadBufferSize <= 0 {
		return errors.New("read buffer size must be positive")
	}

	if c.WriteBufferSize <= 0 {
		return errors.New("write buffer size must be positive")
	}

	if c.MaxConnections <= 0 {
		return errors.New("max connections must be positive")
	}

	if c.WriteTimeout <= 0 {
		return errors.New("write timeout must be positive")
	}

	if c.ReadTimeout <= 0 {
		return errors.New("read timeout must be positive")
	}

	if c.IdleTimeout <= 0 {
		return errors.New("idle timeout must be positive")
	}

	if c.PingInterval <= 0 {
		return errors.New("ping interval must be positive")
	}

	if c.MaxMessageSize <= 0 {
		return errors.New("max message size must be positive")
	}

	return nil
}

// DefaultConfig returns a default configuration for the WebSocket provider.
func DefaultConfig() *Config {
	return &Config{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		MaxConnections:  10000,
		WriteTimeout:    10 * time.Second,
		ReadTimeout:     60 * time.Second,
		IdleTimeout:     5 * time.Minute,
		PingInterval:    30 * time.Second,
		MaxMessageSize:  1024 * 1024, // 1 MB
	}
}
