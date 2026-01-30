# xprim-config High-Level Design

## Overview

xprim-config is a Go module that provides configuration management capabilities for CLI tools. It offers embeddable Cobra commands (`config` and `configure`) plus a programmatic `Manager` interface, allowing any CLI application to gain consistent, validated configuration handling by importing a single package.

## Module Structure

The module is organized into three distinct layers with clear responsibilities and dependencies:

```
┌─────────────────────────────────────────────────────────────┐
│                      Consumer CLIs                          │
│              (import github.com/prethora/xprim-config)      │
└─────────────────────────┬───────────────────────────────────┘
                          │ imports
                          ▼
┌─────────────────────────────────────────────────────────────┐
│                    Public API Layer                         │
│  ┌─────────────┐  ┌─────────────┐  ┌──────────────────┐    │
│  │   Types     │  │ Constructors│  │    Interfaces    │    │
│  │ Config      │  │ NewManager  │  │    Manager       │    │
│  │ KeyDef      │  │ NewCommand  │  │    Logger        │    │
│  │ Configure-  │  │ NewConfigure│  │                  │    │
│  │   Config    │  │   Command   │  │                  │    │
│  └─────────────┘  └─────────────┘  └──────────────────┘    │
│                          │                                  │
│                   Sentinel Errors                           │
│    ErrKeyNotFound, ErrKeyNotSet, ErrValidationFailed, etc. │
└─────────────────────────┬───────────────────────────────────┘
                          │ uses
                          ▼
┌─────────────────────────────────────────────────────────────┐
│                 CLI Commands Layer                          │
│  ┌─────────────────────┐  ┌─────────────────────────────┐  │
│  │   config command    │  │    configure command        │  │
│  │  - get subcommand   │  │  - interactive wizard       │  │
│  │  - set subcommand   │  │  - prompt handling          │  │
│  │  - delete subcommand│  │  - validation feedback      │  │
│  │  - list subcommand  │  │                             │  │
│  └─────────────────────┘  └─────────────────────────────┘  │
└─────────────────────────┬───────────────────────────────────┘
                          │ uses
                          ▼
┌─────────────────────────────────────────────────────────────┐
│                 Internal Storage Layer                      │
│  ┌─────────────────────┐  ┌─────────────────────────────┐  │
│  │ Directory Resolution│  │    File Operations          │  │
│  │  - XDG handling     │  │  - JSON read/write          │  │
│  │  - Windows APPDATA  │  │  - File locking             │  │
│  │  - ConfigDir override│ │  - Directory creation       │  │
│  └─────────────────────┘  └─────────────────────────────┘  │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │              Value Resolution                        │   │
│  │  explicit → env var → default → not set             │   │
│  └─────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

### Public API Layer

The public API layer defines the contract between xprim-config and its consumers. All exported types, interfaces, constructors, and errors live at this layer.

**Responsibilities:**
- Define configuration schema types (`Config`, `KeyDef`, `ConfigureConfig`)
- Expose the `Manager` interface for programmatic configuration access
- Provide constructor functions that create properly initialized instances
- Define sentinel errors for typed error handling

**Design Rationale:** By exposing only interfaces and constructor functions, the implementation details remain hidden. Consumers depend on stable contracts rather than concrete types, enabling internal refactoring without breaking changes.

### CLI Commands Layer

The CLI commands layer implements Cobra commands that wrap the Manager functionality for interactive terminal use.

**Responsibilities:**
- Implement `config` command with `get`, `set`, `delete`, `list` subcommands
- Implement `configure` command with interactive wizard
- Handle terminal I/O, prompts, and user confirmation flows
- Map operations to appropriate exit codes
- Apply output formatting (masking, JSON, etc.)

**Design Rationale:** CLI logic is separated from core business logic so that the Manager can be used programmatically without any CLI dependencies. The commands are thin wrappers that translate user intent into Manager operations.

### Internal Storage Layer

The internal storage layer handles all persistence and platform-specific concerns. This layer is entirely unexported.

**Responsibilities:**
- Resolve configuration directory paths per platform
- Read and write `config.json` with proper error handling
- Implement file locking for concurrent write safety
- Create directories as needed
- Implement value resolution chain (explicit → env var → default)

**Design Rationale:** Platform differences and filesystem complexities are encapsulated here, keeping the public API clean. The storage layer can be tested independently and potentially swapped for alternative implementations (e.g., in-memory for testing).

## Package Organization

The module uses a **single-package design** where all public API surface is exported from the root `config` package:

```
github.com/prethora/xprim-config/
├── config/           # Main package - all public API here
│   ├── config.go     # Types: Config, KeyDef, ConfigureConfig
│   ├── manager.go    # Manager interface and implementation
│   ├── commands.go   # NewCommand, NewConfigureCommand
│   ├── errors.go     # Sentinel errors
│   └── internal/     # Unexported implementation details
│       ├── storage/  # File operations, directory resolution
│       └── wizard/   # Interactive prompt handling
└── cmd/
    └── xprim-config/ # Test CLI binary
        └── main.go
```

**Rationale for Single Package:**
- Consumers have a single import path: `github.com/prethora/xprim-config/config`
- All related types are in scope together (no cross-package type references)
- Internal implementation details stay truly internal via Go's visibility rules
- Simpler mental model for consumers

## Test CLI Relationship

The `xprim-config` binary in `cmd/xprim-config/` serves as both a test harness and a usage example. It demonstrates that the public API is complete and usable.

**Critical Constraint:** The test CLI must use **only the public API**. It cannot import internal packages or use unexported functionality. This validates that real consumers will have everything they need.

```go
// cmd/xprim-config/main.go
package main

import (
    "github.com/prethora/xprim-config/config"
    "github.com/spf13/cobra"
)

