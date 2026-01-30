# Architecture: xprim-config Module

## 1. Package Overview

```
github.com/prethora/xprim-config/
├── config/                      # Main package - all public API
│   ├── config.go               # Types: Config, KeyDef, ConfigureConfig
│   ├── manager.go              # Manager interface and implementation
│   ├── commands.go             # NewCommand, NewConfigureCommand
│   ├── errors.go               # Sentinel errors
│   ├── constants.go            # Exit codes, timeouts
│   └── internal/               # Unexported implementation details
│       ├── storage/            # File operations, directory resolution
│       │   ├── storage.go      # Storage interface and implementation
│       │   ├── paths.go        # Platform-specific path resolution
│       │   └── lock.go         # File locking mechanism
│       └── wizard/             # Interactive prompt handling
│           ├── wizard.go       # Wizard runner
│           └── prompt.go       # Prompt display and validation
└── cmd/
    └── xprim-config/           # Test CLI binary
        └── main.go
```

## 2. Shared Types

### 2.1 Errors (`errors.go`)

```go
// Package config provides configuration management capabilities for CLI tools.
package config

import "errors"

// Sentinel errors for configuration operations.
// Use errors.Is() to check for specific error conditions.
var (
	// ErrKeyNotFound indicates the key is not defined in Config.Keys.
	ErrKeyNotFound = errors.New("config: key not found")

	// ErrKeyNotSet indicates no value could be resolved for the key.
	// (No explicit value, no env var set, and no default defined.)
	ErrKeyNotSet = errors.New("config: key not set")

	// ErrValidationFailed indicates the value failed validation.
	// The wrapped error contains the validation message.
	ErrValidationFailed = errors.New("config: validation failed")

	// ErrInvalidPattern indicates the Pattern regex is invalid.
	// Returned during Manager/Command creation.
	ErrInvalidPattern = errors.New("config: invalid pattern regex")

	// ErrStorageError indicates a filesystem operation failed.
	ErrStorageError = errors.New("config: storage error")

	// ErrInternalKeyInConfigure indicates an Internal key was included
	// in ConfigureConfig.Keys.
	ErrInternalKeyInConfigure = errors.New("config: internal key cannot be in configure list")

	// ErrInvalidConfig indicates the Config is invalid.
	// Returned during construction if AppName is empty, Keys is empty,
	// or duplicate key names are found.
	ErrInvalidConfig = errors.New("config: invalid configuration")
)
```

### 2.2 Configuration Types (`config.go`)

```go
package config

// KeyDef defines a configuration key and its behavior.
type KeyDef struct {
	// Name is the key identifier used in get/set operations.
	Name string

	// Default is the fallback value used when not explicitly set
	// and no environment variable is configured or set.
	// This is a "true default" that affects resolution.
	Default string

	// SuggestedDefault is displayed in the configure wizard but
	// is NOT used as a fallback. If the user doesn't set a value,
	// it remains unset (unlike Default which would be used).
	SuggestedDefault string

	// EnvVar is the environment variable name to check as fallback.
	// Checked after explicit value, before Default.
	EnvVar string

	// Pattern is a regex pattern for validation.
	// If set, values must match this pattern.
	Pattern string

	// Validate is a custom validation function.
	// Called after Pattern validation (if both are set).
	// Returns nil if valid, or an error with a descriptive message.
	Validate func(value string) error

	// Internal marks this key as not intended for direct user configuration.
	// Internal keys are excluded from the configure wizard.
	// When setting via "config set", user receives a warning and must confirm.
	Internal bool

	// Sensitive marks this key's value as sensitive (e.g., API keys, tokens).
	// Sensitive values are masked in output (e.g., "sk-****1234").
	Sensitive bool
}

// Config configures the config module.
type Config struct {
	// AppName determines the storage directory name.
	// Example: "mytool" → ~/.config/mytool/config.json on Linux/macOS
	AppName string

	// Keys defines all valid configuration keys.
	// Only defined keys can be get/set.
	Keys []KeyDef

	// ConfigDir overrides the default configuration directory.
	// If empty, uses platform-appropriate default.
	// Can also be set via environment variable: <APPNAME>_CONFIG_DIR
	ConfigDir string
}

// ConfigureConfig configures the configure command.
type ConfigureConfig struct {
	// Config is the shared configuration (AppName and Keys).
	Config Config

	// Keys is the ordered list of key names to prompt for.
	// Must be a subset of Config.Keys names.
	// Internal keys are not allowed in this list.
	Keys []string

	// Description is optional text displayed before the interactive prompts.
	// Separated from prompts by a blank line.
	Description string
}
```

