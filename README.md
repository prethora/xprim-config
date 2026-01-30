# xprim-config

A configuration management library for Go CLI tools. Provides embeddable Cobra commands and a programmatic API for consistent, validated configuration handling.

## Features

- **Schema-based configuration** - Define allowed keys with validation rules
- **Value resolution chain** - Explicit value → environment variable → default
- **Pattern and custom validation** - Regex patterns and validation functions
- **Sensitive value masking** - Automatic masking of API keys and secrets
- **Interactive wizard** - `configure` command for guided setup
- **Cross-platform storage** - XDG-compliant paths on Linux/macOS/Windows
- **Thread-safe operations** - File locking for concurrent access
- **Testable error handling** - ExitError pattern for unit testing CLI commands

## Installation

```bash
go get github.com/prethora/xprim-config
```

Requires Go 1.21 or later.

## Quick Start

```go
package main

import (
    "fmt"
    "os"

    "github.com/prethora/xprim-config/config"
    "github.com/spf13/cobra"
)

func main() {
    if err := run(); err != nil {
        // Handle ExitError for proper exit codes
        if exitErr, ok := config.IsExitError(err); ok {
            fmt.Fprintf(os.Stderr, "Error: %s\n", exitErr.Message)
            os.Exit(exitErr.Code)
        }
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }
}

func run() error {
    // Define configuration schema
    cfg := config.Config{
        AppName: "mytool",
        Keys: []config.KeyDef{
            {
                Name:      "api_key",
                EnvVar:    "MYTOOL_API_KEY",
                Sensitive: true,
            },
            {
                Name:    "model",
                Default: "gpt-4",
            },
        },
    }

    // Create root command
    rootCmd := &cobra.Command{
        Use:   "mytool",
        Short: "My CLI tool",
    }

    // Add config command (get/set/delete/list subcommands)
    configCmd, err := config.NewCommand(cfg)
    if err != nil {
        return err
    }
    rootCmd.AddCommand(configCmd)

    return rootCmd.Execute()
}
```

This gives you:

```bash
mytool config get api_key
mytool config set api_key "sk-xxx"
mytool config delete api_key
mytool config list
mytool config list --all
mytool config list --json
```

## Configuration Schema

### Config

The main configuration type defines your application and its keys:

```go
cfg := config.Config{
    // AppName determines storage directory (required)
    // Linux/macOS: ~/.config/<appname>/config.json
    // Windows: %APPDATA%\<appname>\config.json
    AppName: "mytool",

    // Keys defines all valid configuration keys (required, at least one)
    Keys: []config.KeyDef{...},

    // ConfigDir overrides the default directory (optional)
    // Can also be set via <APPNAME>_CONFIG_DIR environment variable
    ConfigDir: "/custom/path",
}
```

### KeyDef

Each configuration key is defined with a `KeyDef`:

```go
config.KeyDef{
    // Name is the key identifier (required, must be unique)
    Name: "api_key",

    // Default is the fallback value when not set and no env var
    Default: "default-value",

    // SuggestedDefault is shown in configure wizard but NOT used as fallback
    // Use when you want to suggest a value without making it the default
    SuggestedDefault: "gpt-4-turbo",

    // EnvVar is checked after explicit value, before Default
    EnvVar: "MYTOOL_API_KEY",

    // Pattern is a regex for validation (compiled once at construction)
    Pattern: `^[a-z0-9_]+$`,

    // Validate is a custom validation function (called after Pattern)
    Validate: func(value string) error {
        if len(value) < 10 {
            return errors.New("must be at least 10 characters")
        }
        return nil
    },

    // Internal marks keys not intended for direct user configuration
    // Excluded from configure wizard, requires confirmation in "config set"
    Internal: true,

    // Sensitive marks values that should be masked in output
    Sensitive: true,
}
```

## Value Resolution Chain

When retrieving a value, xprim-config checks sources in this order:

1. **Explicit value** - Stored in `config.json`
2. **Environment variable** - If `EnvVar` is defined and set
3. **Default value** - If `Default` is defined
4. **Not set** - Returns `ErrKeyNotSet`