func main() {
    // Uses only exported types and functions
    cfg := config.Config{
        AppName: "xprim",
        Keys: []config.KeyDef{...},
    }

    rootCmd := &cobra.Command{Use: "xprim-config"}
    rootCmd.AddCommand(config.NewCommand(cfg))
    rootCmd.AddCommand(config.NewConfigureCommand(...))
    rootCmd.Execute()
}
```

If the test CLI requires functionality that isn't exposed, that's a signal that the public API is incomplete—not that the CLI should reach into internals.

## Layer Dependencies

Dependencies flow downward only:

1. **Public API Layer** → depends on nothing external (defines contracts)
2. **CLI Commands Layer** → depends on Public API Layer, Cobra
3. **Internal Storage Layer** → depends on standard library only

The Manager implementation (which lives conceptually between Public API and Internal Storage) uses the internal storage layer but exposes only the Manager interface to consumers.

**No Circular Dependencies:** Each layer has a clear purpose and direction of dependency. The internal storage layer never calls back up to CLI or public API layers.

## External Dependencies

### Cobra (github.com/spf13/cobra)

**Version Constraint:** v1.8.x recommended, compatible with v1.6+

**Rationale:** Cobra is the de facto standard for building CLI applications in Go. It powers major tools including kubectl, Hugo, GitHub CLI (gh), and dozens of other production CLIs. Using Cobra provides:

- Hierarchical command structure (command → subcommand)
- Automatic help generation
- Flag parsing with type safety
- Shell completion support
- Consistent UX patterns familiar to users

**Integration Benefit:** Parent CLIs almost certainly already use Cobra. By building on Cobra, xprim-config commands integrate seamlessly into existing command trees without introducing a different CLI paradigm.

### Standard Library Only (Beyond Cobra)

The module deliberately avoids additional external dependencies:

| Functionality | Standard Library Package |
|---------------|-------------------------|
| JSON serialization | `encoding/json` |
| Filesystem operations | `os`, `path/filepath` |
| Pattern validation | `regexp` |
| Concurrency primitives | `sync` |
| Platform detection | `runtime` |
| Error handling | `errors`, `fmt` |

**Rationale:** Minimizing dependencies reduces version conflicts when embedded in parent CLIs, simplifies security auditing, and ensures long-term maintainability.

## Initialization and Validation

The module follows a **fail-fast** philosophy: configuration errors are caught at construction time rather than surfacing unexpectedly during runtime operations.

### Construction-Time Validation

When `NewManager`, `NewCommand`, or `NewConfigureCommand` is called, the following validations occur immediately:

**Config Validation:**
- `AppName` must be non-empty
- `Keys` must contain at least one key definition
- Key names must be unique (no duplicates)
- Key names must be non-empty

**KeyDef.Pattern Validation:**
- If `Pattern` is specified, it is compiled immediately using `regexp.Compile`
- Invalid regex patterns cause `ErrInvalidPattern` to be returned
- The compiled regex is cached for runtime use (not recompiled on each validation)

**ConfigureConfig Validation (for NewConfigureCommand):**
- All key names in `ConfigureConfig.Keys` must exist in `Config.Keys`
- No key in `ConfigureConfig.Keys` may be marked as `Internal`
- Violation returns `ErrInternalKeyInConfigure`

### Error Timing

| Error | When Returned |
|-------|---------------|
| `ErrInvalidPattern` | Construction time (NewManager/NewCommand) |
| `ErrInternalKeyInConfigure` | Construction time (NewConfigureCommand) |
| `ErrKeyNotFound` | Runtime (Get/Set/Delete with undefined key) |
| `ErrKeyNotSet` | Runtime (Get when no value resolves) |
| `ErrValidationFailed` | Runtime (Set with invalid value) |
| `ErrStorageError` | Runtime (filesystem operations fail) |

### Initialization Sequence

```
NewManager(cfg) / NewCommand(cfg)
    │
    ├─► Validate AppName non-empty
    ├─► Validate Keys non-empty
    ├─► Check for duplicate key names
    │
    └─► For each KeyDef:
            ├─► Validate Name non-empty
            ├─► If Pattern set: compile regex
            │       └─► Invalid? Return ErrInvalidPattern
            └─► Cache compiled regex for runtime

NewConfigureCommand(cfg)
    │
    ├─► All validations from NewManager
    │
    └─► For each key in ConfigureConfig.Keys:
            ├─► Verify key exists in Config.Keys
            └─► Verify key is not Internal
                    └─► Internal? Return ErrInternalKeyInConfigure
```

### Rationale for Fail-Fast

Construction-time validation ensures:

1. **Immediate feedback** - Developers discover configuration mistakes during initialization, not in production
2. **Predictable runtime** - Once constructed, Manager/Commands won't fail due to malformed configuration
3. **Clear error attribution** - Errors at construction clearly indicate setup problems vs operational issues
4. **No silent failures** - Invalid patterns or internal key misuse cannot slip through

## Manager Behavior

The Manager interface is the primary programmatic API for configuration access. This section defines its lifecycle, resolution logic, and concurrency guarantees.

### Manager Lifecycle

**Creation:**
- `NewManager(cfg)` validates configuration and returns a ready-to-use Manager
- No filesystem I/O occurs during construction (lazy initialization)
- The config directory path is resolved but not accessed until first read/write

**Usage:**
- Manager does not hold open file handles
- Each operation (Get/Set/Delete) opens, operates, and closes the config file
- This design allows the config file to be edited externally between operations

**Disposal:**
- Manager instances require no explicit cleanup (no `Close()` method)
- Simply discard the Manager when done; no resources leak
- The underlying storage layer uses no persistent connections or goroutines

**Multiple Instances:**
- Multiple Manager instances for the same AppName can coexist safely
- They operate on the same config file and coordinate via file locking
- This supports scenarios where different parts of an application create their own Manager

### Value Resolution Chain

When `Manager.Get(key)` is called, values are resolved in strict priority order:

```
┌─────────────────────────────────────────────────────────────┐
│                    Get(key) called                          │
└─────────────────────────┬───────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────┐
│  Step 1: Check config.json for explicit value               │
│          Key exists in file? ──────────────────► Return it  │
└─────────────────────────┬───────────────────────────────────┘
                          │ not found
                          ▼
┌─────────────────────────────────────────────────────────────┐
│  Step 2: Check environment variable (if EnvVar defined)     │
│          os.Getenv(EnvVar) non-empty? ─────────► Return it  │
└─────────────────────────┬───────────────────────────────────┘
                          │ not set or EnvVar undefined
                          ▼