### 2.3 Constants (`constants.go`)

```go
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
```

## 3. Public API

### 3.1 Logger Interface (`manager.go`)

```go
package config

// Logger interface for diagnostic output.
// Logging is opt-in via the WithLogger option.
type Logger interface {
	// Log writes a diagnostic message at the specified level.
	// Levels: "debug", "info", "warn", "error"
	Log(level string, message string)
}
```

### 3.2 Manager Option (`manager.go`)

```go
package config

// ManagerOption configures a Manager.
type ManagerOption func(*managerConfig)

// WithLogger sets a logger for diagnostic output.
// If not set, the Manager operates silently.
func WithLogger(logger Logger) ManagerOption
```

### 3.3 Manager Interface (`manager.go`)

```go
package config

// Manager provides programmatic access to configuration.
// Manager is thread-safe; all methods can be called concurrently.
type Manager interface {
	// Get returns the resolved value for a key.
	// Resolution priority: explicit value → environment variable → default.
	// Returns empty string and ErrKeyNotSet if no value can be resolved.
	// Returns ErrKeyNotFound if key is not defined.
	Get(key string) (string, error)

	// IsSet returns true if the key has an explicitly set value in config.json.
	// Returns false if the value comes from env var, default, or is unset.
	// Returns ErrKeyNotFound if key is not defined.
	IsSet(key string) (bool, error)

	// Set stores a value for a key in config.json.
	// Validates the value against Pattern and Validate function if defined.
	// Returns ErrKeyNotFound if key is not defined.
	// Returns ErrValidationFailed if validation fails.
	Set(key, value string) error

	// Delete removes an explicitly set value from config.json.
	// The key will fall back to env var or default after deletion.
	// Returns ErrKeyNotFound if key is not defined.
	// Returns ErrKeyNotSet if key was not explicitly set.
	Delete(key string) error
}
```

### 3.4 Constructors (`manager.go`, `commands.go`)

```go
package config

import "github.com/spf13/cobra"

// NewManager creates a new configuration Manager.
//
// Construction-time validation:
//   - AppName must be non-empty
//   - Keys must contain at least one key definition
//   - Key names must be unique and non-empty
//   - If KeyDef.Pattern is set, it must be valid regex (returns ErrInvalidPattern if not)
//
// The Manager does not access the filesystem during construction.
// Directory and file are created lazily on first write operation.
func NewManager(cfg Config, opts ...ManagerOption) (Manager, error)

// NewCommand creates the "config" Cobra command with get/set/delete/list subcommands.
//
// Construction-time validation is the same as NewManager.
// The returned command can be added to any parent Cobra command.
//
// CommandOption can be used to inject I/O streams for testing:
//   - WithStdin(r) sets the input reader
//   - WithStdout(w) sets the output writer
//   - WithStderr(w) sets the error writer
func NewCommand(cfg Config, opts ...CommandOption) *cobra.Command

// NewConfigureCommand creates the "configure" Cobra command for interactive setup.
//
// Construction-time validation:
//   - All validation from NewManager applies to cfg.Config
//   - All key names in cfg.Keys must exist in cfg.Config.Keys
//   - No key in cfg.Keys may be marked as Internal (returns ErrInternalKeyInConfigure)
//
// CommandOption can be used to inject I/O streams for testing.
//
// The returned command can be added to any parent Cobra command.
func NewConfigureCommand(cfg ConfigureConfig, opts ...CommandOption) *cobra.Command
```

## 4. Internal Implementation Types

### 4.1 Manager Config (`manager.go`)

```go
package config

// managerConfig holds options passed via ManagerOption.
type managerConfig struct {
	// logger is the optional logger for diagnostic output.
	// May be nil if no logger was configured.
	logger Logger
}
```

### 4.2 Key Entry (`manager.go`)

```go
package config

import "regexp"

// keyEntry is an internal helper that pairs a key definition with its compiled regex.
type keyEntry struct {
	// def is the original key definition from Config.Keys.
	def KeyDef

	// compiledPattern is the pre-compiled regex for Pattern validation.
	// Nil if KeyDef.Pattern is empty.
	compiledPattern *regexp.Regexp
}
```

### 4.3 Manager Implementation (`manager.go`)

