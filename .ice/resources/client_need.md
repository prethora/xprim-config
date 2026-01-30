# Client Need: xprim-config Module

## Overview

A Golang module for adding configuration management capabilities to CLI tools. The module provides two embeddable Cobra commands (`config` and `configure`) plus a programmatic Manager interface for configuration access.

**This module is designed as a reusable package** that exposes a clean API for configuration management. The CLI tool included in this project (`xprim-config`) is a test harness that consumes the module's public API—the same API that other CLI tools will use when they import this module to provide configuration capabilities.

The module is intended to be embedded into larger CLI applications. For example, a transcription CLI might import this module to provide `mytool config get api_key` and `mytool configure` commands alongside its core functionality.

Key features:
- Controlled configuration with pre-defined keys and validation
- Environment variable fallback support
- Interactive configuration wizard
- Sensitive value masking
- Cross-platform storage using XDG conventions

## Platform Support

### Target Platforms

**Primary Platforms:**
- **macOS** (arm64, amd64)
- **Linux** (amd64, arm64)
- **Windows** (amd64)

**Rationale**: CLI tools run on all major desktop platforms. Configuration management must work consistently across all of them.

**Platform-Specific Considerations**:
- **Storage paths**: Uses `~/.config/{appname}/` on macOS and Linux (respecting `XDG_CONFIG_HOME` on Linux), `%APPDATA%\{appname}\` on Windows
- **Directory creation**: Creates config directory and parent directories as needed

## Architecture

### Module Design Philosophy

The module must be implemented as a **standalone, importable Go package** with a well-defined public API. The package should:

- Accept configuration (app name, key definitions) at construction time
- Manage configuration storage in platform-appropriate directories
- Validate values against defined rules before storing
- Resolve values with proper priority (explicit → env var → default)
- Expose commands via Cobra for easy integration into parent CLIs
- Be fully testable with temporary directories

### Integration Pattern

The module exposes Cobra commands that parent CLIs attach to their command tree:

```go
// In parent CLI
import "github.com/prethora/xprim-config/config"

func main() {
    rootCmd := &cobra.Command{Use: "mytool"}
    
    // Define configuration keys
    cfg := config.Config{
        AppName: "mytool",
        Keys: []config.KeyDef{
            {
                Name:        "api_key",
                EnvVar:      "MYTOOL_API_KEY",
                Sensitive:   true,
            },
            {
                Name:        "model",
                Default:     "gpt-4",
                Pattern:     `^gpt-[0-9a-z\-]+$`,
            },
            {
                Name:        "max_tokens",
                Default:     "1000",
                Validate:    validatePositiveInt,
            },
        },
    }
    
    // Attach the config subcommand
    configCmd := config.NewCommand(cfg)
    rootCmd.AddCommand(configCmd)
    
    // Optionally attach the configure subcommand
    configureCmd := config.NewConfigureCommand(config.ConfigureConfig{
        Config:      cfg,
        Keys:        []string{"api_key", "model", "max_tokens"},
        Description: "Set up mytool for first use.",
    })
    rootCmd.AddCommand(configureCmd)
    
    rootCmd.Execute()
}
```

This results in commands like:
```
mytool config get api_key
mytool config set model gpt-4-turbo
mytool config delete api_key
mytool config list
mytool config list -a
mytool configure
```

## Public API Surface

```go
package config

import (
    "github.com/spf13/cobra"
)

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

// Manager provides programmatic access to configuration.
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

// ManagerOption configures a Manager.
type ManagerOption func(*managerConfig)

// WithLogger sets a logger for diagnostic output.
func WithLogger(logger Logger) ManagerOption

// Logger interface for diagnostic output.
type Logger interface {
    Log(level string, message string)
}

// NewManager creates a new configuration Manager.
func NewManager(cfg Config, opts ...ManagerOption) (Manager, error)

// NewCommand creates the "config" Cobra command with get/set/delete/list subcommands.
func NewCommand(cfg Config) *cobra.Command

