package config

import (
	"strings"
	"testing"
	"time"
)

func TestErrorMessages(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"ErrKeyNotFound", ErrKeyNotFound, "config: key not found"},
		{"ErrKeyNotSet", ErrKeyNotSet, "config: key not set"},
		{"ErrValidationFailed", ErrValidationFailed, "config: validation failed"},
		{"ErrInvalidPattern", ErrInvalidPattern, "config: invalid pattern regex"},
		{"ErrStorageError", ErrStorageError, "config: storage error"},
		{"ErrInternalKeyInConfigure", ErrInternalKeyInConfigure, "config: internal key cannot be in configure list"},
		{"ErrInvalidConfig", ErrInvalidConfig, "config: invalid configuration"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.err.Error()
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			// Verify all errors have the "config: " prefix
			if !strings.HasPrefix(got, "config: ") {
				t.Errorf("error %q should have 'config: ' prefix", got)
			}
		})
	}
}

func TestExitCodes(t *testing.T) {
	tests := []struct {
		name string
		code int
		want int
	}{
		{"ExitSuccess", ExitSuccess, 0},
		{"ExitGeneralError", ExitGeneralError, 1},
		{"ExitInvalidArgs", ExitInvalidArgs, 2},
		{"ExitKeyNotFound", ExitKeyNotFound, 3},
		{"ExitKeyNotSet", ExitKeyNotSet, 4},
		{"ExitValidationFailed", ExitValidationFailed, 5},
		{"ExitStorageError", ExitStorageError, 6},
		{"ExitUserCancelled", ExitUserCancelled, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.code != tt.want {
				t.Errorf("got %d, want %d", tt.code, tt.want)
			}
		})
	}
}

func TestLockTimeout(t *testing.T) {
	want := 5 * time.Second
	if LockTimeout != want {
		t.Errorf("LockTimeout = %v, want %v", LockTimeout, want)
	}
}

func TestMaskingConstants(t *testing.T) {
	if MaskMinLength != 8 {
		t.Errorf("MaskMinLength = %d, want 8", MaskMinLength)
	}
	if MaskSuffixLength != 4 {
		t.Errorf("MaskSuffixLength = %d, want 4", MaskSuffixLength)
	}
}

func TestKeyDefConstruction(t *testing.T) {
	validateFunc := func(v string) error { return nil }

	key := KeyDef{
		Name:             "api_key",
		Default:          "default-value",
		SuggestedDefault: "suggested-value",
		EnvVar:           "MY_API_KEY",
		Pattern:          `^[a-z]+$`,
		Validate:         validateFunc,
		Internal:         true,
		Sensitive:        true,
	}

	if key.Name != "api_key" {
		t.Errorf("Name = %q, want %q", key.Name, "api_key")
	}
	if key.Default != "default-value" {
		t.Errorf("Default = %q, want %q", key.Default, "default-value")
	}
	if key.SuggestedDefault != "suggested-value" {
		t.Errorf("SuggestedDefault = %q, want %q", key.SuggestedDefault, "suggested-value")
	}
	if key.EnvVar != "MY_API_KEY" {
		t.Errorf("EnvVar = %q, want %q", key.EnvVar, "MY_API_KEY")
	}
	if key.Pattern != `^[a-z]+$` {
		t.Errorf("Pattern = %q, want %q", key.Pattern, `^[a-z]+$`)
	}
	if key.Validate == nil {
		t.Error("Validate should not be nil")
	}
	if !key.Internal {
		t.Error("Internal should be true")
	}
	if !key.Sensitive {
		t.Error("Sensitive should be true")
	}
}

func TestConfigConstruction(t *testing.T) {
	cfg := Config{
		AppName: "mytool",
		Keys: []KeyDef{
			{Name: "key1"},
			{Name: "key2"},
		},
		ConfigDir: "/custom/path",
	}

	if cfg.AppName != "mytool" {
		t.Errorf("AppName = %q, want %q", cfg.AppName, "mytool")
	}
	if len(cfg.Keys) != 2 {
		t.Errorf("len(Keys) = %d, want 2", len(cfg.Keys))
	}
	if cfg.ConfigDir != "/custom/path" {
		t.Errorf("ConfigDir = %q, want %q", cfg.ConfigDir, "/custom/path")
	}
}

func TestConfigureConfigConstruction(t *testing.T) {
	cfg := ConfigureConfig{
		Config: Config{
			AppName: "mytool",
			Keys:    []KeyDef{{Name: "key1"}},
		},
		Keys:        []string{"key1"},
		Description: "Setup wizard",
	}

	if cfg.Config.AppName != "mytool" {
		t.Errorf("Config.AppName = %q, want %q", cfg.Config.AppName, "mytool")
	}
	if len(cfg.Keys) != 1 {
		t.Errorf("len(Keys) = %d, want 1", len(cfg.Keys))
	}
	if cfg.Description != "Setup wizard" {
		t.Errorf("Description = %q, want %q", cfg.Description, "Setup wizard")
	}
}