```go
package config

import (
	"sync"

	"github.com/prethora/xprim-config/config/internal/storage"
)

// manager is the concrete implementation of the Manager interface.
// It is thread-safe for concurrent access.
type manager struct {
	// cfg is the configuration passed at construction time.
	cfg Config

	// keys is a lookup map from key name to key entry for O(1) access.
	keys map[string]*keyEntry

	// mu protects internal state for thread-safe operations.
	mu sync.RWMutex

	// logger is the optional logger for diagnostic output.
	// May be nil if no logger was configured.
	logger Logger

	// configDir is the resolved configuration directory path.
	// Computed at construction time from cfg.ConfigDir, env var, or platform default.
	configDir string

	// storage handles persistence of configuration data.
	// Created lazily on first read/write operation.
	storage storage.Storage
}
```

### 4.4 Manager Method Signatures (`manager.go`)

```go
package config

// Get returns the resolved value for a key.
// Resolution priority: explicit value → environment variable → default.
func (m *manager) Get(key string) (string, error)

// IsSet returns true if the key has an explicitly set value in config.json.
func (m *manager) IsSet(key string) (bool, error)

// Set stores a value for a key in config.json after validation.
func (m *manager) Set(key, value string) error

// Delete removes an explicitly set value from config.json.
func (m *manager) Delete(key string) error

// findKey returns the key entry for the given name, or ErrKeyNotFound if not defined.
func (m *manager) findKey(name string) (*keyEntry, error)

// resolveValue implements the value resolution chain.
// Returns the resolved value and true if found, or empty string and false if not set.
// This method reads from config.json and checks environment variables.
func (m *manager) resolveValue(entry *keyEntry) (string, bool)

// validateValue runs pattern and custom validation on the given value.
// Returns nil if valid, or ErrValidationFailed (wrapped) if validation fails.
func (m *manager) validateValue(entry *keyEntry, value string) error
```

## 5. Internal Storage Layer (`internal/storage/`)

### 5.1 Storage Interface (`storage.go`)

```go
// Package storage provides filesystem operations for configuration persistence.
package storage

// Storage abstracts filesystem operations for configuration data.
// This interface enables testing with mock implementations.
type Storage interface {
	// Read loads the configuration from disk.
	// Returns an empty map (not error) if the file doesn't exist.
	// Returns error for malformed JSON or permission issues.
	Read() (map[string]string, error)

	// Write persists the configuration to disk.
	// Creates the directory and file if they don't exist.
	// Uses file locking to prevent concurrent write corruption.
	Write(data map[string]string) error
}
```

### 5.2 Storage Implementation (`storage.go`)

```go
package storage

import (
	"os"
	"time"
)

// storage is the concrete implementation of the Storage interface.
type storage struct {
	// configPath is the full path to config.json.
	configPath string

	// lockTimeout is the maximum duration to wait for lock acquisition.
	lockTimeout time.Duration
}

// NewStorage creates a new storage instance for the given config path.
// Returns the Storage interface to allow mock injection in tests.
func NewStorage(configPath string, lockTimeout time.Duration) Storage

// Read loads the configuration from disk.
// Returns an empty map if the file doesn't exist (not an error).
// Returns error wrapped with context for malformed JSON or I/O errors.
func (s *storage) Read() (map[string]string, error)

// Write persists the configuration to disk atomically.
// Creates parent directories if needed.
// Uses temp file + rename for atomic writes.
// Acquires file lock before writing.
func (s *storage) Write(data map[string]string) error
```

### 5.3 Path Resolution (`paths.go`)

```go
package storage

// ResolveConfigDir determines the configuration directory path.
//
// Resolution priority:
//  1. configDirOverride (if non-empty) - used directly
//  2. <APPNAME>_CONFIG_DIR environment variable (if set)
//  3. Platform-specific default:
//     - Linux: $XDG_CONFIG_HOME/<appname>/ or ~/.config/<appname>/
//     - macOS: ~/.config/<appname>/
//     - Windows: %APPDATA%\<appname>\
//
// Returns error if home directory cannot be determined.
func ResolveConfigDir(appName string, configDirOverride string) (string, error)

// configFileName is the name of the configuration file within the config directory.
const configFileName = "config.json"
```

### 5.4 File Locking

#### 5.4.1 Locker Interface (`lock.go`)

```go
package storage

// Locker provides mutual exclusion for file operations.
type Locker interface {
	// Lock acquires an exclusive lock on the file.
	// Blocks until lock is acquired or timeout expires.
	// Returns error if lock cannot be acquired within timeout.
	Lock() error

	// Unlock releases the lock.
	// Safe to call multiple times.
	Unlock() error
}
```

