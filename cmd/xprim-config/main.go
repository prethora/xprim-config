// Command xprim-config is a test CLI demonstrating the xprim-config module.
// It uses only the public API to validate the module is complete and usable.
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/prethora/xprim-config/config"
	"github.com/spf13/cobra"
)

// validateAPIKey validates that an API key:
// - Starts with "sk_"
// - Is exactly 30 characters long
// - Characters after "sk_" are lowercase alphanumeric only
func validateAPIKey(value string) error {
	if !strings.HasPrefix(value, "sk_") {
		return errors.New("must start with 'sk_'")
	}
	if len(value) != 30 {
		return fmt.Errorf("must be exactly 30 characters (got %d)", len(value))
	}
	// Check characters after "sk_" are lowercase alphanumeric
	for i, c := range value[3:] {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')) {
			return fmt.Errorf("character at position %d must be lowercase alphanumeric (got '%c')", i+4, c)
		}
	}
	return nil
}

// validateMaxTokens validates that max_tokens is >= 500.
// Note: The Pattern `^[0-9]+$` already ensures it's a valid number.
func validateMaxTokens(value string) error {
	// Parse the value as integer
	var n int
	if _, err := fmt.Sscanf(value, "%d", &n); err != nil {
		return errors.New("must be a valid integer")
	}
	if n < 500 {
		return fmt.Errorf("must be at least 500 (got %d)", n)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		if exitErr, ok := config.IsExitError(err); ok {
			fmt.Fprintf(os.Stderr, "Error: %s\n", exitErr.Message)
			os.Exit(exitErr.Code)
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Define configuration schema
	cfg := config.Config{
		AppName: "xprim-config",
		Keys: []config.KeyDef{
			{
				Name:      "api_key",
				EnvVar:    "XPRIM_API_KEY",
				Sensitive: true,
				Validate:  validateAPIKey,
			},
			{
				Name:             "model",
				Default:          "gpt-4",
				SuggestedDefault: "gpt-4-turbo",
			},
			{
				Name:     "max_tokens",
				Default:  "1000",
				Pattern:  `^[0-9]+$`,
				Validate: validateMaxTokens,
			},
			{
				Name:    "output_format",
				Default: "json",
			},
			{
				Name:     "cache_dir",
				Internal: true,
			},
		},
	}

	// Define configure wizard config (excludes internal keys)
	configureCfg := config.ConfigureConfig{
		Config:      cfg,
		Keys:        []string{"api_key", "model", "max_tokens", "output_format"},
		Description: "Configure xprim-config settings.",
	}

	// Create root command
	rootCmd := &cobra.Command{
		Use:   "xprim-config",
		Short: "Test CLI for xprim-config module",
		Long:  "A demonstration CLI showing how to integrate the xprim-config module.",
	}

	// Add config command
	configCmd, err := config.NewCommand(cfg)
	if err != nil {
		return fmt.Errorf("creating config command: %w", err)
	}
	rootCmd.AddCommand(configCmd)

	// Add configure command
	configureCmd, err := config.NewConfigureCommand(configureCfg)
	if err != nil {
		return fmt.Errorf("creating configure command: %w", err)
	}
	rootCmd.AddCommand(configureCmd)

	// Execute
	return rootCmd.Execute()
}