```go
// Example: api_key with EnvVar: "MYTOOL_API_KEY", Default: ""

// If config.json has api_key = "stored-key"
mgr.Get("api_key") // → "stored-key"

// If config.json is empty but MYTOOL_API_KEY="env-key"
mgr.Get("api_key") // → "env-key"

// If config.json is empty and env var not set
mgr.Get("api_key") // → error: ErrKeyNotSet
```

## CLI Commands

### config command

Created with `config.NewCommand(cfg)`:

```bash
# Get a value (follows resolution chain)
mytool config get api_key
mytool config get api_key --show-sensitive  # Show unmasked value

# Set a value (validates before storing)
mytool config set api_key "sk-xxx"

# Delete a value (falls back to env var or default)
mytool config delete api_key

# List values
mytool config list                    # Only explicitly set values
mytool config list --all              # All keys with resolved values and sources
mytool config list --json             # JSON output
mytool config list --show-sensitive   # Show unmasked sensitive values
```

### configure command

Created with `config.NewConfigureCommand(configureCfg)`:

```go
configureCfg := config.ConfigureConfig{
    Config:      cfg,                                        // Same Config as above
    Keys:        []string{"api_key", "model"},              // Keys to prompt (order matters)
    Description: "Set up your API credentials.",            // Shown before prompts
}

configureCmd, err := config.NewConfigureCommand(configureCfg)
rootCmd.AddCommand(configureCmd)
```

Interactive session:

```
$ mytool configure
Set up your API credentials.

api_key: sk-my-secret-key
model [gpt-4]: gpt-4-turbo

Configuration complete!
```

Features:
- Shows current value (masked if sensitive) or default in brackets
- Empty input keeps current value or uses default
- Re-prompts on validation failure with error message
- Internal keys cannot be included in configure wizard

## Programmatic API (Manager)

For direct access without CLI commands:

```go
mgr, err := config.NewManager(cfg)
if err != nil {
    // Invalid config (empty AppName, duplicate keys, invalid Pattern)
}

// Get a value
value, err := mgr.Get("api_key")
if errors.Is(err, config.ErrKeyNotFound) {
    // Key not in schema
}
if errors.Is(err, config.ErrKeyNotSet) {
    // No value resolved
}

// Check if explicitly set (not from env var or default)
isSet, err := mgr.IsSet("api_key")

// Set a value (validates first)
err = mgr.Set("api_key", "sk-xxx")
if errors.Is(err, config.ErrValidationFailed) {
    // Pattern or Validate function failed
}

// Delete explicit value (falls back to env var or default)
err = mgr.Delete("api_key")
```

### Optional Logger

```go
type myLogger struct{}

func (l *myLogger) Log(level, message string) {
    log.Printf("[%s] %s", level, message)
}

mgr, err := config.NewManager(cfg, config.WithLogger(&myLogger{}))
```

## Validation

### Pattern Validation

Use regex patterns for format validation:

```go
{
    Name:    "email",
    Pattern: `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`,
}

{
    Name:    "port",
    Pattern: `^[0-9]+$`,
}
```

### Custom Validation

Use `Validate` for complex logic:

```go
{
    Name:    "max_tokens",
    Pattern: `^[0-9]+$`,  // Must be numeric
    Validate: func(value string) error {
        n, _ := strconv.Atoi(value)
        if n < 100 || n > 10000 {
            return fmt.Errorf("must be between 100 and 10000 (got %d)", n)
        }
        return nil
    },
}
```

Both Pattern and Validate can be used together - Pattern runs first.

## Sensitive Values

Mark keys as sensitive to mask them in output:

```go
{
    Name:      "api_key",
    Sensitive: true,
}
```

Masking behavior:
- Values ≤ 8 characters: `****`
- Longer values: `sk-****1234` (prefix + `****` + last 4 chars)

Use `--show-sensitive` flag to see full values:

```bash
mytool config get api_key              # sk-****xyz9
mytool config get api_key --show-sensitive  # sk-proj-abcdefghxyz9
```

