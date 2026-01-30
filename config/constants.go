package config

import "time"

// Exit codes for CLI commands.
// These enable scripting and automation by signaling specific outcomes.
const (
	// ExitSuccess indicates the operation completed successfully.
	ExitSuccess = 0

	// ExitGeneralError indicates an unexpected error occurred.
	ExitGeneralError = 1

	// ExitInvalidArgs indicates wrong number of arguments or invalid usage.
	ExitInvalidArgs = 2

	// ExitKeyNotFound indicates the specified key is not defined in configuration schema.
	ExitKeyNotFound = 3

	// ExitKeyNotSet indicates the key exists but has no value resolved.
	ExitKeyNotSet = 4

	// ExitValidationFailed indicates the value does not pass validation rules.
	ExitValidationFailed = 5

	// ExitStorageError indicates a filesystem operation failed.
	ExitStorageError = 6

	// ExitUserCancelled indicates the user declined a confirmation prompt.
	ExitUserCancelled = 7
)

// Timeouts and limits.
const (
	// LockTimeout is the maximum duration to wait for file lock acquisition.
	// If lock cannot be acquired within this timeout, ErrStorageError is returned.
	LockTimeout = 5 * time.Second
)

// Masking thresholds for sensitive values.
const (
	// MaskMinLength is the minimum value length for partial masking.
	// Values shorter than this are fully masked as "****".
	MaskMinLength = 8

	// MaskSuffixLength is the number of trailing characters to show when masking.
	// Values longer than MaskMinLength show: prefix + "****" + last N chars.
	MaskSuffixLength = 4
)