#### 5.4.2 Unix Implementation (`lock_unix.go`)

```go
//go:build !windows
// +build !windows

package storage

import (
	"os"
	"time"
)

// fileLock implements Locker using flock() advisory locking on Unix systems.
type fileLock struct {
	// file is the lock file handle.
	file *os.File

	// timeout is the maximum duration to wait for lock acquisition.
	timeout time.Duration
}

// newFileLock creates a new file lock for the given path.
// Creates the lock file if it doesn't exist.
func newFileLock(path string, timeout time.Duration) (*fileLock, error)

// Lock acquires an exclusive advisory lock using flock().
// Blocks until lock is acquired or timeout expires.
func (l *fileLock) Lock() error

// Unlock releases the advisory lock and closes the file handle.
func (l *fileLock) Unlock() error
```

#### 5.4.3 Windows Implementation (`lock_windows.go`)

```go
//go:build windows
// +build windows

package storage

import (
	"os"
	"time"
)

// fileLock implements Locker using LockFileEx() mandatory locking on Windows.
type fileLock struct {
	// file is the lock file handle.
	file *os.File

	// timeout is the maximum duration to wait for lock acquisition.
	timeout time.Duration
}

// newFileLock creates a new file lock for the given path.
// Creates the lock file if it doesn't exist.
func newFileLock(path string, timeout time.Duration) (*fileLock, error)

// Lock acquires an exclusive mandatory lock using LockFileEx().
// Blocks until lock is acquired or timeout expires.
func (l *fileLock) Lock() error

// Unlock releases the mandatory lock and closes the file handle.
func (l *fileLock) Unlock() error
```

### 5.5 Mock Storage (`mock_storage_test.go`)

```go
package storage

// MockStorage implements Storage for unit testing.
// Stores configuration in memory without filesystem access.
type MockStorage struct {
	// data is the in-memory configuration store.
	data map[string]string

	// ReadErr is returned by Read if set.
	ReadErr error

	// WriteErr is returned by Write if set.
	WriteErr error

	// ReadCalls tracks how many times Read was called.
	ReadCalls int

	// WriteCalls tracks how many times Write was called.
	WriteCalls int

	// LastWriteData captures the last data passed to Write.
	LastWriteData map[string]string
}

// NewMockStorage creates a new mock storage with empty data.
func NewMockStorage() *MockStorage

// Read returns the in-memory data or ReadErr if set.
func (m *MockStorage) Read() (map[string]string, error)

// Write stores data in memory or returns WriteErr if set.
func (m *MockStorage) Write(data map[string]string) error

// SetData replaces the in-memory data for test setup.
func (m *MockStorage) SetData(data map[string]string)

// Reset clears all data and counters for test isolation.
func (m *MockStorage) Reset()
```

## 6. CLI Commands (`commands.go`)

### 6.1 Masking Function

```go
package config

// maskValue masks sensitive values for display.
// If length ≤ 8: returns "****"
// Otherwise: returns first 2-3 chars + "****" + last 4 chars
// Example: "sk-proj-abc123xyz5678" → "sk-****5678"
func maskValue(value string) string
```

### 6.2 Value Source Type

```go
package config

// valueSource indicates where a configuration value came from.
type valueSource string

const (
	// sourceSet indicates the value is explicitly set in config.json.
	sourceSet valueSource = "set"

	// sourceEnv indicates the value comes from an environment variable.
	sourceEnv valueSource = "env"

	// sourceDefault indicates the value comes from KeyDef.Default.
	sourceDefault valueSource = "default"

	// sourceNotSet indicates no value could be resolved.
	sourceNotSet valueSource = "not set"
)
```

### 6.3 List Output Types

```go
package config

// listEntry represents a single key's value and metadata for JSON output.
type listEntry struct {
	// Value is the resolved value (possibly masked if sensitive).
	Value string `json:"value"`

	// Source indicates where the value came from.
	Source valueSource `json:"source"`

	// Sensitive is true if this key is marked as sensitive.
	// Only included in JSON if true.
	Sensitive bool `json:"sensitive,omitempty"`
}
```

### 6.4 I/O Abstraction

```go
package config

import "io"

// commandIO provides I/O streams for CLI commands.
// This abstraction enables testing without real terminal I/O.
type commandIO struct {
	// stdin is the input stream (for reading user input).
	stdin io.Reader

	// stdout is the standard output stream.
	stdout io.Writer

	// stderr is the error output stream.
	stderr io.Writer
}
```