┌─────────────────────────────────────────────────────────────┐
│  Step 3: Use Default value (if defined)                     │
│          KeyDef.Default non-empty? ────────────► Return it  │
└─────────────────────────┬───────────────────────────────────┘
                          │ no default
                          ▼
┌─────────────────────────────────────────────────────────────┐
│  Step 4: Return ErrKeyNotSet                                │
│          No value could be resolved for this key            │
└─────────────────────────────────────────────────────────────┘
```

**File Reading Strategy:**
- Get() reads from disk on every call (no in-memory caching)
- This ensures external edits to config.json are immediately visible
- Trade-off: Slight I/O overhead vs always-current values
- For performance-critical paths, consumers can cache values themselves

**Environment Variable Behavior:**
- Environment variables are checked on every Get() call
- Changes to environment variables are reflected immediately
- Empty string in environment is treated as "not set" (falls through to default)

### IsSet Behavior

`Manager.IsSet(key)` answers a specific question: "Is this key explicitly configured in config.json?"

| Scenario | IsSet Returns | Get Returns |
|----------|---------------|-------------|
| Value in config.json | `true` | The explicit value |
| No explicit value, env var set | `false` | Env var value |
| No explicit value, using default | `false` | Default value |
| No value resolvable | `false` | `ErrKeyNotSet` |

**Use Cases:**
- Distinguish user-configured values from fallbacks
- Implement "show only configured keys" in list command
- Determine if a value should be persisted or can be derived

**Important:** IsSet reads from disk to check config.json. It does not check environment variables or defaults—those are resolution fallbacks, not explicit configuration.

### Thread Safety

The Manager is fully thread-safe. All exported methods can be called concurrently from multiple goroutines.

**Guarantees:**

| Guarantee | Description |
|-----------|-------------|
| Concurrent reads | Multiple Get/IsSet calls execute safely in parallel |
| Concurrent writes | Multiple Set/Delete calls are serialized via locking |
| Read-after-write | A Get immediately after Set observes the new value |
| No data races | Internal state is protected; no race conditions possible |

**Implementation Strategy:**

The thread-safety model uses two layers of protection:

1. **In-memory mutex** - Protects Manager's internal state (key definitions, compiled regexes)
2. **File locking** - Protects config.json from concurrent writes across processes

```
Goroutine A: Set("key", "value1")     Goroutine B: Set("key", "value2")
         │                                     │
         ▼                                     ▼
    Acquire mutex                         Acquire mutex
         │                                     │ (blocked)
    Acquire file lock                          │
         │                                     │
    Read → Modify → Write                      │
         │                                     │
    Release file lock                          │
         │                                     │
    Release mutex ◄────────────────────────────┘
         │                                     │
         ▼                                     ▼
      Returns                            Acquire file lock
                                               │
                                         Read → Modify → Write
                                               │
                                         Release file lock
                                               │
                                         Release mutex
                                               │
                                               ▼
                                            Returns
```

**Cross-Process Safety:**
- File locking ensures multiple processes using the same config file don't corrupt it
- On Unix: `flock()` or `fcntl()` advisory locking
- On Windows: `LockFileEx()` mandatory locking

## Storage Layer Design

The storage layer handles all filesystem interactions and platform-specific directory resolution. This section defines how configuration is persisted across platforms.

### Cross-Platform Directory Resolution

The configuration directory is determined based on the operating system:

| Platform | Directory Path | Example (AppName: "mytool") |
|----------|---------------|----------------------------|
| Linux | `$XDG_CONFIG_HOME/<appname>/` or `~/.config/<appname>/` | `~/.config/mytool/` |
| macOS | `~/.config/<appname>/` | `~/.config/mytool/` |
| Windows | `%APPDATA%\<appname>\` | `C:\Users\Me\AppData\Roaming\mytool\` |

**Linux - XDG Base Directory Specification:**
- Check `$XDG_CONFIG_HOME` first; if set, use `$XDG_CONFIG_HOME/<appname>/`
- If `$XDG_CONFIG_HOME` is unset or empty, fall back to `~/.config/<appname>/`
- This follows the XDG Base Directory Specification that most Linux applications respect

**macOS - Simplified Path:**
- Use `~/.config/<appname>/` rather than the macOS-native `~/Library/Application Support/<appname>/`
- Rationale:
  - Consistency with Linux reduces cross-platform complexity
  - `~/.config/` is visible and accessible (no hidden Library folder navigation)
  - CLI tools commonly use dotfile conventions; `~/Library/` feels more suited to GUI apps
  - Developers working on both Linux and macOS benefit from identical paths

**Windows - Standard Location:**
- Use `%APPDATA%` (typically `C:\Users\<username>\AppData\Roaming\`)
- This is the standard location for user-specific application data on Windows
- Roaming profile support means config follows users in enterprise environments

### ConfigDir Override

Consumers can override the default directory resolution through two mechanisms:

**1. Programmatic Override (Highest Priority):**
```
Config{
    AppName:   "mytool",
    ConfigDir: "/custom/path/to/config",
    Keys:      [...],
}
```
When `Config.ConfigDir` is set, it is used directly without any platform-specific resolution.

**2. Environment Variable Override (Medium Priority):**
```
MYTOOL_CONFIG_DIR=/custom/path/to/config mytool config get api_key
```
The environment variable is named `<APPNAME>_CONFIG_DIR` where `<APPNAME>` is the uppercase form of `Config.AppName`.

**Resolution Priority:**
```
┌─────────────────────────────────────────────────────────────┐
│  1. Config.ConfigDir (if non-empty)                         │
│         ↓ empty                                             │
│  2. <APPNAME>_CONFIG_DIR env var (if set)                   │
│         ↓ not set                                           │
│  3. Platform-specific default (XDG / ~/.config / %APPDATA%) │
└─────────────────────────────────────────────────────────────┘
```

**Use Cases for Override:**
- Testing: Point to temporary directories for isolated tests
- Development: Use a separate config directory for dev vs production
- Multi-instance: Run multiple instances with different configurations
- Containerization: Mount config from external volumes

### File Operations

**Configuration File:**
- The configuration is stored in `config.json` within the resolved directory
- Full path example: `~/.config/mytool/config.json`

**Lazy Directory/File Creation:**
- Directory and file are NOT created at Manager construction time
- Creation occurs on first write operation (Set)
- Parent directories are created recursively as needed (like `mkdir -p`)
- Read operations on missing file/directory return empty config (not an error)

**File Content:**
```json
{
  "api_key": "sk-abc123...",
  "model": "gpt-4-turbo"
}
```
- All values stored as strings (matching KeyDef semantics)
- Only explicitly set keys are stored
- Keys with no explicit value (using env var or default) are not written

**Missing File Handling:**
- If `config.json` doesn't exist, treat as empty configuration
- Get() falls through to env var → default → ErrKeyNotSet
- IsSet() returns false for all keys
- This is NOT an error condition

**Malformed JSON Handling:**
- If `config.json` exists but contains invalid JSON, return `ErrStorageError`
- Do NOT silently reset or overwrite corrupted files
- User must manually fix or delete the corrupted file
- Rationale: Silent data loss is worse than a clear error

**Empty File Handling:**
- Empty file is treated as empty JSON object `{}`
- Equivalent to missing file behavior

### File Locking Strategy

File locking prevents corruption when multiple processes or goroutines access the same config file.

**Locking Approach:**
- Lock the entire file (not record-level locking)
- Lock is acquired before read-modify-write cycle
- Lock is released immediately after write completes
- No locks held between separate operations

**Platform Implementation:**

| Platform | Mechanism | Type |
|----------|-----------|------|
| Linux | `flock()` or `fcntl()` | Advisory |
| macOS | `flock()` | Advisory |
| Windows | `LockFileEx()` | Mandatory |

**Advisory vs Mandatory:**
- Unix advisory locks only work if all processes cooperate by requesting locks
- Other programs (text editors, scripts) may edit the file without locking
- This is acceptable for configuration files—users editing config manually is a valid use case
- Windows mandatory locks prevent all access, providing stronger guarantees

**Lock Scope and Duration:**
```
Set("key", "value")
    │
    ├─► Acquire file lock
    │       │
    │       ├─► Read current config.json
    │       ├─► Modify in memory
    │       ├─► Write updated config.json
    │       │
    │       └─► Release file lock
    │
    └─► Return success/error
