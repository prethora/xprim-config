package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMaskValue_Short(t *testing.T) {
	// Values of MaskMinLength (8) or shorter should be fully masked
	tests := []struct {
		input string
		want  string
	}{
		{"", "****"},
		{"a", "****"},
		{"abc", "****"},
		{"abcdefg", "****"},  // 7 chars
		{"abcdefgh", "****"}, // 8 chars (exactly MaskMinLength)
	}

	for _, tc := range tests {
		got := maskValue(tc.input)
		if got != tc.want {
			t.Errorf("maskValue(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestMaskValue_Long(t *testing.T) {
	// Values > MaskMinLength show **** + suffix (prefix included only if room)
	// Minimum for 3-char prefix + **** + 4-char suffix = 11 chars
	tests := []struct {
		input string
		want  string
	}{
		{"abcdefghi", "****fghi"},                       // 9 chars: no room for prefix
		{"abcdefghij", "****ghij"},                      // 10 chars: still no room
		{"abcdefghijk", "abc****hijk"},                  // 11 chars: just enough for prefix
		{"sk-proj-abc123xyz5678", "sk-****5678"},        // 22 chars
		{"ghp_xxxxxxxxxxxxxxxxxxxx1234", "ghp****1234"}, // 28 chars
		{"12345678901234567890", "123****7890"},         // 20 chars
	}

	for _, tc := range tests {
		got := maskValue(tc.input)
		if got != tc.want {
			t.Errorf("maskValue(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestNewCommand_InvalidConfig(t *testing.T) {
	cfg := Config{
		AppName: "", // Invalid: empty
		Keys:    []KeyDef{{Name: "key1"}},
	}

	_, err := NewCommand(cfg)
	if err == nil {
		t.Fatal("expected error for invalid config")
	}
}

func TestNewCommand_Valid(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: tempDir,
		Keys:      []KeyDef{{Name: "key1", Default: "default1"}},
	}

	cmd, err := NewCommand(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd == nil {
		t.Fatal("command should not be nil")
	}
	if cmd.Use != "config" {
		t.Errorf("command Use = %q, want %q", cmd.Use, "config")
	}

	// Check subcommands exist
	subCmds := cmd.Commands()
	names := make(map[string]bool)
	for _, sub := range subCmds {
		names[sub.Name()] = true
	}

	for _, want := range []string{"get", "set", "delete", "list"} {
		if !names[want] {
			t.Errorf("missing subcommand %q", want)
		}
	}
}

func TestGetCommand_Success(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: tempDir,
		Keys:      []KeyDef{{Name: "mykey", Default: "myvalue"}},
	}

	cmd, _ := NewCommand(cfg)
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"get", "mykey"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := strings.TrimSpace(stdout.String())
	if got != "myvalue" {
		t.Errorf("got %q, want %q", got, "myvalue")
	}
}

func TestGetCommand_SensitiveMasked(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: tempDir,
		Keys:      []KeyDef{{Name: "api_key", Default: "sk-proj-secret1234", Sensitive: true}},
	}

	cmd, _ := NewCommand(cfg)
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"get", "api_key"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := strings.TrimSpace(stdout.String())
	// Should be masked
	if strings.Contains(got, "secret") {
		t.Errorf("sensitive value not masked: %q", got)
	}
	if !strings.Contains(got, "****") {
		t.Errorf("expected masked output with ****, got %q", got)
	}
}

func TestGetCommand_SensitiveShown(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: tempDir,
		Keys:      []KeyDef{{Name: "api_key", Default: "sk-proj-secret1234", Sensitive: true}},
	}

	cmd, _ := NewCommand(cfg)
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"get", "api_key", "--show-sensitive"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := strings.TrimSpace(stdout.String())
	if got != "sk-proj-secret1234" {
		t.Errorf("got %q, want full value", got)
	}
}

func TestSetCommand_Success(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: filepath.Join(tempDir, "config"),
		Keys:      []KeyDef{{Name: "mykey"}},
	}

	cmd, _ := NewCommand(cfg)
	cmd.SetArgs([]string{"set", "mykey", "newvalue"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify value was saved by reading it back
	mgr, _ := NewManager(cfg)
	value, err := mgr.Get("mykey")
	if err != nil {
		t.Fatalf("Get error: %v", err)
	}
	if value != "newvalue" {
		t.Errorf("got %q, want %q", value, "newvalue")
	}
}

func TestSetCommand_InternalKeyConfirmYes(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: filepath.Join(tempDir, "config"),
		Keys:      []KeyDef{{Name: "internal_key", Internal: true}},
	}

	cmd, _ := NewCommand(cfg)
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetIn(strings.NewReader("y\n"))
	cmd.SetArgs([]string{"set", "internal_key", "value"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should show warning
	output := stdout.String()
	if !strings.Contains(output, "Warning") {
		t.Error("expected warning message")
	}
	if !strings.Contains(output, "internal configuration value") {
		t.Error("expected internal key warning text")
	}

	// Verify value was saved
	mgr, _ := NewManager(cfg)
	value, _ := mgr.Get("internal_key")
	if value != "value" {
		t.Errorf("value not saved: got %q", value)
	}
}

func TestGetCommand_UnknownKey(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: tempDir,
		Keys:      []KeyDef{{Name: "mykey", Default: "myvalue"}},
	}

	cmd, _ := NewCommand(cfg)
	cmd.SetArgs([]string{"get", "unknown_key"})

	err := cmd.Execute()
	exitErr, ok := IsExitError(err)
	if !ok {
		t.Fatalf("expected ExitError, got %v", err)
	}
	if exitErr.Code != ExitKeyNotFound {
		t.Errorf("exit code = %d, want %d (ExitKeyNotFound)", exitErr.Code, ExitKeyNotFound)
	}
	if !strings.Contains(exitErr.Message, "unknown_key") {
		t.Errorf("message should contain key name: %q", exitErr.Message)
	}
}

func TestGetCommand_KeyNotSet(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: tempDir,
		Keys:      []KeyDef{{Name: "nodefault"}}, // No default, no env var
	}

	cmd, _ := NewCommand(cfg)
	cmd.SetArgs([]string{"get", "nodefault"})

	err := cmd.Execute()
	exitErr, ok := IsExitError(err)
	if !ok {
		t.Fatalf("expected ExitError, got %v", err)
	}
	if exitErr.Code != ExitKeyNotSet {
		t.Errorf("exit code = %d, want %d (ExitKeyNotSet)", exitErr.Code, ExitKeyNotSet)
	}
}

func TestSetCommand_UnknownKey(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: tempDir,
		Keys:      []KeyDef{{Name: "mykey"}},
	}

	cmd, _ := NewCommand(cfg)
	cmd.SetArgs([]string{"set", "unknown_key", "value"})

	err := cmd.Execute()
	exitErr, ok := IsExitError(err)
	if !ok {
		t.Fatalf("expected ExitError, got %v", err)
	}
	if exitErr.Code != ExitKeyNotFound {
		t.Errorf("exit code = %d, want %d (ExitKeyNotFound)", exitErr.Code, ExitKeyNotFound)
	}
}

func TestSetCommand_ValidationFailed(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: filepath.Join(tempDir, "config"),
		Keys:      []KeyDef{{Name: "key", Pattern: `^[a-z]+$`}},
	}

	cmd, _ := NewCommand(cfg)
	cmd.SetArgs([]string{"set", "key", "INVALID123"})

	err := cmd.Execute()
	exitErr, ok := IsExitError(err)
	if !ok {
		t.Fatalf("expected ExitError, got %v", err)
	}
	if exitErr.Code != ExitValidationFailed {
		t.Errorf("exit code = %d, want %d (ExitValidationFailed)", exitErr.Code, ExitValidationFailed)
	}
}

func TestSetCommand_InternalKeyCancelled(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: tempDir,
		Keys:      []KeyDef{{Name: "internal_key", Internal: true}},
	}

	cmd, _ := NewCommand(cfg)
	cmd.SetIn(strings.NewReader("n\n")) // Cancel the confirmation
	cmd.SetArgs([]string{"set", "internal_key", "value"})

	err := cmd.Execute()
	exitErr, ok := IsExitError(err)
	if !ok {
		t.Fatalf("expected ExitError, got %v", err)
	}
	if exitErr.Code != ExitUserCancelled {
		t.Errorf("exit code = %d, want %d (ExitUserCancelled)", exitErr.Code, ExitUserCancelled)
	}
}