// NewConfigureCommand creates the "configure" Cobra command for interactive setup.
func NewConfigureCommand(cfg ConfigureConfig) *cobra.Command
```

### Consumer Usage Pattern (Programmatic)

```go
// 1. Define keys
cfg := config.Config{
    AppName: "mytool",
    Keys: []config.KeyDef{
        {Name: "api_key", EnvVar: "MYTOOL_API_KEY", Sensitive: true},
        {Name: "model", Default: "gpt-4"},
    },
}

// 2. Create manager
mgr, err := config.NewManager(cfg)

// 3. Get values (with resolution)
apiKey, err := mgr.Get("api_key")
if errors.Is(err, config.ErrKeyNotSet) {
    // Handle missing required config
}

// 4. Check if explicitly set
isSet, _ := mgr.IsSet("model")

// 5. Set values programmatically
err = mgr.Set("model", "gpt-4-turbo")

// 6. Delete explicit values (falls back to env/default)
err = mgr.Delete("model")
```

## Core Functionality

### Value Resolution Priority

When retrieving a configuration value, the following priority order is used:

```
1. Explicit value (stored in config.json)
        ↓ if not set
2. Environment variable (if EnvVar is defined and set)
        ↓ if not set
3. Default value (if Default is defined)
        ↓ if not set
4. Not set (return ErrKeyNotSet)
```

### Key Validation

Values are validated before being stored:

1. **Pattern validation** (if `Pattern` is set): Value must match the regex
2. **Custom validation** (if `Validate` is set): Function must return nil

Both validations are applied in order. If either fails, the value is rejected.

### Config Command Behavior

**`config get <key>`**
- Returns the resolved value for the key
- Masks sensitive values unless `--show-sensitive` flag is used
- Exit code 0 if value resolved, specific exit code if not set

**`config set <key> <value>`**
- Validates the value against defined rules
- If key is marked Internal, displays warning and requires explicit "y" confirmation (default is "n")
- Stores value in config.json
- Exit code 0 on success, specific codes for validation failure or key not found

**`config delete <key>`**
- Removes the explicit value from config.json
- Key falls back to env var or default after deletion
- Exit code 0 on success, specific code if key was not set

**`config list`**
- By default, shows only explicitly set values
- With `-a` / `--all` flag, shows all defined keys with resolved values
- With `--json` flag, outputs JSON format
- With `--show-sensitive` flag, shows full sensitive values
- Sensitive values are masked by default (e.g., `sk-****1234`)

### Configure Command Behavior

The `configure` command provides an interactive wizard:

1. Displays optional description (if provided), followed by blank line
2. For each key in the specified order:
   - Displays key name as prompt
   - If key has EnvVar defined, shows note above prompt: `(can also be set via ENV_VAR_NAME)`
   - If environment variable is currently set, shows its value in parentheses
   - Shows default in brackets: `[current/env/default value]`
   - User input replaces value; pressing Enter accepts displayed default
   - Validates input immediately; on failure, shows error and re-prompts
   - **Saves each valid entry immediately** (not atomic—partial progress preserved)
3. Ctrl+C exits at any point, preserving any values already saved

**Default display logic** (in brackets):
1. If explicitly set → show that value
2. Else if EnvVar is set → show `use environment variable`
3. Else if Default or SuggestedDefault exists → show that value
4. Else → empty brackets

### Internal Key Protection

When `config set` is called on an Internal key:

```
Warning: 'cache_dir' is an internal configuration value.
This setting is managed automatically by the application.
Only modify it if you know what you're doing.

Set anyway? [y/N]: 
```

Default is "N". User must explicitly type "y" or "Y" to proceed.

## Storage Structure

### Platform-Specific Base Directories

| Platform | Base Path |
|----------|-----------|
| Linux | `$XDG_CONFIG_HOME/<app>/` or `~/.config/<app>/` |
| macOS | `~/.config/<app>/` |
| Windows | `%APPDATA%\<app>\` |

### Configuration File

Configuration is stored in `config.json`:

```json
{
  "api_key": "sk-abc123...",
  "model": "gpt-4-turbo",
  "max_tokens": "2000"
}
```

- All values are stored as strings
- Only explicitly set values are stored
- File is created on first write
- Directory is created if it doesn't exist

## Error Handling

### Sentinel Errors

```go
package config

