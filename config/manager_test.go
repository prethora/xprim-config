package config

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestNewManager_ValidConfig(t *testing.T) {
	tempDir := t.TempDir()

	cfg := Config{
		AppName:   "testapp",
		ConfigDir: tempDir,
		Keys: []KeyDef{
			{Name: "key1"},
			{Name: "key2", Default: "default2"},
		},
	}

	mgr, err := NewManager(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mgr == nil {
		t.Fatal("manager should not be nil")
	}
}

func TestNewManager_EmptyAppName(t *testing.T) {
	cfg := Config{
		AppName: "",
		Keys:    []KeyDef{{Name: "key1"}},
	}

	_, err := NewManager(cfg)
	if err == nil {
		t.Fatal("expected error for empty AppName")
	}
	if !errors.Is(err, ErrInvalidConfig) {
		t.Errorf("expected ErrInvalidConfig, got %v", err)
	}
}

func TestNewManager_EmptyKeys(t *testing.T) {
	cfg := Config{
		AppName: "testapp",
		Keys:    []KeyDef{},
	}

	_, err := NewManager(cfg)
	if err == nil {
		t.Fatal("expected error for empty Keys")
	}
	if !errors.Is(err, ErrInvalidConfig) {
		t.Errorf("expected ErrInvalidConfig, got %v", err)
	}
}

func TestNewManager_EmptyKeyName(t *testing.T) {
	cfg := Config{
		AppName: "testapp",
		Keys:    []KeyDef{{Name: ""}},
	}

	_, err := NewManager(cfg)
	if err == nil {
		t.Fatal("expected error for empty key name")
	}
	if !errors.Is(err, ErrInvalidConfig) {
		t.Errorf("expected ErrInvalidConfig, got %v", err)
	}
}

func TestNewManager_DuplicateKeyName(t *testing.T) {
	cfg := Config{
		AppName: "testapp",
		Keys: []KeyDef{
			{Name: "key1"},
			{Name: "key1"},
		},
	}

	_, err := NewManager(cfg)
	if err == nil {
		t.Fatal("expected error for duplicate key name")
	}
	if !errors.Is(err, ErrInvalidConfig) {
		t.Errorf("expected ErrInvalidConfig, got %v", err)
	}
}

func TestNewManager_InvalidPattern(t *testing.T) {
	tempDir := t.TempDir()

	cfg := Config{
		AppName:   "testapp",
		ConfigDir: tempDir,
		Keys: []KeyDef{
			{Name: "key1", Pattern: "[invalid"},
		},
	}

	_, err := NewManager(cfg)
	if err == nil {
		t.Fatal("expected error for invalid pattern")
	}
	if !errors.Is(err, ErrInvalidPattern) {
		t.Errorf("expected ErrInvalidPattern, got %v", err)
	}
}

func TestManager_GetKeyNotFound(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	_, err := mgr.Get("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent key")
	}
	if !errors.Is(err, ErrKeyNotFound) {
		t.Errorf("expected ErrKeyNotFound, got %v", err)
	}
}

func TestManager_GetDefault(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	value, err := mgr.Get("with_default")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if value != "default_value" {
		t.Errorf("got %q, want %q", value, "default_value")
	}
}

func TestManager_GetNotSet(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	_, err := mgr.Get("no_default")
	if err == nil {
		t.Fatal("expected error for unset key without default")
	}
	if !errors.Is(err, ErrKeyNotSet) {
		t.Errorf("expected ErrKeyNotSet, got %v", err)
	}
}

func TestManager_GetFromEnvVar(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	// Set env var
	os.Setenv("TEST_ENV_VAR", "env_value")
	defer os.Unsetenv("TEST_ENV_VAR")

	value, err := mgr.Get("with_env")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if value != "env_value" {
		t.Errorf("got %q, want %q", value, "env_value")
	}
}

func TestManager_GetExplicitOverridesEnvVar(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	// Set env var
	os.Setenv("TEST_ENV_VAR", "env_value")
	defer os.Unsetenv("TEST_ENV_VAR")

	// Set explicit value
	if err := mgr.Set("with_env", "explicit_value"); err != nil {
		t.Fatalf("Set error: %v", err)
	}

	value, err := mgr.Get("with_env")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if value != "explicit_value" {
		t.Errorf("got %q, want %q", value, "explicit_value")
	}
}

func TestManager_SetAndGet(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	if err := mgr.Set("no_default", "my_value"); err != nil {
		t.Fatalf("Set error: %v", err)
	}

	value, err := mgr.Get("no_default")
	if err != nil {
		t.Fatalf("Get error: %v", err)
	}
	if value != "my_value" {
		t.Errorf("got %q, want %q", value, "my_value")
	}
}

func TestManager_SetKeyNotFound(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	err := mgr.Set("nonexistent", "value")
	if err == nil {
		t.Fatal("expected error for nonexistent key")
	}
	if !errors.Is(err, ErrKeyNotFound) {
		t.Errorf("expected ErrKeyNotFound, got %v", err)
	}
}

func TestManager_SetValidationPattern(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	// Valid value
	if err := mgr.Set("with_pattern", "valid123"); err != nil {
		t.Fatalf("unexpected error for valid value: %v", err)
	}

	// Invalid value
	err := mgr.Set("with_pattern", "INVALID!")
	if err == nil {
		t.Fatal("expected error for invalid pattern")
	}
	if !errors.Is(err, ErrValidationFailed) {
		t.Errorf("expected ErrValidationFailed, got %v", err)
	}
}