```

**Timeout Behavior:**
- Lock acquisition has a reasonable timeout (e.g., 5 seconds)
- If lock cannot be acquired within timeout, return `ErrStorageError`
- This prevents indefinite hangs if another process holds the lock

**Deadlock Prevention:**
- Single lock per operation (no nested locks)
- Lock order is consistent (always file lock, never multiple files)
- Locks are held for minimal duration

## Error Handling

The module uses typed sentinel errors with contextual wrapping, enabling consumers to handle errors programmatically while preserving diagnostic information.

### Error Taxonomy

| Error | When Returned | Category |
|-------|---------------|----------|
| `ErrKeyNotFound` | Key name not defined in Config.Keys | Usage error |
| `ErrKeyNotSet` | No value resolved (no explicit, no env var, no default) | Expected condition |
| `ErrValidationFailed` | Value failed Pattern regex or Validate function | Input error |
| `ErrStorageError` | Filesystem operation failed (read, write, lock) | System error |
| `ErrInvalidPattern` | KeyDef.Pattern is not valid regex | Configuration error |
| `ErrInternalKeyInConfigure` | Internal key included in ConfigureConfig.Keys | Configuration error |

**Error Categories:**

- **Usage errors** (`ErrKeyNotFound`): Programmer mistake—using a key that wasn't defined. Should be caught during development.
- **Expected conditions** (`ErrKeyNotSet`): Normal operation—key exists but has no value. Consumers should handle this gracefully.
- **Input errors** (`ErrValidationFailed`): User provided invalid input. CLI should display helpful message.
- **System errors** (`ErrStorageError`): Environmental problem—disk full, permissions, corruption. May require user intervention.
- **Configuration errors** (`ErrInvalidPattern`, `ErrInternalKeyInConfigure`): Programmer mistake at setup time. Fail fast during construction.

### Error Wrapping Strategy

All errors are wrapped with context using Go's error wrapping (`fmt.Errorf` with `%w`):

```
Original:     ErrValidationFailed
Wrapped:      "config: set 'model': validation failed: must match pattern ^[a-z0-9-]+$"
                                    └─────────────────┬─────────────────────────────┘
                                              Contextual information
```

**Wrapping Principles:**

1. **Preserve sentinel identity**: Wrapped errors satisfy `errors.Is(err, ErrValidationFailed)`
2. **Include operation context**: Which operation failed (get, set, delete)
3. **Include key name**: Which key was involved
4. **Include underlying cause**: Why it failed (pattern, filesystem error, etc.)

**Consumer Error Handling:**

```go
// Check error type with errors.Is()
value, err := mgr.Get("api_key")
if errors.Is(err, config.ErrKeyNotSet) {
    // Handle missing value - prompt user or use fallback logic
}
if errors.Is(err, config.ErrKeyNotFound) {
    // Bug in code - key name typo or missing definition
}