func TestDeleteCommand_UnknownKey(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: tempDir,
		Keys:      []KeyDef{{Name: "mykey"}},
	}

	cmd, _ := NewCommand(cfg)
	cmd.SetArgs([]string{"delete", "unknown_key"})

	err := cmd.Execute()
	exitErr, ok := IsExitError(err)
	if !ok {
		t.Fatalf("expected ExitError, got %v", err)
	}
	if exitErr.Code != ExitKeyNotFound {
		t.Errorf("exit code = %d, want %d (ExitKeyNotFound)", exitErr.Code, ExitKeyNotFound)
	}
}

func TestDeleteCommand_Success(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: filepath.Join(tempDir, "config"),
		Keys:      []KeyDef{{Name: "mykey"}},
	}

	// First set a value
	mgr, _ := NewManager(cfg)
	mgr.Set("mykey", "value")

	// Then delete it
	cmd, _ := NewCommand(cfg)
	cmd.SetArgs([]string{"delete", "mykey"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify deleted
	isSet, _ := mgr.IsSet("mykey")
	if isSet {
		t.Error("key should not be set after delete")
	}
}

func TestDeleteCommand_Idempotent(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: tempDir,
		Keys:      []KeyDef{{Name: "mykey"}},
	}

	cmd, _ := NewCommand(cfg)
	cmd.SetArgs([]string{"delete", "mykey"})

	// Should not error even though key was never set
	err := cmd.Execute()
	if err != nil {
		t.Fatalf("delete should be idempotent, got error: %v", err)
	}
}

