package outbound

import (
	"context"
)

// LogLevel represents the severity level of a log message.
type LogLevel int

const (
	// LogLevelDebug is for detailed diagnostic information.
	LogLevelDebug LogLevel = iota
	// LogLevelInfo is for informational messages.
	LogLevelInfo
	// LogLevelWarn is for warning messages.
	LogLevelWarn
	// LogLevelError is for error messages.
	LogLevelError
	// LogLevelFatal is for fatal error messages.
	LogLevelFatal
)

// String returns the string representation of the log level.
func (l LogLevel) String() string {
	switch l {
	case LogLevelDebug:
		return "debug"
	case LogLevelInfo:
		return "info"
	case LogLevelWarn:
		return "warn"
	case LogLevelError:
		return "error"
	case LogLevelFatal:
		return "fatal"
	default:
		return "unknown"
	}
}

// Logger defines the interface for structured logging.
// Implementations can use zap, logrus, or standard log package.
type Logger interface {
	// Debug logs a debug message with optional fields.
	Debug(ctx context.Context, msg string, fields map[string]interface{})

	// Info logs an informational message with optional fields.
	Info(ctx context.Context, msg string, fields map[string]interface{})

	// Warn logs a warning message with optional fields.
	Warn(ctx context.Context, msg string, fields map[string]interface{})

	// Error logs an error message with optional fields.
	Error(ctx context.Context, msg string, err error, fields map[string]interface{})

	// Fatal logs a fatal error message and exits the application.
	// Use with extreme caution.
	Fatal(ctx context.Context, msg string, err error, fields map[string]interface{})

	// With creates a new logger with additional fields that will be included in all subsequent log messages.
	With(fields map[string]interface{}) Logger

	// WithContext creates a new logger with context-specific fields (e.g., request ID, user ID).
	WithContext(ctx context.Context) Logger

	// SetLevel sets the minimum log level. Messages below this level are not logged.
	SetLevel(level LogLevel)

	// GetLevel returns the current log level.
	GetLevel() LogLevel
}

// Common log field keys (exported as constants for consistency)
const (
	// Notification fields
	FieldNotificationID = "notification_id"
	FieldRecipient      = "recipient"
	FieldChannel        = "channel"
	FieldPriority       = "priority"
	FieldStatus         = "status"
	FieldProvider       = "provider"
	FieldRetryCount     = "retry_count"
	FieldBatchID        = "batch_id"

	// Error fields
	FieldError        = "error"
	FieldErrorType    = "error_type"
	FieldErrorMessage = "error_message"
	FieldStackTrace   = "stack_trace"

	// Performance fields
	FieldDuration  = "duration_ms"
	FieldQueueSize = "queue_size"
	FieldDLQSize   = "dlq_size"

	// Context fields
	FieldRequestID     = "request_id"
	FieldUserID        = "user_id"
	FieldCorrelationID = "correlation_id"
	FieldTraceID       = "trace_id"
	FieldSpanID        = "span_id"

	// Circuit breaker fields
	FieldCircuitState = "circuit_state"
	FieldCircuitName  = "circuit_name"

	// Rate limiter fields
	FieldRateLimitKey = "rate_limit_key"
	FieldRateLimitHit = "rate_limit_hit"
)
