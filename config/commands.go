package config

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/prethora/xprim-config/config/internal/wizard"
	"github.com/spf13/cobra"
)

// valueSource indicates where a configuration value came from.
type valueSource string

const (
	sourceSet    valueSource = "set"
	sourceEnv    valueSource = "env"
	sourceDefault valueSource = "default"
	sourceNotSet valueSource = "not set"
)

// listEntry represents a single key in list output.
type listEntry struct {
	Key       string      `json:"key,omitempty"`
	Value     string      `json:"value"`
	Source    valueSource `json:"source"`
	Sensitive bool        `json:"sensitive,omitempty"`
	EnvVar    string      `json:"-"` // Used for text output, not JSON
}

// commandIO provides I/O streams for commands.
// This abstraction enables testing without real terminal I/O.
type commandIO struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer
}

// CommandOption configures command behavior.
type CommandOption func(*commandConfig)

// commandConfig holds internal command configuration.
type commandConfig struct {
	io *commandIO
}

// WithIO sets custom I/O streams for testing.
func WithIO(in io.Reader, out, errOut io.Writer) CommandOption {
	return func(cc *commandConfig) {
		cc.io = &commandIO{In: in, Out: out, Err: errOut}
	}
}

// maskValue masks a sensitive value for display.
// Values of MaskMinLength or shorter are fully masked.
// Longer values show prefix + **** + last MaskSuffixLength characters.
func maskValue(value string) string {
	if len(value) <= MaskMinLength {
		return "****"
	}
	// Show enough prefix to identify the type, then mask, then suffix
	// For values like "sk-proj-abc123xyz5678", show "sk-****5678"
	suffixStart := len(value) - MaskSuffixLength
	// Calculate prefix length: up to first separator or 3 chars
	prefixLen := 0
	for i, c := range value {
		if i >= 3 {
			break
		}
		if c == '-' || c == '_' {
			prefixLen = i + 1
			break
		}
		prefixLen = i + 1
	}
	// Ensure we have room for prefix + **** + suffix
	if prefixLen+4+MaskSuffixLength > len(value) {
		prefixLen = 0
	}
	return value[:prefixLen] + "****" + value[suffixStart:]
}

// NewCommand creates the "config" command with get/set/delete/list subcommands.
// The returned command manages configuration via the provided Config.
func NewCommand(cfg Config, opts ...CommandOption) (*cobra.Command, error) {
	// Apply options
	cc := &commandConfig{}
	for _, opt := range opts {
		opt(cc)
	}

	// Create manager for validation (fail fast on invalid config)
	mgr, err := NewManager(cfg)
	if err != nil {
		return nil, err
	}

	// Build key lookup for Internal/Sensitive/EnvVar/Default checks
	keyDefs := make(map[string]KeyDef, len(cfg.Keys))
	for _, k := range cfg.Keys {
		keyDefs[k.Name] = k
	}

	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage configuration values",
		Long:  "Get, set, delete, and list configuration values.",
	}

	// Add subcommands
	cmd.AddCommand(buildGetCommand(mgr, keyDefs, cc))
	cmd.AddCommand(buildSetCommand(mgr, keyDefs, cc))
	cmd.AddCommand(buildDeleteCommand(mgr, keyDefs, cc))
	cmd.AddCommand(buildListCommand(mgr, keyDefs, cfg.Keys, cc))

	return cmd, nil
}

// buildGetCommand creates the "get" subcommand.
func buildGetCommand(mgr Manager, keyDefs map[string]KeyDef, cc *commandConfig) *cobra.Command {
	var showSensitive bool

	cmd := &cobra.Command{
		Use:   "get <key>",
		Short: "Get a configuration value",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]

			value, err := mgr.Get(key)
			if err != nil {
				if errors.Is(err, ErrKeyNotFound) {
					fmt.Fprintf(cmd.ErrOrStderr(), "Error: unknown configuration key %q\n", key)
					os.Exit(ExitKeyNotFound)
				}
				if errors.Is(err, ErrKeyNotSet) {
					fmt.Fprintf(cmd.ErrOrStderr(), "Error: %q is not set\n", key)
					os.Exit(ExitKeyNotSet)
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "Error: %v\n", err)
				os.Exit(ExitStorageError)
			}

			// Mask sensitive values unless --show-sensitive
			output := value
			if def, ok := keyDefs[key]; ok && def.Sensitive && !showSensitive {
				output = maskValue(value)
			}

			fmt.Fprintln(cmd.OutOrStdout(), output)
			return nil
		},
	}

	cmd.Flags().BoolVar(&showSensitive, "show-sensitive", false, "Show full value for sensitive keys")

	return cmd
}

