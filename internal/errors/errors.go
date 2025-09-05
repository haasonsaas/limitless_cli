package errors

import (
	"fmt"
	"log"
	"os"
)

// ErrorLevel represents the severity of an error
type ErrorLevel int

const (
	ErrorLevelInfo ErrorLevel = iota
	ErrorLevelWarn
	ErrorLevelError
	ErrorLevelFatal
)

// String returns the string representation of an error level
func (e ErrorLevel) String() string {
	switch e {
	case ErrorLevelInfo:
		return "INFO"
	case ErrorLevelWarn:
		return "WARN"
	case ErrorLevelError:
		return "ERROR"
	case ErrorLevelFatal:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// ErrorHandler provides centralized error handling and logging
type ErrorHandler struct {
	logger *log.Logger
}

// NewErrorHandler creates a new error handler
func NewErrorHandler() *ErrorHandler {
	return &ErrorHandler{
		logger: log.New(os.Stderr, "", log.LstdFlags),
	}
}

// LogError logs an error with context and level
func (h *ErrorHandler) LogError(level ErrorLevel, operation string, err error) {
	if err == nil {
		return
	}

	prefix := fmt.Sprintf("[%s] %s:", level.String(), operation)
	h.logger.Printf("%s %v", prefix, err)
}

// WrapError wraps an error with operation context
func (h *ErrorHandler) WrapError(operation string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s failed: %w", operation, err)
}

// HandleRecoverable handles recoverable errors by logging them and continuing
func (h *ErrorHandler) HandleRecoverable(operation string, err error) bool {
	if err == nil {
		return false
	}
	h.LogError(ErrorLevelWarn, operation, err)
	return true
}

// HandleCritical handles critical errors that should stop execution
func (h *ErrorHandler) HandleCritical(operation string, err error) {
	if err == nil {
		return
	}
	h.LogError(ErrorLevelFatal, operation, err)
	os.Exit(1)
}

// NewAPIError creates a user-friendly API error
func NewAPIError(status int, operation string, err error) error {
	if status >= 500 {
		return fmt.Errorf("%s failed due to server error (status %d). Please try again later: %w", operation, status, err)
	} else if status == 401 {
		return fmt.Errorf("%s failed due to authentication error. Please check your API key: %w", operation, err)
	} else if status == 429 {
		return fmt.Errorf("%s failed due to rate limiting. Please wait and try again: %w", operation, err)
	} else if status >= 400 {
		return fmt.Errorf("%s failed with client error (status %d): %w", operation, status, err)
	}
	return fmt.Errorf("%s failed (status %d): %w", operation, status, err)
}

// NewDatabaseError creates a user-friendly database error
func NewDatabaseError(operation string, err error) error {
	return fmt.Errorf("database %s failed. Please check permissions and disk space: %w", operation, err)
}

// NewNetworkError creates a user-friendly network error
func NewNetworkError(operation string, err error) error {
	return fmt.Errorf("%s failed due to network error. Please check your connection and try again: %w", operation, err)
}

// NewValidationError creates a validation error
func NewValidationError(field string, value interface{}, reason string) error {
	return fmt.Errorf("validation failed for field '%s' with value '%v': %s", field, value, reason)
}

// NewConfigError creates a configuration error
func NewConfigError(setting string, err error) error {
	return fmt.Errorf("configuration error for '%s': %w", setting, err)
}

// NewServiceUnavailableError creates a service unavailable error
func NewServiceUnavailableError(service string, err error) error {
	return fmt.Errorf("%s service is currently unavailable. Please ensure it is running and accessible: %w", service, err)
}

// Global error handler instance
var defaultHandler = NewErrorHandler()

// Convenience functions for the default handler
func LogError(level ErrorLevel, operation string, err error) {
	defaultHandler.LogError(level, operation, err)
}

func WrapError(operation string, err error) error {
	return defaultHandler.WrapError(operation, err)
}

func HandleRecoverable(operation string, err error) bool {
	return defaultHandler.HandleRecoverable(operation, err)
}

func HandleCritical(operation string, err error) {
	defaultHandler.HandleCritical(operation, err)
}