import "errors"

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
)
```

### Exit Codes (CLI)

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | General error |
| 2 | Invalid arguments / usage error |
| 3 | Key not found (undefined key) |
| 4 | Key not set (no value resolved) |
| 5 | Validation failed |
| 6 | Storage error (filesystem) |
| 7 | User cancelled (e.g., declined internal key confirmation) |

## Thread Safety

- **Manager is thread-safe** — All Manager methods can be called concurrently
- **File locking** — Write operations use appropriate locking to prevent corruption
- **Read-after-write** — A Get after Set will see the new value

## Configuration via Environment

| Variable | Description |
|----------|-------------|
| `<APPNAME>_CONFIG_DIR` | Override the configuration directory |

Where `<APPNAME>` is the uppercase form of Config.AppName (e.g., `MYTOOL_CONFIG_DIR`).

## CLI Test Interface

The module includes a standalone CLI for testing:

```
xprim-config config get <key> [--show-sensitive]
xprim-config config set <key> <value>
xprim-config config delete <key>
xprim-config config list [-a|--all] [--json] [--show-sensitive]
xprim-config configure
```

The test CLI uses `AppName: "xprim"` and defines a set of test keys:

```go
Keys: []config.KeyDef{
    {Name: "api_key", EnvVar: "XPRIM_API_KEY", Sensitive: true},
    {Name: "model", Default: "default-model", Pattern: `^[a-z0-9\-]+$`},
    {Name: "max_tokens", Default: "1000", Validate: validatePositiveInt},
    {Name: "output_format", Default: "json", Pattern: `^(json|text|yaml)$`},
    {Name: "cache_dir", Internal: true, SuggestedDefault: "~/.cache/xprim"},
    {Name: "debug_level", SuggestedDefault: "info", Pattern: `^(debug|info|warn|error)$`},
}
```

The `configure` command uses keys: `["api_key", "model", "max_tokens", "output_format", "debug_level"]` (excludes internal `cache_dir`).

**The CLI must not access any internal/unexported functionality**—if the CLI needs something to work, it must be exposed in the public API.

## Code Quality Expectations

| Component | Quality Level | Rationale |
|-----------|---------------|-----------|
| Public API design | Production-ready | Contract for all consumers |
| Value resolution | Production-ready | Core business logic |
| Validation | Production-ready | Data integrity |
| Storage layer | Production-ready | Data integrity matters |
| Configure wizard | Production-ready | User experience |
| CLI scaffolding | Functional | Test harness |

## Out of Scope

- Configuration file formats other than JSON
- Nested or complex value types (all values are strings)
- Configuration file encryption
- Remote configuration sources
- Configuration file watching/hot reload
- Configuration migration between versions
- Backup/restore functionality

## Success Criteria

1. **Cross-platform storage**: Correctly uses platform-appropriate directories on macOS, Linux, and Windows
2. **Value resolution**: Proper priority chain (explicit → env var → default → not set)
3. **Validation**: Pattern and custom function validation work correctly
4. **Sensitive masking**: Sensitive values properly masked in output by default
5. **Internal protection**: Internal keys require explicit confirmation to set
6. **Configure wizard**: Interactive prompts work correctly with defaults and validation
7. **Incremental save**: Configure saves each value immediately
8. **CLI integration**: Seamlessly embeds into parent CLI tools via Cobra
9. **Programmatic API**: Clean Manager interface for non-CLI usage
10. **Error clarity**: All errors are typed and actionable
11. **Exit codes**: CLI returns appropriate exit codes for scripting
12. **Thread safety**: Safe for concurrent use from multiple goroutines
13. **API validation**: Test CLI operates using only public API

## Dependencies

### External Dependencies

```
module github.com/prethora/xprim-config

go 1.21

require (
    github.com/spf13/cobra v1.8.0
)
```

### Standard Library Usage

| Package | Usage |
|---------|-------|
| `encoding/json` | Configuration file parsing |
| `errors` | Sentinel errors, wrapping |
| `fmt` | Formatted output |
| `os` | File operations, environment |
| `path/filepath` | Cross-platform paths |
| `regexp` | Pattern validation |
| `runtime` | Platform detection (GOOS) |
| `sync` | Thread-safe access |