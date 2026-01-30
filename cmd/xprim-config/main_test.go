//go:build integration

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/prethora/xprim-config/config"
)

var binaryPath string

func TestMain(m *testing.M) {
	// Build the binary once for all tests
	tmpDir, err := os.MkdirTemp("", "xprim-config-test")
	if err != nil {
		panic("failed to create temp dir: " + err.Error())
	}
	defer os.RemoveAll(tmpDir)

	binaryName := "xprim-config"
	if runtime.GOOS == "windows" {
		binaryName += ".exe"
	}
	binaryPath = filepath.Join(tmpDir, binaryName)

	// Build the binary
	cmd := exec.Command("go", "build", "-o", binaryPath, ".")
	cmd.Dir = "."
	if output, err := cmd.CombinedOutput(); err != nil {
		panic("failed to build binary: " + string(output))
	}

	os.Exit(m.Run())
}

// runCommand runs the binary with args and returns stdout, stderr, and exit code.
func runCommand(t *testing.T, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()

	// Use a unique temp dir for config to avoid test interference
	configDir := t.TempDir()

	cmd := exec.Command(binaryPath, args...)
	cmd.Env = append(os.Environ(),
		"XDG_CONFIG_HOME="+configDir,
		"HOME="+configDir,
		"USERPROFILE="+configDir, // Windows
	)

	var stdoutBuf, stderrBuf strings.Builder
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	err := cmd.Run()

	exitCode = 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		exitCode = exitErr.ExitCode()
	} else if err != nil {
		t.Fatalf("unexpected error running command: %v", err)
	}

	return stdoutBuf.String(), stderrBuf.String(), exitCode
}

func TestIntegration_GetUnknownKey(t *testing.T) {
	_, stderr, exitCode := runCommand(t, "config", "get", "nonexistent_key")

	if exitCode != config.ExitKeyNotFound {
		t.Errorf("exit code = %d, want %d (ExitKeyNotFound)", exitCode, config.ExitKeyNotFound)
	}
	if !strings.Contains(stderr, "unknown configuration key") {
		t.Errorf("stderr should contain error message, got: %s", stderr)
	}
}

func TestIntegration_GetKeyNotSet(t *testing.T) {
	// api_key has no default and XPRIM_API_KEY is not set
	_, stderr, exitCode := runCommand(t, "config", "get", "api_key")

	if exitCode != config.ExitKeyNotSet {
		t.Errorf("exit code = %d, want %d (ExitKeyNotSet)", exitCode, config.ExitKeyNotSet)
	}
	if !strings.Contains(stderr, "not set") {
		t.Errorf("stderr should contain 'not set', got: %s", stderr)
	}
}

func TestIntegration_SetValidationFailed(t *testing.T) {
	// api_key requires "sk_" prefix and 30 chars
	_, stderr, exitCode := runCommand(t, "config", "set", "api_key", "bad_key")

	if exitCode != config.ExitValidationFailed {
		t.Errorf("exit code = %d, want %d (ExitValidationFailed)", exitCode, config.ExitValidationFailed)
	}
	if !strings.Contains(stderr, "Error") {
		t.Errorf("stderr should contain error, got: %s", stderr)
	}
}

func TestIntegration_SetAndGetSuccess(t *testing.T) {
	// Use a shared config dir for set and get
	configDir := t.TempDir()

	// Set a value (api_key requires specific format: sk_ + 27 lowercase alphanumeric = 30 chars)
	validKey := "sk_abcdefghijklmnopqrstuvwxy12" // exactly 30 chars
	setCmd := exec.Command(binaryPath, "config", "set", "api_key", validKey)
	setCmd.Env = append(os.Environ(),
		"XDG_CONFIG_HOME="+configDir,
		"HOME="+configDir,
		"USERPROFILE="+configDir,
	)
	if err := setCmd.Run(); err != nil {
		t.Fatalf("set command failed: %v", err)
	}

	// Get the value back
	getCmd := exec.Command(binaryPath, "config", "get", "api_key", "--show-sensitive")
	getCmd.Env = append(os.Environ(),
		"XDG_CONFIG_HOME="+configDir,
		"HOME="+configDir,
		"USERPROFILE="+configDir,
	)
	output, err := getCmd.Output()
	if err != nil {
		t.Fatalf("get command failed: %v", err)
	}

	got := strings.TrimSpace(string(output))
	if got != validKey {
		t.Errorf("got %q, want %q", got, validKey)
	}
}

func TestIntegration_DeleteUnknownKey(t *testing.T) {
	_, stderr, exitCode := runCommand(t, "config", "delete", "nonexistent_key")

	if exitCode != config.ExitKeyNotFound {
		t.Errorf("exit code = %d, want %d (ExitKeyNotFound)", exitCode, config.ExitKeyNotFound)
	}
	if !strings.Contains(stderr, "unknown configuration key") {
		t.Errorf("stderr should contain error message, got: %s", stderr)
	}
}

func TestIntegration_ListAll(t *testing.T) {
	stdout, _, exitCode := runCommand(t, "config", "list", "--all")

	if exitCode != config.ExitSuccess {
		t.Errorf("exit code = %d, want %d (ExitSuccess)", exitCode, config.ExitSuccess)
	}
	// Should list defined keys
	if !strings.Contains(stdout, "api_key") {
		t.Errorf("stdout should contain api_key, got: %s", stdout)
	}
	if !strings.Contains(stdout, "model") {
		t.Errorf("stdout should contain model, got: %s", stdout)
	}
}

func TestIntegration_Help(t *testing.T) {
	stdout, _, exitCode := runCommand(t, "--help")

	if exitCode != config.ExitSuccess {
		t.Errorf("exit code = %d, want %d (ExitSuccess)", exitCode, config.ExitSuccess)
	}
	if !strings.Contains(stdout, "xprim-config") {
		t.Errorf("help should mention app name, got: %s", stdout)
	}
}

func TestIntegration_MaxTokensValidation(t *testing.T) {
	// max_tokens must be >= 500
	_, stderr, exitCode := runCommand(t, "config", "set", "max_tokens", "100")

	if exitCode != config.ExitValidationFailed {
		t.Errorf("exit code = %d, want %d (ExitValidationFailed)", exitCode, config.ExitValidationFailed)
	}
	if !strings.Contains(stderr, "at least 500") {
		t.Errorf("stderr should contain validation message, got: %s", stderr)
	}
}