## Internal Keys

For application-managed settings that users shouldn't normally modify:

```go
{
    Name:     "cache_version",
    Internal: true,
}
```

Internal keys:
- Are excluded from the `configure` wizard
- Show a warning and require confirmation when set via `config set`:

```
$ mytool config set cache_version 2
Warning: "cache_version" is an internal configuration value.
This setting is managed automatically by the application.
Only modify it if you know what you're doing.

Set anyway? [y/N]:
```

## Exit Codes

Commands return specific exit codes for scripting:

| Code | Constant | Meaning |
|------|----------|---------|
| 0 | `ExitSuccess` | Operation completed successfully |
| 1 | `ExitGeneralError` | Unexpected error |
| 2 | `ExitInvalidArgs` | Wrong arguments or usage |
| 3 | `ExitKeyNotFound` | Key not defined in schema |
| 4 | `ExitKeyNotSet` | Key has no resolved value |
| 5 | `ExitValidationFailed` | Value failed validation |
| 6 | `ExitStorageError` | Filesystem operation failed |
| 7 | `ExitUserCancelled` | User declined confirmation |

### Handling ExitError

Commands return `ExitError` instead of calling `os.Exit()` directly, enabling unit testing:

```go
func main() {
    if err := run(); err != nil {
        if exitErr, ok := config.IsExitError(err); ok {
            fmt.Fprintf(os.Stderr, "Error: %s\n", exitErr.Message)
            os.Exit(exitErr.Code)
        }
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }
}
```

## Error Handling

Use `errors.Is()` to check for specific errors:

```go
value, err := mgr.Get("key")
if err != nil {
    switch {
    case errors.Is(err, config.ErrKeyNotFound):
        // Key not in schema
    case errors.Is(err, config.ErrKeyNotSet):
        // No value (no explicit, no env var, no default)
    case errors.Is(err, config.ErrStorageError):
        // File read/write failed
    }
}

err = mgr.Set("key", "value")
if errors.Is(err, config.ErrValidationFailed) {
    // Pattern or Validate function failed
}
```

Available sentinel errors:
- `ErrKeyNotFound` - Key not defined in Config.Keys
- `ErrKeyNotSet` - No value could be resolved
- `ErrValidationFailed` - Value failed Pattern or Validate
- `ErrInvalidPattern` - Pattern regex is invalid (construction time)
- `ErrStorageError` - Filesystem operation failed
- `ErrInternalKeyInConfigure` - Internal key in ConfigureConfig.Keys
- `ErrInvalidConfig` - Invalid Config (empty AppName, etc.)

## Storage

### File Location

Configuration is stored in platform-appropriate directories:

| Platform | Path |
|----------|------|
| Linux | `$XDG_CONFIG_HOME/<appname>/config.json` or `~/.config/<appname>/config.json` |
| macOS | `~/.config/<appname>/config.json` |
| Windows | `%APPDATA%\<appname>\config.json` |

Override with:
- `Config.ConfigDir` field
- `<APPNAME>_CONFIG_DIR` environment variable

### File Format

Simple JSON object:

```json
{
  "api_key": "sk-xxx",
  "model": "gpt-4-turbo"
}
```

### Thread Safety

- File operations use file locking (5 second timeout)
- Manager methods are safe for concurrent use
- Multiple processes can access the same config file

## Complete Example

