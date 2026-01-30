package wizard

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
)

// mockSetter implements Setter for testing.
type mockSetter struct {
	data     map[string]string
	setErr   error
	setCalls []string
}

func newMockSetter() *mockSetter {
	return &mockSetter{data: make(map[string]string)}
}

func (m *mockSetter) Set(key, value string) error {
	m.setCalls = append(m.setCalls, key+"="+value)
	if m.setErr != nil {
		return m.setErr
	}
	m.data[key] = value
	return nil
}

func (m *mockSetter) Get(key string) (string, error) {
	if v, ok := m.data[key]; ok {
		return v, nil
	}
	return "", errors.New("not found")
}

func (m *mockSetter) IsSet(key string) (bool, error) {
	_, ok := m.data[key]
	return ok, nil
}

func TestComputeDefaultDisplay_ExplicitValue(t *testing.T) {
	setter := newMockSetter()
	setter.data["mykey"] = "explicit_value"

	w := NewWizard(setter, nil, "")

	display := w.computeDefaultDisplay(PromptInfo{Name: "mykey"})
	if display != "explicit_value" {
		t.Errorf("got %q, want %q", display, "explicit_value")
	}
}

func TestComputeDefaultDisplay_ExplicitValueSensitive(t *testing.T) {
	setter := newMockSetter()
	setter.data["api_key"] = "sk-verysecretkey123"

	w := NewWizard(setter, nil, "")

	display := w.computeDefaultDisplay(PromptInfo{Name: "api_key", Sensitive: true})
	// Should be masked
	if strings.Contains(display, "verysecret") {
		t.Errorf("sensitive value not masked: %q", display)
	}
	if !strings.Contains(display, "****") {
		t.Errorf("expected masked value, got %q", display)
	}
}

func TestComputeDefaultDisplay_EnvVar(t *testing.T) {
	setter := newMockSetter()

	os.Setenv("TEST_WIZARD_KEY", "env_value")
	defer os.Unsetenv("TEST_WIZARD_KEY")

	w := NewWizard(setter, nil, "")

	display := w.computeDefaultDisplay(PromptInfo{Name: "mykey", EnvVar: "TEST_WIZARD_KEY"})
	if display != "use environment variable" {
		t.Errorf("got %q, want %q", display, "use environment variable")
	}
}

func TestComputeDefaultDisplay_Default(t *testing.T) {
	setter := newMockSetter()
	w := NewWizard(setter, nil, "")

	display := w.computeDefaultDisplay(PromptInfo{Name: "mykey", Default: "default_value"})
	if display != "default_value" {
		t.Errorf("got %q, want %q", display, "default_value")
	}
}

func TestComputeDefaultDisplay_SuggestedDefault(t *testing.T) {
	setter := newMockSetter()
	w := NewWizard(setter, nil, "")

	display := w.computeDefaultDisplay(PromptInfo{Name: "mykey", SuggestedDefault: "suggested"})
	if display != "suggested" {
		t.Errorf("got %q, want %q", display, "suggested")
	}
}

func TestComputeDefaultDisplay_Empty(t *testing.T) {
	setter := newMockSetter()
	w := NewWizard(setter, nil, "")

	display := w.computeDefaultDisplay(PromptInfo{Name: "mykey"})
	if display != "" {
		t.Errorf("got %q, want empty", display)
	}
}

func TestComputeDefaultDisplay_Priority(t *testing.T) {
	setter := newMockSetter()
	setter.data["mykey"] = "explicit"

	os.Setenv("TEST_PRIORITY_KEY", "env_value")
	defer os.Unsetenv("TEST_PRIORITY_KEY")

	w := NewWizard(setter, nil, "")

	// Explicit should take priority over env var and default
	display := w.computeDefaultDisplay(PromptInfo{
		Name:             "mykey",
		EnvVar:           "TEST_PRIORITY_KEY",
		Default:          "default",
		SuggestedDefault: "suggested",
	})
	if display != "explicit" {
		t.Errorf("got %q, want %q (explicit should have priority)", display, "explicit")
	}
}

func TestRun_BasicFlow(t *testing.T) {
	setter := newMockSetter()

	var stdout, stderr bytes.Buffer
	input := strings.NewReader("value1\nvalue2\n")

	w := NewWizard(setter, []PromptInfo{
		{Name: "key1"},
		{Name: "key2"},
	}, "Welcome", WithWizardIO(input, &stdout, &stderr))

	err := w.Run()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check description was shown
	if !strings.Contains(stdout.String(), "Welcome") {
		t.Error("description not shown")
	}

	// Check prompts were shown
	if !strings.Contains(stdout.String(), "key1 []") {
		t.Error("key1 prompt not shown")
	}
	if !strings.Contains(stdout.String(), "key2 []") {
		t.Error("key2 prompt not shown")
	}

	// Check values were saved
	if setter.data["key1"] != "value1" {
		t.Errorf("key1 = %q, want %q", setter.data["key1"], "value1")
	}
	if setter.data["key2"] != "value2" {
		t.Errorf("key2 = %q, want %q", setter.data["key2"], "value2")
	}

	// Check completion message
	if !strings.Contains(stdout.String(), "Configuration complete.") {
		t.Error("completion message not shown")
	}
}