func TestListCommand_Default(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: filepath.Join(tempDir, "config"),
		Keys: []KeyDef{
			{Name: "key1", Default: "default1"},
			{Name: "key2"},
		},
	}

	// Set only key2
	mgr, _ := NewManager(cfg)
	mgr.Set("key2", "value2")

	cmd, _ := NewCommand(cfg)
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"list"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := stdout.String()
	// Should only show key2 (explicitly set), not key1 (default only)
	if !strings.Contains(output, "key2") {
		t.Error("expected key2 in output")
	}
	if strings.Contains(output, "key1") {
		t.Error("key1 should not be shown (only default, not set)")
	}
}

func TestListCommand_All(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: filepath.Join(tempDir, "config"),
		Keys: []KeyDef{
			{Name: "key1", Default: "default1"},
			{Name: "key2"},
		},
	}

	// Set only key2
	mgr, _ := NewManager(cfg)
	mgr.Set("key2", "value2")

	cmd, _ := NewCommand(cfg)
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"list", "--all"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := stdout.String()
	// Should show both keys
	if !strings.Contains(output, "key1") {
		t.Error("expected key1 in output with --all")
	}
	if !strings.Contains(output, "key2") {
		t.Error("expected key2 in output")
	}
	// Should show source indicators
	if !strings.Contains(output, "(set)") {
		t.Error("expected (set) indicator for key2")
	}
	if !strings.Contains(output, "(default)") {
		t.Error("expected (default) indicator for key1")
	}
}