func TestManager_SetValidationFunction(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	// Valid value
	if err := mgr.Set("with_validate", "good"); err != nil {
		t.Fatalf("unexpected error for valid value: %v", err)
	}

	// Invalid value
	err := mgr.Set("with_validate", "bad")
	if err == nil {
		t.Fatal("expected error for validation failure")
	}
	if !errors.Is(err, ErrValidationFailed) {
		t.Errorf("expected ErrValidationFailed, got %v", err)
	}
}

func TestManager_IsSet(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	// Not set initially
	isSet, err := mgr.IsSet("no_default")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if isSet {
		t.Error("expected IsSet to return false for unset key")
	}

	// Set it
	if err := mgr.Set("no_default", "value"); err != nil {
		t.Fatalf("Set error: %v", err)
	}

	// Now it's set
	isSet, err = mgr.IsSet("no_default")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isSet {
		t.Error("expected IsSet to return true after Set")
	}
}

func TestManager_IsSetWithEnvVar(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	// Set env var but not explicit value
	os.Setenv("TEST_ENV_VAR", "env_value")
	defer os.Unsetenv("TEST_ENV_VAR")

	// IsSet should return false (env var doesn't count as "set")
	isSet, err := mgr.IsSet("with_env")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if isSet {
		t.Error("expected IsSet to return false when only env var is set")
	}
}

func TestManager_Delete(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	// Set a value
	if err := mgr.Set("no_default", "value"); err != nil {
		t.Fatalf("Set error: %v", err)
	}

	// Delete it
	if err := mgr.Delete("no_default"); err != nil {
		t.Fatalf("Delete error: %v", err)
	}

	// Now it should not be set
	isSet, _ := mgr.IsSet("no_default")
	if isSet {
		t.Error("expected IsSet to return false after Delete")
	}
}

func TestManager_DeleteNotSet(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	err := mgr.Delete("no_default")
	if err == nil {
		t.Fatal("expected error when deleting unset key")
	}
	if !errors.Is(err, ErrKeyNotSet) {
		t.Errorf("expected ErrKeyNotSet, got %v", err)
	}
}

func TestManager_DeleteKeyNotFound(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	err := mgr.Delete("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent key")
	}
	if !errors.Is(err, ErrKeyNotFound) {
		t.Errorf("expected ErrKeyNotFound, got %v", err)
	}
}

func TestManager_DeleteFallsBackToDefault(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	// Set explicit value
	if err := mgr.Set("with_default", "explicit"); err != nil {
		t.Fatalf("Set error: %v", err)
	}

	// Verify explicit value
	value, _ := mgr.Get("with_default")
	if value != "explicit" {
		t.Errorf("expected explicit value, got %q", value)
	}

	// Delete
	if err := mgr.Delete("with_default"); err != nil {
		t.Fatalf("Delete error: %v", err)
	}

	// Should fall back to default
	value, err := mgr.Get("with_default")
	if err != nil {
		t.Fatalf("Get error: %v", err)
	}
	if value != "default_value" {
		t.Errorf("expected default value after delete, got %q", value)
	}
}

func TestManager_ThreadSafety(t *testing.T) {
	tempDir := t.TempDir()
	mgr := createTestManager(t, tempDir)

	var wg sync.WaitGroup
	iterations := 100

	// Concurrent writes
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			mgr.Set("no_default", "value")
		}(i)
	}

	// Concurrent reads
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mgr.Get("with_default")
		}()
	}

	wg.Wait()

	// Verify no corruption - should be able to read
	_, err := mgr.Get("with_default")
	if err != nil {
		t.Errorf("unexpected error after concurrent access: %v", err)
	}
}

func TestManager_WithLogger(t *testing.T) {
	tempDir := t.TempDir()

	logger := &testLogger{}
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: tempDir,
		Keys:      []KeyDef{{Name: "key1", Default: "value1"}},
	}

	mgr, err := NewManager(cfg, WithLogger(logger))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Trigger some logging
	mgr.Get("key1")

	if len(logger.messages) == 0 {
		t.Error("expected logger to receive messages")
	}
}

// testLogger is a simple logger for testing
type testLogger struct {
	messages []string
}

func (l *testLogger) Log(level, message string) {
	l.messages = append(l.messages, level+": "+message)
}

// createTestManager creates a manager with test keys
func createTestManager(t *testing.T, tempDir string) Manager {
	t.Helper()

	validateFunc := func(v string) error {
		if v == "bad" {
			return errors.New("value cannot be 'bad'")
		}
		return nil
	}

	cfg := Config{
		AppName:   "testapp",
		ConfigDir: filepath.Join(tempDir, "config"),
		Keys: []KeyDef{
			{Name: "no_default"},
			{Name: "with_default", Default: "default_value"},
			{Name: "with_env", EnvVar: "TEST_ENV_VAR"},
			{Name: "with_pattern", Pattern: `^[a-z0-9]+$`},
			{Name: "with_validate", Validate: validateFunc},
		},
	}

	mgr, err := NewManager(cfg)
	if err != nil {
		t.Fatalf("failed to create manager: %v", err)
	}
	return mgr
}