// Extract wrapped error for logging
err := mgr.Set("model", "INVALID")
if errors.Is(err, config.ErrValidationFailed) {
    log.Printf("Validation error: %v", err)
    // Output: "Validation error: config: set 'model': validation failed: must match pattern ^[a-z0-9-]+$"
}
```

### Validation Error Details

Validation errors provide specific information about what failed:

**Pattern Validation Failure:**
- Includes the pattern that the value must match
- Example: `"validation failed: value 'GPT-4' must match pattern ^[a-z0-9-]+$"`

**Custom Validate Function Failure:**
- The error returned by the Validate function is wrapped and preserved
- Consumer can use `errors.Unwrap()` to access the original validation error
- Example: `"validation failed: max_tokens must be a positive integer"`

**Multiple Validation Layers:**
- Pattern is checked first (if defined)
- Custom Validate function is called second (if defined and pattern passed)
- First failure stops validation and returns the error

### Error Messages for CLI

When errors reach the CLI layer, they are formatted for user consumption:

| Error Type | CLI Output Example |
|------------|-------------------|
| `ErrKeyNotFound` | `Error: unknown configuration key 'api_keys' (did you mean 'api_key'?)` |
| `ErrKeyNotSet` | `Error: 'api_key' is not set (set it with 'config set api_key <value>' or via MYTOOL_API_KEY)` |
| `ErrValidationFailed` | `Error: invalid value for 'model': must match pattern ^[a-z0-9-]+$` |
| `ErrStorageError` | `Error: could not read config file: permission denied` |

The CLI layer translates technical errors into actionable user guidance.

## Config Command

The `config` command provides CLI access to configuration management through four subcommands.

### Command Structure

```
<parent-cli> config <subcommand> [arguments] [flags]

Subcommands:
  get <key>           Retrieve a configuration value
  set <key> <value>   Store a configuration value
  delete <key>        Remove an explicitly set value
  list                Show configuration values
```

### Exit Codes

Exit codes enable scripting and automation by signaling specific outcomes:

| Code | Name | Description |
|------|------|-------------|
| 0 | Success | Operation completed successfully |
| 1 | General Error | Unexpected error occurred |
| 2 | Invalid Arguments | Wrong number of arguments or invalid usage |
| 3 | Key Not Found | Specified key is not defined in configuration schema |
| 4 | Key Not Set | Key exists but has no value (no explicit, env var, or default) |
| 5 | Validation Failed | Value does not pass validation rules |
| 6 | Storage Error | Filesystem operation failed |
| 7 | User Cancelled | User declined confirmation prompt |

**Scripting Example:**
```bash
if mytool config get api_key > /dev/null 2>&1; then
    echo "API key is configured"
else
    case $? in
        4) echo "API key not set - run 'mytool configure'" ;;
        3) echo "Bug: api_key is not a valid config key" ;;
        *) echo "Error checking config" ;;
    esac
fi
```

### config get

Retrieves and displays the resolved value for a key.

**Usage:** `config get <key> [--show-sensitive]`

**Behavior:**
- Resolves value using standard priority chain (explicit → env var → default)
- Prints the value to stdout (no label, just the value)
- Sensitive values are masked by default (e.g., `sk-****1234`)

**Flags:**
| Flag | Description |
|------|-------------|
| `--show-sensitive` | Display full value for sensitive keys instead of masked |

**Output Examples:**
```
$ mytool config get model
gpt-4-turbo

$ mytool config get api_key
sk-****5678

$ mytool config get api_key --show-sensitive
sk-proj-abc123...xyz5678
```

**Exit Codes:**
- 0: Value retrieved successfully
- 3: Key not found (not defined in schema)
- 4: Key not set (no value resolved)
- 6: Storage error

### config set

Stores a value for a key in config.json.

**Usage:** `config set <key> <value>`

**Behavior:**
- Validates value against Pattern and Validate function (if defined)
- For Internal keys, displays warning and requires confirmation
- Stores value in config.json on success
- Creates config directory and file if they don't exist

**Internal Key Confirmation:**

When setting an Internal key, user must explicitly confirm:

```
$ mytool config set cache_dir /custom/cache
Warning: 'cache_dir' is an internal configuration value.
This setting is managed automatically by the application.
Only modify it if you know what you're doing.

Set anyway? [y/N]: n
Cancelled.

$ echo $?
7
```

- Default response is N (decline)
- Only `y` or `Y` proceeds with the set
- Any other input (including Enter) declines
- Exit code 7 when user cancels

**Exit Codes:**
- 0: Value set successfully
- 2: Invalid arguments (wrong number of args)
- 3: Key not found
- 5: Validation failed
- 6: Storage error
- 7: User cancelled (declined internal key confirmation)

### config delete

Removes an explicitly set value from config.json.

**Usage:** `config delete <key>`

**Behavior:**
- Removes the key from config.json
- Key falls back to env var or default after deletion
- Does NOT prompt for confirmation (even for Internal keys)
- No-op if key exists in schema but wasn't explicitly set

**Exit Codes:**
- 0: Value deleted successfully (or wasn't set)
- 3: Key not found
- 6: Storage error

### config list

Displays configuration values.

**Usage:** `config list [-a|--all] [--json] [--show-sensitive]`

**Default Behavior (no flags):**
- Shows only explicitly set values (from config.json)
- Sensitive values are masked

**Flags:**

| Flag | Description |
|------|-------------|
| `-a`, `--all` | Show all defined keys with resolved values |
| `--json` | Output in JSON format |
| `--show-sensitive` | Show full values for sensitive keys |

**Output Modes:**

**Default (explicitly set only):**
```
$ mytool config list
api_key = sk-****5678
model = gpt-4-turbo
```

**With --all (all keys with resolution):**
```
$ mytool config list --all
api_key = sk-****5678              (set)
model = gpt-4-turbo                (set)
max_tokens = 1000                  (default)
output_format = json               (default)
debug_level = info                 (env: MYTOOL_DEBUG_LEVEL)
```

**With --json:**
```json
{
  "api_key": {"value": "sk-****5678", "source": "set"},
  "model": {"value": "gpt-4-turbo", "source": "set"}
}
```

**With --all --json:**
```json
{
  "api_key": {"value": "sk-****5678", "source": "set", "sensitive": true},
  "model": {"value": "gpt-4-turbo", "source": "set"},
  "max_tokens": {"value": "1000", "source": "default"},
  "output_format": {"value": "json", "source": "default"},
  "debug_level": {"value": "info", "source": "env"}
}
```

**Source Indicators:**
- `set`: Value explicitly stored in config.json
- `env`: Value from environment variable
- `default`: Value from KeyDef.Default
- `not set`: No value (only shown with --all for keys with no resolution)

**Exit Codes:**
- 0: List displayed successfully
- 6: Storage error

## Configure Command

The `configure` command provides an interactive wizard for initial setup or bulk configuration updates.

### Wizard Flow

```
<parent-cli> configure
```

**Execution Sequence:**

1. **Display description** (if `ConfigureConfig.Description` is set)
   - Show the description text
   - Follow with a blank line before prompts

2. **For each key in `ConfigureConfig.Keys` order:**
   - Display env var note (if applicable)
   - Show prompt with default in brackets
   - Wait for user input
   - Validate input
   - If valid: save immediately and proceed to next key
   - If invalid: show error and re-prompt same key

3. **Completion**
   - All keys prompted successfully
   - Exit code 0

**Example Session:**
```
$ mytool configure
Set up mytool for first use.

