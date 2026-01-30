// Package storage provides filesystem operations for configuration persistence.
package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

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

// storage is the concrete implementation of the Storage interface.
type storage struct {
	// configPath is the full path to config.json.
	configPath string

	// lockTimeout is the maximum duration to wait for lock acquisition.
	lockTimeout time.Duration
}

// NewStorage creates a new storage instance for the given config path.
// The lockTimeout specifies how long to wait for file lock acquisition.
func NewStorage(configPath string, lockTimeout time.Duration) Storage {
	return &storage{
		configPath:  configPath,
		lockTimeout: lockTimeout,
	}
}

// Read loads the configuration from disk.
// Returns an empty map if the file doesn't exist (not an error).
// Returns error wrapped with context for malformed JSON or I/O errors.
func (s *storage) Read() (map[string]string, error) {
	data, err := os.ReadFile(s.configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// Missing file is treated as empty config
			return make(map[string]string), nil
		}
		return nil, fmt.Errorf("read config file: %w", err)
	}

	// Empty file is treated as empty config
	if len(data) == 0 {
		return make(map[string]string), nil
	}

	var config map[string]string
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}

	if config == nil {
		config = make(map[string]string)
	}

	return config, nil
}

// Write persists the configuration to disk atomically.
// Creates parent directories if needed.
// Uses temp file + rename for atomic writes.
// Acquires file lock before writing.
func (s *storage) Write(data map[string]string) error {
	// Ensure directory exists
	dir := filepath.Dir(s.configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	// Acquire file lock
	lockPath := s.configPath + ".lock"
	lock, err := newFileLock(lockPath, s.lockTimeout)
	if err != nil {
		return fmt.Errorf("create lock: %w", err)
	}

	if err := lock.Lock(); err != nil {
		return fmt.Errorf("acquire lock: %w", err)
	}
	defer lock.Unlock()

	// Marshal data
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	// Write to temp file first (atomic write pattern)
	tempPath := s.configPath + ".tmp"
	if err := os.WriteFile(tempPath, jsonData, 0644); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}

	// Rename temp file to actual config file (atomic on most filesystems)
	if err := os.Rename(tempPath, s.configPath); err != nil {
		// Clean up temp file on failure
		os.Remove(tempPath)
		return fmt.Errorf("rename config file: %w", err)
	}

	return nil
}