func TestRun_EnvVarNote(t *testing.T) {
	setter := newMockSetter()

	var stdout bytes.Buffer
	input := strings.NewReader("value1\n")

	w := NewWizard(setter, []PromptInfo{
		{Name: "api_key", EnvVar: "MY_API_KEY"},
	}, "", WithWizardIO(input, &stdout, &bytes.Buffer{}))

	w.Run()

	if !strings.Contains(stdout.String(), "(can also be set via MY_API_KEY)") {
		t.Error("env var note not shown")
	}
}

func TestRun_DefaultInBrackets(t *testing.T) {
	setter := newMockSetter()

	var stdout bytes.Buffer
	input := strings.NewReader("\n") // Empty input to accept default

	w := NewWizard(setter, []PromptInfo{
		{Name: "model", Default: "gpt-4"},
	}, "", WithWizardIO(input, &stdout, &bytes.Buffer{}))

	w.Run()

	// Check default shown in brackets
	if !strings.Contains(stdout.String(), "model [gpt-4]") {
		t.Errorf("default not shown in brackets: %s", stdout.String())
	}

	// Check default was used
	if setter.data["model"] != "gpt-4" {
		t.Errorf("model = %q, want %q", setter.data["model"], "gpt-4")
	}
}

func TestRun_EmptyInputNoDefault(t *testing.T) {
	setter := newMockSetter()

	var stdout bytes.Buffer
	input := strings.NewReader("\n") // Empty input

	w := NewWizard(setter, []PromptInfo{
		{Name: "optional"},
	}, "", WithWizardIO(input, &stdout, &bytes.Buffer{}))

	w.Run()

	// Key should not be set
	if _, ok := setter.data["optional"]; ok {
		t.Error("optional key should not be set when empty input with no default")
	}
}

func TestRun_EmptyInputWithEnvVar(t *testing.T) {
	setter := newMockSetter()

	os.Setenv("TEST_ENV_KEY", "env_value")
	defer os.Unsetenv("TEST_ENV_KEY")

	var stdout bytes.Buffer
	input := strings.NewReader("\n") // Empty input

	w := NewWizard(setter, []PromptInfo{
		{Name: "key", EnvVar: "TEST_ENV_KEY"},
	}, "", WithWizardIO(input, &stdout, &bytes.Buffer{}))

	w.Run()

	// Key should not be set (user chose to use env var)
	if _, ok := setter.data["key"]; ok {
		t.Error("key should not be set when empty input with env var display")
	}
}

func TestRun_ValidationFailureReprompt(t *testing.T) {
	setter := newMockSetter()

	var stdout, stderr bytes.Buffer
	// First input invalid, second valid
	input := strings.NewReader("INVALID\nvalid\n")

	w := NewWizard(setter, []PromptInfo{
		{Name: "key", Pattern: `^[a-z]+$`},
	}, "", WithWizardIO(input, &stdout, &stderr))

	w.Run()

	// Error message should be shown
	if !strings.Contains(stderr.String(), "Error:") {
		t.Error("error message not shown on validation failure")
	}
	if !strings.Contains(stderr.String(), "must match pattern") {
		t.Error("pattern error not shown")
	}

	// Final value should be the valid one
	if setter.data["key"] != "valid" {
		t.Errorf("key = %q, want %q", setter.data["key"], "valid")
	}
}

func TestRun_CustomValidation(t *testing.T) {
	setter := newMockSetter()

	var stdout, stderr bytes.Buffer
	input := strings.NewReader("bad\ngood\n")

	validateFn := func(v string) error {
		if v == "bad" {
			return errors.New("value cannot be 'bad'")
		}
		return nil
	}

	w := NewWizard(setter, []PromptInfo{
		{Name: "key", Validate: validateFn},
	}, "", WithWizardIO(input, &stdout, &stderr))

	w.Run()

	// Error should be shown
	if !strings.Contains(stderr.String(), "value cannot be 'bad'") {
		t.Errorf("custom error not shown: %s", stderr.String())
	}

	// Good value should be saved
	if setter.data["key"] != "good" {
		t.Errorf("key = %q, want %q", setter.data["key"], "good")
	}
}

func TestRun_SuggestedDefaultUsed(t *testing.T) {
	setter := newMockSetter()

	var stdout bytes.Buffer
	input := strings.NewReader("\n") // Empty input

	w := NewWizard(setter, []PromptInfo{
		{Name: "level", SuggestedDefault: "info"},
	}, "", WithWizardIO(input, &stdout, &bytes.Buffer{}))

	w.Run()

	// Check suggested default shown
	if !strings.Contains(stdout.String(), "level [info]") {
		t.Errorf("suggested default not shown: %s", stdout.String())
	}

	// Suggested default should be used
	if setter.data["level"] != "info" {
		t.Errorf("level = %q, want %q", setter.data["level"], "info")
	}
}

func TestRun_NoDescription(t *testing.T) {
	setter := newMockSetter()

	var stdout bytes.Buffer
	input := strings.NewReader("val\n")

	w := NewWizard(setter, []PromptInfo{
		{Name: "key"},
	}, "", WithWizardIO(input, &stdout, &bytes.Buffer{}))

	w.Run()

	// Output should start with prompt, not blank line
	output := stdout.String()
	if strings.HasPrefix(output, "\n\n") {
		t.Error("should not have leading blank lines when no description")
	}
}

func TestDefaultMask(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"short", "****"},
		{"abcdefgh", "****"},
		{"longer_value", "lon****alue"},
	}

	for _, tc := range tests {
		got := defaultMask(tc.input)
		if got != tc.want {
			t.Errorf("defaultMask(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