(can also be set via MYTOOL_API_KEY)
api_key []: sk-proj-abc123...
model [gpt-4]: gpt-4-turbo
max_tokens [1000]: 2000
output_format [json]:
debug_level [info]: debug

Configuration complete.
```

### Prompt Display Logic

Each prompt displays contextual information to help users understand current state and options.

**Prompt Format:**
```
(can also be set via ENV_VAR_NAME)      ← Only if EnvVar defined
key_name [default_display]: _           ← Cursor waits here
```

**Default Display Logic (what appears in brackets):**

| Priority | Condition | Display |
|----------|-----------|---------|
| 1 | Key has explicit value in config.json | That value (masked if sensitive) |
| 2 | EnvVar defined AND currently set in environment | `use environment variable` |
| 3 | KeyDef.Default is defined | The default value |
| 4 | KeyDef.SuggestedDefault is defined | The suggested default |
| 5 | None of the above | Empty brackets `[]` |

**Examples:**

```
# Key with explicit value (sensitive, masked)
api_key [sk-****5678]:

# Key with env var set (no explicit value)
(can also be set via MYTOOL_API_KEY)
api_key [use environment variable]:

# Key with default
model [gpt-4]:

# Key with suggested default (not a true default)
debug_level [info]:

# Key with no value anywhere
custom_endpoint []:
```

**User Input Behavior:**
- Entering text replaces the current/default value
- Pressing Enter (empty input) accepts the displayed default
- If brackets are empty and user presses Enter, key remains unset

### Incremental Save

The configure wizard saves each value immediately after successful validation, rather than batching all saves at the end.

**Behavior:**
- After each valid input, value is written to config.json
- If wizard is interrupted (Ctrl+C, terminal closed), already-saved values persist
- This is intentional—partial configuration is better than lost progress

**Rationale:**
- Long configuration wizards shouldn't lose all progress on interruption
- Users can resume configuration later; previously set values show as defaults
- Atomic all-or-nothing saves would frustrate users who get interrupted

**Interruption Handling (Ctrl+C):**
- Wizard exits immediately
- Values saved before interruption are preserved
- No "rollback" of partial configuration
- Exit code depends on signal handling (typically non-zero)

### Validation and Re-prompt

Input is validated immediately, and invalid input triggers a re-prompt.

**Validation Sequence:**
1. User enters value and presses Enter
2. If input is empty and default exists, use default value
3. Apply Pattern validation (if defined)
4. Apply Validate function (if defined)
5. If validation passes: save and proceed
6. If validation fails: show error, re-prompt same key

**Re-prompt Behavior:**
```
$ mytool configure
model [gpt-4]: INVALID_MODEL
Error: must match pattern ^[a-z0-9-]+$
model [gpt-4]: gpt-4-turbo
max_tokens [1000]:
```

- Error message is displayed on its own line
- Same prompt is shown again with same default
- User can try again or Ctrl+C to exit
- No limit on retry attempts

### Sensitive Value Masking

Sensitive values are masked throughout the CLI to prevent accidental exposure.

**Masking Format:**
- Show prefix (first 2-3 characters identifying the key type)
- Replace middle with `****`
- Show suffix (last 4 characters for identification)

**Examples:**

| Original Value | Masked Display |
|----------------|----------------|
| `sk-proj-abc123xyz5678` | `sk-****5678` |
| `ghp_xxxxxxxxxxxxxxxxxxxx1234` | `ghp****1234` |
| `short` | `****` (too short to show prefix/suffix) |

**Where Masking Applies:**
- `config get <sensitive-key>` (unless --show-sensitive)
- `config list` output (unless --show-sensitive)
- Configure wizard showing current value in brackets

**Masking Logic:**
- If value length ≤ 8 characters: show only `****`
- Otherwise: show first 2-3 chars + `****` + last 4 chars
- The exact prefix length depends on the value pattern (e.g., `sk-` prefix is kept intact)

## Command Integration

This section describes how xprim-config commands integrate with parent CLI applications.

### Cobra Command Integration

The module provides factory functions that return configured Cobra commands:

```
NewCommand(cfg Config) → *cobra.Command         // Returns "config" command
NewConfigureCommand(cfg ConfigureConfig) → *cobra.Command  // Returns "configure" command
```

**Integration Pattern:**

Parent CLIs add these commands to their command tree:

```go
rootCmd := &cobra.Command{Use: "mytool"}
rootCmd.AddCommand(config.NewCommand(cfg))        // mytool config ...
rootCmd.AddCommand(config.NewConfigureCommand(cfgConfigure))  // mytool configure
```

**Flexibility:**

- **Rename commands**: Parent can wrap or rename commands
  ```go
  settingsCmd := config.NewCommand(cfg)
  settingsCmd.Use = "settings"  // mytool settings get/set/...
  ```

- **Selective inclusion**: Use one command without the other
  ```go
  // Only include config command, not configure
  rootCmd.AddCommand(config.NewCommand(cfg))
  ```

- **Shared configuration**: Both commands should use the same `Config` for consistency
  ```go
  cfg := config.Config{AppName: "mytool", Keys: [...]}
  configCmd := config.NewCommand(cfg)
  configureCmd := config.NewConfigureCommand(config.ConfigureConfig{Config: cfg, ...})
  ```

**Command Independence:**

Each command is self-contained:
- No global state shared between commands
- Each command creates its own Manager internally
- Commands can be added to different parent commands if needed

### ConfigureConfig Validation

The `ConfigureConfig` struct specifies which keys appear in the configure wizard. Validation ensures only appropriate keys are included.

**Validation Rules:**

1. **Keys must exist**: Every key name in `ConfigureConfig.Keys` must be defined in `Config.Keys`
2. **No internal keys**: Keys marked as `Internal: true` cannot appear in `ConfigureConfig.Keys`

**Enforcement:**

```
NewConfigureCommand(cfg ConfigureConfig)
    │
    └─► For each key in cfg.Keys:
            ├─► Key not in Config.Keys? → Return error
            └─► Key is Internal? → Return ErrInternalKeyInConfigure