func TestListCommand_JSON(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: filepath.Join(tempDir, "config"),
		Keys: []KeyDef{
			{Name: "key1", Default: "default1"},
			{Name: "key2"},
		},
	}

	mgr, _ := NewManager(cfg)
	mgr.Set("key2", "value2")

	cmd, _ := NewCommand(cfg)
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"list", "--json"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Parse JSON output
	var result map[string]map[string]interface{}
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON output: %v\nOutput: %s", err, stdout.String())
	}

	// Check key2 exists with correct value and source
	key2, ok := result["key2"]
	if !ok {
		t.Fatal("key2 not in JSON output")
	}
	if key2["value"] != "value2" {
		t.Errorf("key2 value = %v, want %q", key2["value"], "value2")
	}
	if key2["source"] != "set" {
		t.Errorf("key2 source = %v, want %q", key2["source"], "set")
	}
}

func TestListCommand_JSONAll(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: filepath.Join(tempDir, "config"),
		Keys: []KeyDef{
			{Name: "key1", Default: "default1"},
			{Name: "key2", Sensitive: true},
		},
	}

	mgr, _ := NewManager(cfg)
	mgr.Set("key2", "sensitivevalue123")

	cmd, _ := NewCommand(cfg)
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"list", "--all", "--json"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result map[string]map[string]interface{}
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}

	// Check key1 with default
	key1 := result["key1"]
	if key1["source"] != "default" {
		t.Errorf("key1 source = %v, want %q", key1["source"], "default")
	}

	// Check key2 is marked sensitive and masked
	key2 := result["key2"]
	if key2["sensitive"] != true {
		t.Error("key2 should have sensitive: true")
	}
	// Value should be masked
	if !strings.Contains(key2["value"].(string), "****") {
		t.Errorf("sensitive value not masked: %v", key2["value"])
	}
}

func TestListCommand_EnvSource(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: tempDir,
		Keys: []KeyDef{
			{Name: "key1", EnvVar: "TEST_KEY1_ENV"},
		},
	}

	// Set env var
	os.Setenv("TEST_KEY1_ENV", "env_value")
	defer os.Unsetenv("TEST_KEY1_ENV")

	cmd, _ := NewCommand(cfg)
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"list", "--all"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "(env: TEST_KEY1_ENV)") {
		t.Errorf("expected env source indicator, got: %s", output)
	}
}

func TestListCommand_SensitiveMaskedByDefault(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: filepath.Join(tempDir, "config"),
		Keys: []KeyDef{
			{Name: "api_key", Sensitive: true},
		},
	}

	mgr, _ := NewManager(cfg)
	mgr.Set("api_key", "sk-verysecretkey123")

	cmd, _ := NewCommand(cfg)
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"list"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := stdout.String()
	if strings.Contains(output, "verysecret") {
		t.Error("sensitive value should be masked")
	}
	if !strings.Contains(output, "****") {
		t.Error("expected masked value with ****")
	}
}

func TestListCommand_ShowSensitive(t *testing.T) {
	tempDir := t.TempDir()
	cfg := Config{
		AppName:   "testapp",
		ConfigDir: filepath.Join(tempDir, "config"),
		Keys: []KeyDef{
			{Name: "api_key", Sensitive: true},
		},
	}

	mgr, _ := NewManager(cfg)
	mgr.Set("api_key", "sk-verysecretkey123")

	cmd, _ := NewCommand(cfg)
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"list", "--show-sensitive"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "sk-verysecretkey123") {
		t.Error("expected full sensitive value with --show-sensitive")
	}
}

// Tests for NewConfigureCommand