### 6.5 Command Builder Signatures

```go
package config

import "github.com/spf13/cobra"

// buildGetCommand creates the "get" subcommand.
// Flags: --show-sensitive
func buildGetCommand(mgr Manager, keys map[string]*keyEntry, cio *commandIO) *cobra.Command

// buildSetCommand creates the "set" subcommand.
// Handles internal key confirmation prompts.
func buildSetCommand(mgr Manager, keys map[string]*keyEntry, cio *commandIO) *cobra.Command

// buildDeleteCommand creates the "delete" subcommand.
// Note: Returns ExitSuccess (0) when Manager.Delete returns ErrKeyNotSet.
// This provides idempotent delete behavior - deleting an unset key is not an error.
func buildDeleteCommand(mgr Manager, keys map[string]*keyEntry, cio *commandIO) *cobra.Command

// buildListCommand creates the "list" subcommand.
// Flags: -a/--all, --json, --show-sensitive
// keyOrder preserves the original definition order for consistent output.
func buildListCommand(mgr Manager, keys map[string]*keyEntry, keyOrder []string, cio *commandIO) *cobra.Command
```

### 6.6 Internal Key Confirmation

```go
package config

import "io"

// promptInternalKeyConfirmation displays a warning and prompts for confirmation.
// Returns true if user confirms (enters "y" or "Y"), false otherwise.
// Default is "N" (decline).
func promptInternalKeyConfirmation(keyName string, stdin io.Reader, stdout io.Writer) bool
```

### 6.7 Command Options (`commands.go`)

```go
package config

import "io"

// commandConfig holds options passed via CommandOption.
type commandConfig struct {
	// stdin is the input stream for reading user input.
	// Defaults to os.Stdin if not set.
	stdin io.Reader

	// stdout is the standard output stream.
	// Defaults to os.Stdout if not set.
	stdout io.Writer

	// stderr is the error output stream.
	// Defaults to os.Stderr if not set.
	stderr io.Writer
}

// CommandOption configures command behavior.
// Used to inject I/O streams for testing.
type CommandOption func(*commandConfig)

// WithStdin sets the input stream for commands.
// Use this to inject test input instead of os.Stdin.
func WithStdin(r io.Reader) CommandOption

// WithStdout sets the standard output stream for commands.
// Use this to capture output in tests instead of os.Stdout.
func WithStdout(w io.Writer) CommandOption

// WithStderr sets the error output stream for commands.
// Use this to capture errors in tests instead of os.Stderr.
func WithStderr(w io.Writer) CommandOption
```

## 7. Internal Wizard Layer (`internal/wizard/`)

### 7.1 Wizard Runner (`wizard.go`)

```go
// Package wizard provides interactive configuration prompting.
package wizard

import "io"

// Wizard runs an interactive configuration session.
// It prompts for each key in order and saves values incrementally.
type Wizard struct {
	// mgr is the ManagerWriter used to save configuration values.
	mgr ManagerWriter

	// keys is the ordered list of keys to prompt for.
	keys []*KeyInfo

	// desc is the optional description shown before prompts.
	desc string

	// stdin is the input stream for reading user responses.
	stdin io.Reader

	// stdout is the output stream for prompts and messages.
	stdout io.Writer
}

// NewWizard creates a new configuration wizard.
func NewWizard(mgr ManagerWriter, keys []*KeyInfo, desc string, stdin io.Reader, stdout io.Writer) *Wizard

// Run executes the wizard, prompting for each key in order.
// Each valid value is saved immediately (incremental save).
// Returns nil on successful completion of all prompts.
// Returns error if an unrecoverable I/O error occurs.
// On EOF (Ctrl+C), returns without error, preserving already-saved values.
func (w *Wizard) Run() error
```

### 7.2 Prompter (`prompt.go`)

