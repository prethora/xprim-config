// Package config provides configuration management capabilities for CLI tools.
//
// This package offers embeddable Cobra commands ("config" and "configure") plus a
// programmatic Manager interface, allowing any CLI application to gain consistent,
// validated configuration handling by importing a single package.
//
// # Key Features
//
//   - Controlled configuration with pre-defined keys and validation
//   - Environment variable fallback support
//   - Interactive configuration wizard
//   - Sensitive value masking
//   - Cross-platform storage using XDG conventions
//
// # Usage
//
// Define your configuration schema using Config and KeyDef types, then create
// commands or a Manager:
//
//	cfg := config.Config{
//	    AppName: "mytool",
//	    Keys: []config.KeyDef{
//	        {Name: "api_key", EnvVar: "MYTOOL_API_KEY", Sensitive: true},
//	        {Name: "model", Default: "gpt-4"},
//	    },
//	}
//
//	// For CLI integration
//	configCmd := config.NewCommand(cfg)
//	rootCmd.AddCommand(configCmd)
//
//	// For programmatic access
//	mgr, err := config.NewManager(cfg)
//	value, err := mgr.Get("api_key")
//
// # Value Resolution
//
// When retrieving a configuration value, the following priority order is used:
//
//  1. Explicit value (stored in config.json)
//  2. Environment variable (if EnvVar is defined and set)
//  3. Default value (if Default is defined)
//  4. Not set (returns ErrKeyNotSet)
//
// # Storage
//
// Configuration is stored in platform-appropriate directories:
//
//   - Linux: $XDG_CONFIG_HOME/<appname>/ or ~/.config/<appname>/
//   - macOS: ~/.config/<appname>/
//   - Windows: %APPDATA%\<appname>\
package config

import _ "github.com/spf13/cobra"