```

**Rationale:**

Internal keys represent settings managed by the application itself (cache directories, internal state). Exposing them in the user-facing wizard would:
- Confuse users with technical settings they shouldn't modify
- Risk breaking application behavior if users set invalid values
- Violate the principle that internal keys require explicit confirmation via `config set`

**Example:**
```go
cfg := config.Config{
    AppName: "mytool",
    Keys: []config.KeyDef{
        {Name: "api_key"},
        {Name: "model"},
        {Name: "cache_dir", Internal: true},  // Internal key
    },
}

// This will fail with ErrInternalKeyInConfigure:
config.NewConfigureCommand(config.ConfigureConfig{
    Config: cfg,
    Keys: []string{"api_key", "model", "cache_dir"},  // cache_dir is Internal!
})
```

## Observability

The module provides optional logging for debugging configuration operations.

### Logger Interface

A simple logging interface allows consumers to observe internal operations:

```go
type Logger interface {
    Log(level string, message string)
}
```

**Log Levels:**
- `debug`: Detailed internal operations
- `info`: Normal operations (file created, value set)
- `warn`: Potential issues (using fallback, deprecated pattern)
- `error`: Operation failures (logged before returning error)

### WithLogger Option

Logging is opt-in via the `WithLogger` option:

```go
mgr, err := config.NewManager(cfg, config.WithLogger(myLogger))
```

**Default Behavior:**
- No logging (silent operation)
- Operations work identically with or without logger
- Logger is for observability only, not functionality

### What Gets Logged

| Operation | Level | Example Message |
|-----------|-------|-----------------|
| Config file read | debug | `reading config from ~/.config/mytool/config.json` |
| Config file write | debug | `writing config to ~/.config/mytool/config.json` |
| Directory created | info | `created config directory ~/.config/mytool/` |
| Value resolved from env | debug | `key 'api_key' resolved from environment variable MYTOOL_API_KEY` |
| Value resolved from default | debug | `key 'model' using default value 'gpt-4'` |
| Lock acquired | debug | `acquired file lock on config.json` |
| Lock released | debug | `released file lock on config.json` |
| Validation failed | debug | `validation failed for 'model': must match pattern...` |

**Use Cases:**
- Debugging "why isn't my config being read?"
- Verifying which resolution path a value took
- Troubleshooting file permission issues
- Understanding lock contention in concurrent scenarios

## Testing Strategy

This section defines the testing approach for ensuring module correctness across platforms and use cases.

### Test Categories

| Category | Scope | Dependencies | Speed |
|----------|-------|--------------|-------|
| Unit tests | Individual functions, validation logic, resolution chain | None (mocked I/O) | Fast |
| Integration tests | File operations, directory creation, locking | Real filesystem (temp dirs) | Medium |
| End-to-end tests | CLI commands via test binary | Full system | Slower |

### Testing Cross-Platform Directory Resolution

Platform-specific directory resolution is tested without requiring multiple operating systems:

**Approach:**
- Use `Config.ConfigDir` override to point to temporary directories
- Test the resolution *logic* for each platform path pattern
- Mock `runtime.GOOS` or use build tags for platform-specific code paths
- Use environment variable manipulation to test XDG behavior

**Test Scenarios:**

| Scenario | Test Approach |
|----------|---------------|
| Linux with XDG_CONFIG_HOME set | Set env var, verify path includes it |
| Linux without XDG_CONFIG_HOME | Unset env var, verify ~/.config fallback |
| ConfigDir override | Set Config.ConfigDir, verify it takes precedence |
| Environment variable override | Set APPNAME_CONFIG_DIR, verify it takes precedence |

**Key Insight:** Unit tests don't need to run on Windows to test Windows path logic. The path resolution code can be tested by verifying the *algorithm* produces correct paths given mock inputs.

### Testing Interactive Configure Wizard

The configure wizard is tested without requiring a real terminal:

**I/O Abstraction:**
- Commands accept `io.Reader` for stdin and `io.Writer` for stdout
- Tests provide `bytes.Buffer` or `strings.Reader` as mock stdin
- Tests capture output via `bytes.Buffer` for assertions

**Test Patterns:**

```
Test: "accepts valid input and saves"
  Input:  "sk-abc123\ngpt-4\n"
  Assert: Values saved to config, output contains prompts

Test: "re-prompts on invalid input"
  Input:  "INVALID\nvalid-value\n"
  Assert: Error message in output, re-prompt shown, final value saved

Test: "accepts defaults on empty input"
  Input:  "\n\n"
  Assert: Default values used for keys with defaults

Test: "handles interruption gracefully"
  Input:  (close reader after first value)
  Assert: First value saved, no panic, partial config preserved