func TestNewConfigureCommand_Valid(t *testing.T) {
	tempDir := t.TempDir()
	cfg := ConfigureConfig{
		Config: Config{
			AppName:   "testapp",
			ConfigDir: tempDir,
			Keys: []KeyDef{
				{Name: "key1"},
				{Name: "key2", Default: "default2"},
			},
		},
		Keys:        []string{"key1", "key2"},
		Description: "Test configuration",
	}

	cmd, err := NewConfigureCommand(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd == nil {
		t.Fatal("command should not be nil")
	}
	if cmd.Use != "configure" {
		t.Errorf("command Use = %q, want %q", cmd.Use, "configure")
	}
}

func TestNewConfigureCommand_InvalidKey(t *testing.T) {
	cfg := ConfigureConfig{
		Config: Config{
			AppName: "testapp",
			Keys:    []KeyDef{{Name: "key1"}},
		},
		Keys: []string{"key1", "nonexistent"},
	}

	_, err := NewConfigureCommand(cfg)
	if err == nil {
		t.Fatal("expected error for nonexistent key")
	}
	if !strings.Contains(err.Error(), "nonexistent") {
		t.Errorf("error should mention nonexistent key: %v", err)
	}
}

func TestNewConfigureCommand_InternalKey(t *testing.T) {
	cfg := ConfigureConfig{
		Config: Config{
			AppName: "testapp",
			Keys: []KeyDef{
				{Name: "public_key"},
				{Name: "internal_key", Internal: true},
			},
		},
		Keys: []string{"public_key", "internal_key"},
	}

	_, err := NewConfigureCommand(cfg)
	if err == nil {
		t.Fatal("expected error for internal key")
	}
	if !errors.Is(err, ErrInternalKeyInConfigure) {
		t.Errorf("expected ErrInternalKeyInConfigure, got: %v", err)
	}
}

func TestConfigureCommand_Execution(t *testing.T) {
	tempDir := t.TempDir()
	cfg := ConfigureConfig{
		Config: Config{
			AppName:   "testapp",
			ConfigDir: filepath.Join(tempDir, "config"),
			Keys: []KeyDef{
				{Name: "api_key"},
				{Name: "model", Default: "gpt-4"},
			},
		},
		Keys:        []string{"api_key", "model"},
		Description: "Set up your app",
	}

	var stdout, stderr bytes.Buffer
	input := strings.NewReader("my-api-key\n\n") // Set api_key, accept default for model

	cmd, err := NewConfigureCommand(cfg, WithIO(input, &stdout, &stderr))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = cmd.Execute()
	if err != nil {
		t.Fatalf("execute error: %v", err)
	}

	// Check output contains description
	output := stdout.String()
	if !strings.Contains(output, "Set up your app") {
		t.Error("description not shown")
	}

	// Check prompts were shown
	if !strings.Contains(output, "api_key") {
		t.Error("api_key prompt not shown")
	}
	if !strings.Contains(output, "model [gpt-4]") {
		t.Error("model prompt with default not shown")
	}

	// Check completion message
	if !strings.Contains(output, "Configuration complete") {
		t.Error("completion message not shown")
	}

	// Verify values were saved
	mgr, _ := NewManager(cfg.Config)
	apiKey, _ := mgr.Get("api_key")
	if apiKey != "my-api-key" {
		t.Errorf("api_key = %q, want %q", apiKey, "my-api-key")
	}
	model, _ := mgr.Get("model")
	if model != "gpt-4" {
		t.Errorf("model = %q, want %q", model, "gpt-4")
	}
}

func TestConfigureCommand_ValidationReprompt(t *testing.T) {
	tempDir := t.TempDir()
	cfg := ConfigureConfig{
		Config: Config{
			AppName:   "testapp",
			ConfigDir: filepath.Join(tempDir, "config"),
			Keys: []KeyDef{
				{Name: "key", Pattern: `^[a-z]+$`},
			},
		},
		Keys: []string{"key"},
	}

	var stdout, stderr bytes.Buffer
	// First input invalid, second valid
	input := strings.NewReader("INVALID\nvalid\n")

	cmd, _ := NewConfigureCommand(cfg, WithIO(input, &stdout, &stderr))
	cmd.Execute()

	// Error should be shown
	if !strings.Contains(stderr.String(), "Error:") {
		t.Error("error message not shown")
	}

	// Final value should be valid
	mgr, _ := NewManager(cfg.Config)
	value, _ := mgr.Get("key")
	if value != "valid" {
		t.Errorf("key = %q, want %q", value, "valid")
	}
}