// buildSetCommand creates the "set" subcommand.
func buildSetCommand(mgr Manager, keyDefs map[string]KeyDef, cc *commandConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set a configuration value",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]
			value := args[1]

			// Check if key exists and is internal
			def, ok := keyDefs[key]
			if !ok {
				fmt.Fprintf(cmd.ErrOrStderr(), "Error: unknown configuration key %q\n", key)
				os.Exit(ExitKeyNotFound)
			}

			// Internal key confirmation
			if def.Internal {
				fmt.Fprintf(cmd.OutOrStdout(), "Warning: %q is an internal configuration value.\n", key)
				fmt.Fprintln(cmd.OutOrStdout(), "This setting is managed automatically by the application.")
				fmt.Fprintln(cmd.OutOrStdout(), "Only modify it if you know what you're doing.")
				fmt.Fprintln(cmd.OutOrStdout())
				fmt.Fprint(cmd.OutOrStdout(), "Set anyway? [y/N]: ")

				// Read confirmation
				reader := bufio.NewReader(cmd.InOrStdin())
				response, err := reader.ReadString('\n')
				if err != nil && err != io.EOF {
					fmt.Fprintf(cmd.ErrOrStderr(), "Error reading input: %v\n", err)
					os.Exit(ExitGeneralError)
				}
				response = strings.TrimSpace(response)

				if response != "y" && response != "Y" {
					fmt.Fprintln(cmd.OutOrStdout(), "Cancelled.")
					os.Exit(ExitUserCancelled)
				}
			}

			// Set the value
			err := mgr.Set(key, value)
			if err != nil {
				if errors.Is(err, ErrKeyNotFound) {
					fmt.Fprintf(cmd.ErrOrStderr(), "Error: unknown configuration key %q\n", key)
					os.Exit(ExitKeyNotFound)
				}
				if errors.Is(err, ErrValidationFailed) {
					fmt.Fprintf(cmd.ErrOrStderr(), "Error: %v\n", err)
					os.Exit(ExitValidationFailed)
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "Error: %v\n", err)
				os.Exit(ExitStorageError)
			}

			return nil
		},
	}

	return cmd
}

// buildDeleteCommand creates the "delete" subcommand.
func buildDeleteCommand(mgr Manager, keyDefs map[string]KeyDef, cc *commandConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <key>",
		Short: "Delete a configuration value",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]

			// Check if key exists in schema
			if _, ok := keyDefs[key]; !ok {
				fmt.Fprintf(cmd.ErrOrStderr(), "Error: unknown configuration key %q\n", key)
				os.Exit(ExitKeyNotFound)
			}

			err := mgr.Delete(key)
			if err != nil {
				if errors.Is(err, ErrKeyNotFound) {
					fmt.Fprintf(cmd.ErrOrStderr(), "Error: unknown configuration key %q\n", key)
					os.Exit(ExitKeyNotFound)
				}
				if errors.Is(err, ErrKeyNotSet) {
					// Idempotent: not an error if key wasn't set
					return nil
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "Error: %v\n", err)
				os.Exit(ExitStorageError)
			}

			return nil
		},
	}

	return cmd
}

// buildListCommand creates the "list" subcommand.
func buildListCommand(mgr Manager, keyDefs map[string]KeyDef, keys []KeyDef, cc *commandConfig) *cobra.Command {
	var (
		showAll       bool
		jsonOutput    bool
		showSensitive bool
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List configuration values",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := gatherListEntries(mgr, keyDefs, keys, showAll)
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "Error: %v\n", err)
				os.Exit(ExitStorageError)
			}

			if jsonOutput {
				return outputJSON(cmd.OutOrStdout(), entries, showSensitive)
			}
			return outputText(cmd.OutOrStdout(), entries, showAll, showSensitive)
		},
	}

	cmd.Flags().BoolVarP(&showAll, "all", "a", false, "Show all defined keys with resolved values")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")
	cmd.Flags().BoolVar(&showSensitive, "show-sensitive", false, "Show full values for sensitive keys")

	return cmd
}