```go
package wizard

import "io"

// prompter handles the display and input for a single configuration key.
type prompter struct {
	// key is the key information and compiled pattern.
	key *KeyInfo

	// mgr is the ManagerWriter for value resolution and saving.
	mgr ManagerWriter

	// stdin is the input stream.
	stdin io.Reader

	// stdout is the output stream.
	stdout io.Writer
}

// newPrompter creates a prompter for the given key.
func newPrompter(key *KeyInfo, mgr ManagerWriter, stdin io.Reader, stdout io.Writer) *prompter

// prompt displays the prompt, reads input, validates, and saves.
// On validation failure, displays error and re-prompts.
// Loops until valid input is received or EOF.
// Returns nil on success, io.EOF on interrupt, or error on I/O failure.
func (p *prompter) prompt() error

// displayDefault computes what to show in the prompt brackets.
// Priority:
//  1. Explicit value in config.json (masked if sensitive)
//  2. "use environment variable" if EnvVar is set
//  3. KeyDef.Default value
//  4. KeyDef.SuggestedDefault value
//  5. Empty string
func (p *prompter) displayDefault() string

// readLine reads a single line from stdin.
// Returns the line without trailing newline, or io.EOF on end of input.
func (p *prompter) readLine() (string, error)

// formatPrompt formats the complete prompt string including env var note and default.
func (p *prompter) formatPrompt() string
```

### 7.3 Shared Types (for wizard package)

```go
package wizard

import "regexp"

// KeyInfo contains key information needed by the wizard without importing config.
// This type breaks the import cycle between config and wizard packages.
// The config package constructs KeyInfo values from KeyDef and compiled patterns.
type KeyInfo struct {
	// Name is the key identifier.
	Name string

	// Default is the fallback value (if defined).
	Default string

	// SuggestedDefault is displayed in prompts but not used as fallback.
	SuggestedDefault string

	// EnvVar is the environment variable name to check.
	EnvVar string

	// Sensitive indicates if the value should be masked in display.
	Sensitive bool

	// CompiledPattern is the pre-compiled regex for validation.
	// Nil if no pattern is defined.
	CompiledPattern *regexp.Regexp

	// Validate is the custom validation function.
	// Nil if no custom validation is defined.
	Validate func(value string) error
}

// ManagerWriter is the interface the wizard uses to interact with configuration.
// This breaks the import cycle by defining only the methods wizard needs.
//
// Note: The config.Manager interface is a superset of ManagerWriter.
// Any config.Manager value can be passed directly where ManagerWriter is expected.
type ManagerWriter interface {
	// Get returns the resolved value for a key.
	Get(key string) (string, error)

	// IsSet returns true if the key has an explicitly set value.
	IsSet(key string) (bool, error)

	// Set stores a value for a key.
	Set(key, value string) error
}
```

## 8. Test CLI Structure (`cmd/xprim-config/main.go`)

The test CLI demonstrates the public API usage pattern. It uses only exported types and functions from the config package.

```go
// Package main provides the xprim-config test CLI.
// This binary exercises the config module's public API.
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/prethora/xprim-config/config"
	"github.com/spf13/cobra"
)

// validatePositiveInt validates that a string represents a positive integer.
func validatePositiveInt(value string) error {
	n, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("must be a valid integer")
	}
	if n <= 0 {
		return fmt.Errorf("must be a positive integer")
	}
	return nil
}

// testKeys defines the configuration keys for the test CLI.
var testKeys = []config.KeyDef{
	{
		Name:      "api_key",
		EnvVar:    "XPRIM_API_KEY",
		Sensitive: true,
	},
	{
		Name:    "model",
		Default: "default-model",
		Pattern: `^[a-z0-9\-]+$`,
	},
	{
		Name:     "max_tokens",
		Default:  "1000",
		Validate: validatePositiveInt,
	},
	{
		Name:    "output_format",
		Default: "json",
		Pattern: `^(json|text|yaml)$`,
	},
	{
		Name:             "cache_dir",
		Internal:         true,
		SuggestedDefault: "~/.cache/xprim",
	},
	{
		Name:             "debug_level",
		SuggestedDefault: "info",
		Pattern:          `^(debug|info|warn|error)$`,
	},
}

// testConfig is the configuration for the test CLI.
var testConfig = config.Config{
	AppName: "xprim",
	Keys:    testKeys,
}

// testConfigureConfig defines the configure wizard behavior.
var testConfigureConfig = config.ConfigureConfig{
	Config:      testConfig,
	Keys:        []string{"api_key", "model", "max_tokens", "output_format", "debug_level"},
	Description: "Configure xprim settings.",
}

func main() {
	rootCmd := &cobra.Command{
		Use:   "xprim-config",
		Short: "Test CLI for xprim-config module",
	}

	// Attach config subcommand with get/set/delete/list
	configCmd := config.NewCommand(testConfig)
	rootCmd.AddCommand(configCmd)

	// Attach configure subcommand for interactive setup
	configureCmd := config.NewConfigureCommand(testConfigureConfig)
	rootCmd.AddCommand(configureCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
```