```go
package main

import (
    "errors"
    "fmt"
    "os"
    "strconv"
    "strings"

    "github.com/prethora/xprim-config/config"
    "github.com/spf13/cobra"
)

func validateAPIKey(value string) error {
    if !strings.HasPrefix(value, "sk_") {
        return errors.New("must start with 'sk_'")
    }
    if len(value) != 30 {
        return fmt.Errorf("must be exactly 30 characters (got %d)", len(value))
    }
    return nil
}

func validateMaxTokens(value string) error {
    n, _ := strconv.Atoi(value)
    if n < 500 {
        return fmt.Errorf("must be at least 500 (got %d)", n)
    }
    return nil
}

func main() {
    if err := run(); err != nil {
        if exitErr, ok := config.IsExitError(err); ok {
            fmt.Fprintf(os.Stderr, "Error: %s\n", exitErr.Message)
            os.Exit(exitErr.Code)
        }
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }
}

func run() error {
    cfg := config.Config{
        AppName: "mytool",
        Keys: []config.KeyDef{
            {
                Name:      "api_key",
                EnvVar:    "MYTOOL_API_KEY",
                Sensitive: true,
                Validate:  validateAPIKey,
            },
            {
                Name:             "model",
                Default:          "gpt-4",
                SuggestedDefault: "gpt-4-turbo",
            },
            {
                Name:     "max_tokens",
                Default:  "1000",
                Pattern:  `^[0-9]+$`,
                Validate: validateMaxTokens,
            },
            {
                Name:    "output_format",
                Default: "json",
            },
            {
                Name:     "cache_version",
                Internal: true,
            },
        },
    }

    configureCfg := config.ConfigureConfig{
        Config:      cfg,
        Keys:        []string{"api_key", "model", "max_tokens", "output_format"},
        Description: "Configure your API settings.",
    }

    rootCmd := &cobra.Command{
        Use:   "mytool",
        Short: "My CLI tool",
    }

    // Add config command
    configCmd, err := config.NewCommand(cfg)
    if err != nil {
        return fmt.Errorf("creating config command: %w", err)
    }
    rootCmd.AddCommand(configCmd)

    // Add configure command
    configureCmd, err := config.NewConfigureCommand(configureCfg)
    if err != nil {
        return fmt.Errorf("creating configure command: %w", err)
    }
    rootCmd.AddCommand(configureCmd)

    // Add your own commands that use config
    rootCmd.AddCommand(&cobra.Command{
        Use:   "run",
        Short: "Run the tool",
        RunE: func(cmd *cobra.Command, args []string) error {
            mgr, err := config.NewManager(cfg)
            if err != nil {
                return err
            }

            apiKey, err := mgr.Get("api_key")
            if err != nil {
                return fmt.Errorf("api_key required: run 'mytool configure' first")
            }

            model, _ := mgr.Get("model")
            fmt.Printf("Running with model %s...\n", model)
            _ = apiKey // use apiKey
            return nil
        },
    })

    return rootCmd.Execute()
}
```

## Testing

### Unit Testing Commands

The ExitError pattern enables unit testing error paths:

```go
func TestSetCommand_ValidationFailed(t *testing.T) {
    cfg := config.Config{
        AppName:   "testapp",
        ConfigDir: t.TempDir(),
        Keys:      []config.KeyDef{{Name: "key", Pattern: `^[a-z]+$`}},
    }

    cmd, _ := config.NewCommand(cfg)
    cmd.SetArgs([]string{"set", "key", "INVALID123"})

    err := cmd.Execute()
    exitErr, ok := config.IsExitError(err)
    if !ok {
        t.Fatalf("expected ExitError, got %v", err)
    }
    if exitErr.Code != config.ExitValidationFailed {
        t.Errorf("exit code = %d, want %d", exitErr.Code, config.ExitValidationFailed)
    }
}
```

### Integration Testing

Test the actual binary with `//go:build integration`:

```go
//go:build integration

func TestIntegration_SetAndGet(t *testing.T) {
    configDir := t.TempDir()

    cmd := exec.Command("./mytool", "config", "set", "model", "gpt-4-turbo")
    cmd.Env = append(os.Environ(), "XDG_CONFIG_HOME="+configDir)
    if err := cmd.Run(); err != nil {
        t.Fatalf("set failed: %v", err)
    }

    cmd = exec.Command("./mytool", "config", "get", "model")
    cmd.Env = append(os.Environ(), "XDG_CONFIG_HOME="+configDir)
    output, _ := cmd.Output()

    if strings.TrimSpace(string(output)) != "gpt-4-turbo" {
        t.Errorf("unexpected output: %s", output)
    }
}
```

Run integration tests:

```bash
go test -tags=integration ./...
```

## License

MIT
