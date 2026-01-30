package config

import (
	"errors"
	"fmt"
)

// Sentinel errors for configuration operations.
// Use errors.Is() to check for specific error conditions.
var (
	// ErrKeyNotFound indicates the key is not defined in Config.Keys.
	// Returned by Manager.Get, Manager.Set, Manager.Delete, and Manager.IsSet
	// when the specified key name does not exist in the configuration schema.
	ErrKeyNotFound = errors.New("config: key not found")

	// ErrKeyNotSet indicates no value could be resolved for the key.
	// Returned by Manager.Get when there is no explicit value, no environment
	// variable set, and no default defined.
	ErrKeyNotSet = errors.New("config: key not set")

	// ErrValidationFailed indicates the value failed validation.
	// Returned by Manager.Set when the value does not match the Pattern regex
	// or the Validate function returns an error. The wrapped error contains
	// the specific validation message.
	ErrValidationFailed = errors.New("config: validation failed")

	// ErrInvalidPattern indicates the Pattern regex is invalid.
	// Returned during Manager/Command creation if a KeyDef.Pattern cannot
	// be compiled as a valid regular expression.
	ErrInvalidPattern = errors.New("config: invalid pattern regex")

	// ErrStorageError indicates a filesystem operation failed.
	// Returned when reading or writing the config file fails due to
	// permission issues, disk errors, malformed JSON, or lock timeout.
	ErrStorageError = errors.New("config: storage error")

	// ErrInternalKeyInConfigure indicates an Internal key was included
	// in ConfigureConfig.Keys. Internal keys are managed automatically
	// and should not appear in the interactive configuration wizard.
	ErrInternalKeyInConfigure = errors.New("config: internal key cannot be in configure list")

	// ErrInvalidConfig indicates the Config is invalid.
	// Returned during construction if AppName is empty, Keys is empty,
	// key names are empty, or duplicate key names are found.
	ErrInvalidConfig = errors.New("config: invalid configuration")
)

// ExitError represents an error that should result in a specific exit code.
// Commands return ExitError instead of calling os.Exit directly, allowing
// the error paths to be unit tested. The main function handles the actual exit.
type ExitError struct {
	Code    int
	Message string
}

// Error implements the error interface.
func (e *ExitError) Error() string {
	return e.Message
}

// NewExitError creates an ExitError with the given code and formatted message.
func NewExitError(code int, format string, args ...interface{}) *ExitError {
	return &ExitError{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
	}
}

// IsExitError checks if err is or wraps an ExitError and returns it.
func IsExitError(err error) (*ExitError, bool) {
	var exitErr *ExitError
	if errors.As(err, &exitErr) {
		return exitErr, true
	}
	return nil, false
}
