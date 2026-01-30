package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// configFileName is the name of the configuration file within the config directory.
const configFileName = "config.json"

// ResolveConfigDir determines the configuration directory path.
//
// Resolution priority:
//  1. configDirOverride (if non-empty) - used directly
//  2. <APPNAME>_CONFIG_DIR environment variable (if set)
//  3. Platform-specific default:
//     - Linux: $XDG_CONFIG_HOME/<appname>/ or ~/.config/<appname>/
//     - macOS: ~/.config/<appname>/
//     - Windows: %APPDATA%\<appname>\
//
// Returns error if home directory cannot be determined.
func ResolveConfigDir(appName string, configDirOverride string) (string, error) {
	// Priority 1: Explicit override
	if configDirOverride != "" {
		return configDirOverride, nil
	}

	// Priority 2: Environment variable override
	envVarName := strings.ToUpper(appName) + "_CONFIG_DIR"
	if envDir := os.Getenv(envVarName); envDir != "" {
		return envDir, nil
	}

	// Priority 3: Platform-specific default
	return platformConfigDir(appName)
}

// platformConfigDir returns the platform-specific configuration directory.
func platformConfigDir(appName string) (string, error) {
	switch runtime.GOOS {
	case "windows":
		return windowsConfigDir(appName)
	case "darwin":
		return darwinConfigDir(appName)
	default:
		// Linux and other Unix-like systems
		return linuxConfigDir(appName)
	}
}

// windowsConfigDir returns %APPDATA%\<appname>\ on Windows.
func windowsConfigDir(appName string) (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		// Fallback to USERPROFILE\AppData\Roaming
		userProfile := os.Getenv("USERPROFILE")
		if userProfile == "" {
			return "", fmt.Errorf("cannot determine config directory: APPDATA and USERPROFILE not set")
		}
		appData = filepath.Join(userProfile, "AppData", "Roaming")
	}
	return filepath.Join(appData, appName), nil
}

// darwinConfigDir returns ~/.config/<appname>/ on macOS.
func darwinConfigDir(appName string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}
	return filepath.Join(home, ".config", appName), nil
}

// linuxConfigDir returns $XDG_CONFIG_HOME/<appname>/ or ~/.config/<appname>/ on Linux.
func linuxConfigDir(appName string) (string, error) {
	// Check XDG_CONFIG_HOME first
	if xdgConfig := os.Getenv("XDG_CONFIG_HOME"); xdgConfig != "" {
		return filepath.Join(xdgConfig, appName), nil
	}

	// Fall back to ~/.config
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}
	return filepath.Join(home, ".config", appName), nil
}

// ConfigPath returns the full path to config.json given a config directory.
func ConfigPath(configDir string) string {
	return filepath.Join(configDir, configFileName)
}
