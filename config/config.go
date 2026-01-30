package config

// KeyDef defines a configuration key and its behavior.
// Each key in a configuration schema is described by a KeyDef that specifies
// its name, default value, validation rules, and display properties.
type KeyDef struct {
	// Name is the key identifier used in get/set operations.
	// Must be non-empty and unique within Config.Keys.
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
	// Example: "MYTOOL_API_KEY"
	EnvVar string

	// Pattern is a regex pattern for validation.
	// If set, values must match this pattern when calling Set().
	// The pattern is compiled once during construction and cached.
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
// This is the primary configuration type passed to NewManager and NewCommand.
type Config struct {
	// AppName determines the storage directory name.
	// Example: "mytool" → ~/.config/mytool/config.json on Linux/macOS
	// Must be non-empty.
	AppName string

	// Keys defines all valid configuration keys.
	// Only defined keys can be get/set. Must contain at least one key.
	Keys []KeyDef

	// ConfigDir overrides the default configuration directory.
	// If empty, uses platform-appropriate default.
	// Can also be set via environment variable: <APPNAME>_CONFIG_DIR
	ConfigDir string
}

// ConfigureConfig configures the configure command.
// This type is passed to NewConfigureCommand to define the interactive
// configuration wizard behavior.
type ConfigureConfig struct {
	// Config is the shared configuration (AppName and Keys).
	// The same Config should be used for both NewCommand and NewConfigureCommand.
	Config Config

	// Keys is the ordered list of key names to prompt for.
	// Must be a subset of Config.Keys names.
	// Internal keys are not allowed in this list.
	Keys []string

	// Description is optional text displayed before the interactive prompts.
	// Separated from prompts by a blank line.
	Description string
}