```

**Testing Validation Re-prompts:**
- Provide input that fails validation, then valid input
- Verify error message appears in output
- Verify re-prompt shows same key
- Verify final saved value is the valid one

### Test CLI as API Validation

The test CLI (`cmd/xprim-config/`) serves dual purpose: example and validation.

**Validation Constraint:**
- Test CLI imports ONLY `github.com/prethora/xprim-config/config`
- No imports from internal packages
- No use of unexported types or functions

**What This Validates:**
- Public API is sufficient for real-world usage
- All necessary types are exported
- Constructor functions return everything needed
- Error types are accessible for proper handling

**If Test CLI Needs More:**
If the test CLI cannot accomplish something without internal access, that indicates an API gap. The response is to expand the public API, not to give the CLI special access.

**Test CLI Coverage:**
- Exercises `NewManager`, `NewCommand`, `NewConfigureCommand`
- Uses all `Manager` interface methods
- Handles all error types
- Demonstrates all flag combinations

### Unit Test Coverage

Key areas requiring thorough unit testing:

**Value Resolution:**
- Explicit value takes priority over env var
- Env var takes priority over default
- Missing value returns ErrKeyNotSet
- Empty env var falls through to default

**Validation:**
- Pattern matching with various regex patterns
- Custom Validate function called after pattern
- Validation errors wrapped correctly
- Empty value handling with defaults

**Error Handling:**
- All sentinel errors returned in correct scenarios
- Error wrapping preserves original error identity
- Wrapped errors contain useful context

### Integration Test Coverage

File-system dependent tests using temporary directories:

**File Operations:**
- Config file created on first write
- Directory created recursively
- Existing file read correctly
- Malformed JSON returns error
- Missing file treated as empty

**Concurrency:**
- Multiple goroutines can read simultaneously
- Concurrent writes don't corrupt file
- Lock timeout works correctly

### End-to-End Test Coverage

Full CLI testing via the test binary:

**Command Behavior:**
- Each subcommand with valid arguments
- Error cases return correct exit codes
- Output format matches specification
- Flags modify behavior as documented

**Interactive Testing:**
- Configure wizard with scripted input
- Sensitive value masking in output
- Internal key confirmation prompt

## Build Process

The module is designed for simple, portable builds across all target platforms.

### Build Requirements

| Requirement | Specification |
|-------------|---------------|
| Go version | 1.21 or later |
| CGO | Not required (pure Go) |
| External dependencies | None (Cobra + standard library) |
| System libraries | None |

**Pure Go Advantage:**
- No C compiler needed for cross-compilation
- Single static binary output
- No runtime library dependencies
- Simplified CI/CD pipelines

### Target Platforms

| Platform | Architecture | GOOS/GOARCH |
|----------|--------------|-------------|
| macOS | Apple Silicon | `darwin/arm64` |
| macOS | Intel | `darwin/amd64` |
| Linux | x86-64 | `linux/amd64` |
| Linux | ARM64 | `linux/arm64` |
| Windows | x86-64 | `windows/amd64` |

### Cross-Compilation

Build for any platform from any host:

```bash
# Build for Linux from macOS
GOOS=linux GOARCH=amd64 go build -o myapp-linux ./cmd/myapp

# Build for Windows from Linux
GOOS=windows GOARCH=amd64 go build -o myapp.exe ./cmd/myapp

# Build for all targets
for os in darwin linux windows; do
    for arch in amd64 arm64; do
        GOOS=$os GOARCH=$arch go build -o "myapp-$os-$arch" ./cmd/myapp
    done
done
```

### CI/CD Considerations

**Environment Requirements:**
- Go 1.21+ installed
- No additional setup needed
- Tests run on any platform (use `t.TempDir()` for isolation)

**Recommended CI Steps:**
1. `go mod download` - Fetch dependencies
2. `go vet ./...` - Static analysis
3. `go test ./...` - Run all tests
4. `go build ./...` - Verify compilation
5. Cross-compile for release targets

**Test Isolation:**
- All tests use temporary directories via `Config.ConfigDir`
- No global state pollution
- Tests can run in parallel (`t.Parallel()`)
- No network access required

### Module Versioning

The module follows Go module versioning:

- Semantic versioning (vX.Y.Z)
- Import path: `github.com/prethora/xprim-config/config`
- Consumers specify version in `go.mod`: `require github.com/prethora/xprim-config v1.0.0`

## Edge Cases

This section consolidates handling of edge cases and error conditions.

### File System Edge Cases

| Scenario | Behavior |
|----------|----------|
| Config file doesn't exist | Treat as empty config `{}`; not an error for reads |
| Config directory doesn't exist | Create on first write (recursive mkdir) |
| Config file is empty | Treat as empty config `{}` |
| Config file contains invalid JSON | Return `ErrStorageError`; do not auto-repair |
| Config file is valid JSON but wrong type | Return `ErrStorageError` (expected object, got array/string) |
| Permission denied (read) | Return `ErrStorageError` with context |
| Permission denied (write) | Return `ErrStorageError` with context |
| Disk full | Return `ErrStorageError` with context |
| File locked by another process | Wait up to timeout, then return `ErrStorageError` |

### Concurrency Edge Cases

| Scenario | Behavior |
|----------|----------|
| Two goroutines call Set() simultaneously | Serialized via mutex; both succeed |
| Two processes call Set() simultaneously | Serialized via file lock; both succeed |
| Get() during Set() | Get sees either old or new value (atomic at file level) |
| Lock acquisition timeout | Return `ErrStorageError` after ~5 seconds |
| Process crashes while holding lock | Advisory lock released by OS; other processes can proceed |

### Input Edge Cases

| Scenario | Behavior |
|----------|----------|
| Empty string as key name | Rejected at construction time |
| Duplicate key names in Config.Keys | Rejected at construction time |
| Empty value for Set() | Valid; stores empty string |
| Empty value in configure (with default) | Uses the default value |
| Empty value in configure (no default) | Key remains unset |
| Value matching pattern but failing Validate | `ErrValidationFailed` from Validate function |
| Very long value | No artificial limit; stored as-is |

### Environment Edge Cases

| Scenario | Behavior |
|----------|----------|
| EnvVar set to empty string | Treated as "not set"; falls through to default |
| EnvVar contains invalid value | Returned as-is by Get(); validation only on Set() |
| XDG_CONFIG_HOME set to relative path | Used as-is (may cause issues; user responsibility) |
| Home directory unavailable | Error resolving path; return `ErrStorageError` |

### Design Philosophy

**Fail Loud, Not Silent:**
- Malformed JSON is an error, not auto-fixed
- Permission problems surface immediately
- Invalid patterns fail at construction

**Graceful Degradation Where Safe:**
- Missing file = empty config (reasonable default)
- Empty file = empty config (reasonable default)
- Missing env var = fall through to next resolution step

**User Data is Sacred:**
- Never auto-delete or auto-repair config files
- User must explicitly fix corrupted files
- Partial writes use temp file + rename for atomicity