// gatherListEntries collects configuration entries for list output.
func gatherListEntries(mgr Manager, keyDefs map[string]KeyDef, keys []KeyDef, showAll bool) ([]listEntry, error) {
	var entries []listEntry

	for _, kd := range keys {
		isSet, err := mgr.IsSet(kd.Name)
		if err != nil {
			if !errors.Is(err, ErrKeyNotFound) {
				return nil, err
			}
			continue
		}

		// Skip if not set and not showing all
		if !isSet && !showAll {
			continue
		}

		entry := listEntry{
			Key:       kd.Name,
			Sensitive: kd.Sensitive,
			EnvVar:    kd.EnvVar,
		}

		// Determine source and value
		if isSet {
			entry.Source = sourceSet
			value, _ := mgr.Get(kd.Name)
			entry.Value = value
		} else {
			// Check env var
			if kd.EnvVar != "" {
				if envVal := os.Getenv(kd.EnvVar); envVal != "" {
					entry.Source = sourceEnv
					entry.Value = envVal
				} else if kd.Default != "" {
					entry.Source = sourceDefault
					entry.Value = kd.Default
				} else {
					entry.Source = sourceNotSet
					entry.Value = ""
				}
			} else if kd.Default != "" {
				entry.Source = sourceDefault
				entry.Value = kd.Default
			} else {
				entry.Source = sourceNotSet
				entry.Value = ""
			}
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

// outputJSON writes entries as JSON.
func outputJSON(w io.Writer, entries []listEntry, showSensitive bool) error {
	// Build JSON object with key as property name
	result := make(map[string]map[string]interface{})

	for _, e := range entries {
		value := e.Value
		if e.Sensitive && !showSensitive && value != "" {
			value = maskValue(value)
		}

		item := map[string]interface{}{
			"value":  value,
			"source": string(e.Source),
		}
		if e.Sensitive {
			item["sensitive"] = true
		}

		result[e.Key] = item
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}

// outputText writes entries as human-readable text.
func outputText(w io.Writer, entries []listEntry, showAll, showSensitive bool) error {
	if len(entries) == 0 {
		return nil
	}

	// Sort entries by key name for consistent output
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Key < entries[j].Key
	})

	// Find max key length for alignment
	maxKeyLen := 0
	for _, e := range entries {
		if len(e.Key) > maxKeyLen {
			maxKeyLen = len(e.Key)
		}
	}

	for _, e := range entries {
		value := e.Value
		if e.Sensitive && !showSensitive && value != "" {
			value = maskValue(value)
		}

		if showAll {
			// Include source indicator
			var sourceStr string
			switch e.Source {
			case sourceSet:
				sourceStr = "(set)"
			case sourceEnv:
				sourceStr = fmt.Sprintf("(env: %s)", e.EnvVar)
			case sourceDefault:
				sourceStr = "(default)"
			case sourceNotSet:
				sourceStr = "(not set)"
			}
			fmt.Fprintf(w, "%-*s = %-20s %s\n", maxKeyLen, e.Key, value, sourceStr)
		} else {
			fmt.Fprintf(w, "%s = %s\n", e.Key, value)
		}
	}

	return nil
}

// NewConfigureCommand creates the "configure" command for interactive setup.
// It validates ConfigureConfig and returns an error if:
//   - Any key in cfg.Keys is not defined in cfg.Config.Keys
//   - Any key in cfg.Keys is marked as Internal (returns ErrInternalKeyInConfigure)
func NewConfigureCommand(cfg ConfigureConfig, opts ...CommandOption) (*cobra.Command, error) {
	// Apply options
	cc := &commandConfig{}
	for _, opt := range opts {
		opt(cc)
	}

	// Build key lookup
	keyDefs := make(map[string]KeyDef, len(cfg.Config.Keys))
	for _, k := range cfg.Config.Keys {
		keyDefs[k.Name] = k
	}

	// Validate ConfigureConfig.Keys
	for _, keyName := range cfg.Keys {
		def, ok := keyDefs[keyName]
		if !ok {
			return nil, fmt.Errorf("%w: key %q is not defined", ErrInvalidConfig, keyName)
		}
		if def.Internal {
			return nil, fmt.Errorf("%w: %q", ErrInternalKeyInConfigure, keyName)
		}
	}

	// Create manager
	mgr, err := NewManager(cfg.Config)
	if err != nil {
		return nil, err
	}

	// Build PromptInfo slice
	prompts := make([]wizard.PromptInfo, len(cfg.Keys))
	for i, keyName := range cfg.Keys {
		def := keyDefs[keyName]
		prompts[i] = wizard.PromptInfo{
			Name:             def.Name,
			EnvVar:           def.EnvVar,
			Default:          def.Default,
			SuggestedDefault: def.SuggestedDefault,
			Sensitive:        def.Sensitive,
			Pattern:          def.Pattern,
			Validate:         def.Validate,
		}
	}

	cmd := &cobra.Command{
		Use:   "configure",
		Short: "Interactive configuration wizard",
		Long:  "Set up configuration values interactively.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Create wizard with appropriate I/O
			wizardOpts := []wizard.WizardOption{
				wizard.WithMaskFunc(maskValue),
			}

			// Use custom I/O if provided
			if cc.io != nil {
				wizardOpts = append(wizardOpts, wizard.WithWizardIO(cc.io.In, cc.io.Out, cc.io.Err))
			} else {
				wizardOpts = append(wizardOpts, wizard.WithWizardIO(cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()))
			}

			w := wizard.NewWizard(mgr, prompts, cfg.Description, wizardOpts...)

			if err := w.Run(); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "Error: %v\n", err)
				os.Exit(ExitGeneralError)
			}

			return nil
		},
	}

	return cmd, nil
}
