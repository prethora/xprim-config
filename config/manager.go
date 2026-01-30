package config

import (
	"fmt"
	"os"
	"regexp"
	"sync"

	"github.com/prethora/xprim-config/config/internal/storage"
)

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

// Logger interface for diagnostic output.
// Logging is opt-in via the WithLogger option.
type Logger interface {
	// Log writes a diagnostic message at the specified level.
	// Levels: "debug", "info", "warn", "error"
	Log(level string, message string)
}

// ManagerOption configures a Manager.
type ManagerOption func(*managerConfig)

// WithLogger sets a logger for diagnostic output.
// If not set, the Manager operates silently.
func WithLogger(logger Logger) ManagerOption {
	return func(mc *managerConfig) {
		mc.logger = logger
	}
}

// managerConfig holds options passed via ManagerOption.
type managerConfig struct {
	logger Logger
}

// keyEntry is an internal helper that pairs a key definition with its compiled regex.
type keyEntry struct {
	def             KeyDef
	compiledPattern *regexp.Regexp
}

// manager is the concrete implementation of the Manager interface.
type manager struct {
	cfg       Config
	keys      map[string]*keyEntry
	mu        sync.RWMutex
	logger    Logger
	configDir string
	store     storage.Storage
}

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
func NewManager(cfg Config, opts ...ManagerOption) (Manager, error) {
	// Apply options
	mc := &managerConfig{}
	for _, opt := range opts {
		opt(mc)
	}

	// Validate AppName
	if cfg.AppName == "" {
		return nil, fmt.Errorf("%w: AppName is required", ErrInvalidConfig)
	}

	// Validate Keys
	if len(cfg.Keys) == 0 {
		return nil, fmt.Errorf("%w: at least one key is required", ErrInvalidConfig)
	}

	// Build keys map and validate
	keys := make(map[string]*keyEntry, len(cfg.Keys))
	for _, kd := range cfg.Keys {
		// Validate key name
		if kd.Name == "" {
			return nil, fmt.Errorf("%w: key name cannot be empty", ErrInvalidConfig)
		}

		// Check for duplicates
		if _, exists := keys[kd.Name]; exists {
			return nil, fmt.Errorf("%w: duplicate key name %q", ErrInvalidConfig, kd.Name)
		}

		// Compile pattern if present
		var compiled *regexp.Regexp
		if kd.Pattern != "" {
			var err error
			compiled, err = regexp.Compile(kd.Pattern)
			if err != nil {
				return nil, fmt.Errorf("%w: key %q has invalid pattern %q: %v", ErrInvalidPattern, kd.Name, kd.Pattern, err)
			}
		}

		keys[kd.Name] = &keyEntry{
			def:             kd,
			compiledPattern: compiled,
		}
	}

	// Resolve config directory
	configDir, err := storage.ResolveConfigDir(cfg.AppName, cfg.ConfigDir)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrStorageError, err)
	}

	// Create storage
	configPath := storage.ConfigPath(configDir)
	store := storage.NewStorage(configPath, LockTimeout)

	return &manager{
		cfg:       cfg,
		keys:      keys,
		logger:    mc.logger,
		configDir: configDir,
		store:     store,
	}, nil
}

// Get returns the resolved value for a key.
func (m *manager) Get(key string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	entry, err := m.findKey(key)
	if err != nil {
		return "", err
	}

	value, found := m.resolveValue(entry)
	if !found {
		return "", fmt.Errorf("%w: key %q has no value", ErrKeyNotSet, key)
	}

	m.log("debug", fmt.Sprintf("get %q = %q", key, value))
	return value, nil
}

// IsSet returns true if the key has an explicitly set value in config.json.
func (m *manager) IsSet(key string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	_, err := m.findKey(key)
	if err != nil {
		return false, err
	}

	// Read from storage
	data, err := m.store.Read()
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrStorageError, err)
	}

	_, isSet := data[key]
	return isSet, nil
}

// Set stores a value for a key in config.json.
func (m *manager) Set(key, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	entry, err := m.findKey(key)
	if err != nil {
		return err
	}

	// Validate value
	if err := m.validateValue(entry, value); err != nil {
		return err
	}

	// Read current data
	data, err := m.store.Read()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrStorageError, err)
	}

	// Update and write
	data[key] = value
	if err := m.store.Write(data); err != nil {
		return fmt.Errorf("%w: %v", ErrStorageError, err)
	}

	m.log("info", fmt.Sprintf("set %q = %q", key, value))
	return nil
}

// Delete removes an explicitly set value from config.json.
func (m *manager) Delete(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	_, err := m.findKey(key)
	if err != nil {
		return err
	}

	// Read current data
	data, err := m.store.Read()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrStorageError, err)
	}

	// Check if key was set
	if _, exists := data[key]; !exists {
		return fmt.Errorf("%w: key %q was not explicitly set", ErrKeyNotSet, key)
	}

	// Delete and write
	delete(data, key)
	if err := m.store.Write(data); err != nil {
		return fmt.Errorf("%w: %v", ErrStorageError, err)
	}

	m.log("info", fmt.Sprintf("deleted %q", key))
	return nil
}

// findKey returns the key entry for the given name, or ErrKeyNotFound if not defined.
func (m *manager) findKey(name string) (*keyEntry, error) {
	entry, exists := m.keys[name]
	if !exists {
		return nil, fmt.Errorf("%w: %q is not a defined key", ErrKeyNotFound, name)
	}
	return entry, nil
}

// resolveValue implements the value resolution chain.
// Returns the resolved value and true if found, or empty string and false if not set.
func (m *manager) resolveValue(entry *keyEntry) (string, bool) {
	// Step 1: Check storage for explicit value
	data, err := m.store.Read()
	if err == nil {
		if value, exists := data[entry.def.Name]; exists {
			m.log("debug", fmt.Sprintf("key %q resolved from storage", entry.def.Name))
			return value, true
		}
	}

	// Step 2: Check environment variable
	if entry.def.EnvVar != "" {
		if value := os.Getenv(entry.def.EnvVar); value != "" {
			m.log("debug", fmt.Sprintf("key %q resolved from env var %s", entry.def.Name, entry.def.EnvVar))
			return value, true
		}
	}

	// Step 3: Use default value
	if entry.def.Default != "" {
		m.log("debug", fmt.Sprintf("key %q using default value", entry.def.Name))
		return entry.def.Default, true
	}

	// Step 4: Not set
	return "", false
}

// validateValue runs pattern and custom validation on the given value.
func (m *manager) validateValue(entry *keyEntry, value string) error {
	// Pattern validation first
	if entry.compiledPattern != nil {
		if !entry.compiledPattern.MatchString(value) {
			return fmt.Errorf("%w: value %q must match pattern %s", ErrValidationFailed, value, entry.def.Pattern)
		}
	}

	// Custom validation function
	if entry.def.Validate != nil {
		if err := entry.def.Validate(value); err != nil {
			return fmt.Errorf("%w: %v", ErrValidationFailed, err)
		}
	}

	return nil
}

// log writes a message if a logger is configured.
func (m *manager) log(level, message string) {
	if m.logger != nil {
		m.logger.Log(level, message)
	}
}
