// Package wizard provides an interactive configuration wizard for CLI tools.
// It prompts users for configuration values with validation and incremental saving.
package wizard

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

// PromptInfo contains information about a key to be prompted.
type PromptInfo struct {
	// Name is the key name.
	Name string

	// EnvVar is the environment variable name (may be empty).
	EnvVar string

	// Default is the true default value.
	Default string

	// SuggestedDefault is displayed but not used as fallback.
	SuggestedDefault string

	// Sensitive indicates if the value should be masked.
	Sensitive bool

	// Pattern is an optional regex pattern for validation.
	Pattern string

	// Validate is an optional custom validation function.
	Validate func(value string) error
}

// Setter is the interface for setting configuration values.
// This is implemented by config.Manager.
type Setter interface {
	Set(key, value string) error
	Get(key string) (string, error)
	IsSet(key string) (bool, error)
}

// Wizard handles interactive configuration prompts.
type Wizard struct {
	setter      Setter
	keys        []PromptInfo
	description string
	in          io.Reader
	out         io.Writer
	errOut      io.Writer
	maskFn      func(string) string
}

// WizardOption configures Wizard behavior.
type WizardOption func(*Wizard)

// WithWizardIO sets custom I/O streams for testing.
func WithWizardIO(in io.Reader, out, errOut io.Writer) WizardOption {
	return func(w *Wizard) {
		w.in = in
		w.out = out
		w.errOut = errOut
	}
}

// WithMaskFunc sets a custom masking function.
func WithMaskFunc(fn func(string) string) WizardOption {
	return func(w *Wizard) {
		w.maskFn = fn
	}
}

// NewWizard creates a new configuration wizard.
func NewWizard(setter Setter, keys []PromptInfo, description string, opts ...WizardOption) *Wizard {
	w := &Wizard{
		setter:      setter,
		keys:        keys,
		description: description,
		in:          os.Stdin,
		out:         os.Stdout,
		errOut:      os.Stderr,
		maskFn:      defaultMask,
	}

	for _, opt := range opts {
		opt(w)
	}

	return w
}

// defaultMask provides basic masking for sensitive values.
// The full masking logic is in the config package; this is a fallback.
func defaultMask(value string) string {
	if len(value) <= 8 {
		return "****"
	}
	return value[:3] + "****" + value[len(value)-4:]
}

// Run executes the interactive configuration wizard.
// It prompts for each key in order, validates input, and saves values.
// Returns nil on successful completion, or an error if I/O fails.
func (w *Wizard) Run() error {
	// Display description if set
	if w.description != "" {
		fmt.Fprintln(w.out, w.description)
		fmt.Fprintln(w.out)
	}

	reader := bufio.NewReader(w.in)

	// Process each key
	for _, key := range w.keys {
		for {
			// Compute what to display in brackets
			defaultDisplay := w.computeDefaultDisplay(key)

			// Show env var note if applicable
			if key.EnvVar != "" {
				fmt.Fprintf(w.out, "(can also be set via %s)\n", key.EnvVar)
			}

			// Show prompt
			if defaultDisplay != "" {
				fmt.Fprintf(w.out, "%s [%s]: ", key.Name, defaultDisplay)
			} else {
				fmt.Fprintf(w.out, "%s []: ", key.Name)
			}

			// Read input
			input, err := reader.ReadString('\n')
			if err != nil && err != io.EOF {
				return fmt.Errorf("reading input: %w", err)
			}
			input = strings.TrimSpace(input)

			// Handle empty input
			if input == "" {
				// If display was "use environment variable", skip this key
				if defaultDisplay == "use environment variable" {
					break
				}
				// If there's a default or suggested default, use it
				if defaultDisplay != "" {
					// Use the actual default value, not the display
					if key.Default != "" {
						input = key.Default
					} else if key.SuggestedDefault != "" {
						input = key.SuggestedDefault
					} else {
						// The display was from an explicit value; keep current
						break
					}
				} else {
					// No default, skip this key
					break
				}
			}

			// Validate and save
			if w.validateAndSave(key, input) {
				break
			}
		}
	}

	fmt.Fprintln(w.out, "Configuration complete.")
	return nil
}

// computeDefaultDisplay determines what to show in the brackets.
// Priority: explicit value → env var → default → suggested default → empty
func (w *Wizard) computeDefaultDisplay(key PromptInfo) string {
	// Priority 1: Check for explicit value in config.json
	isSet, _ := w.setter.IsSet(key.Name)
	if isSet {
		value, err := w.setter.Get(key.Name)
		if err == nil && value != "" {
			if key.Sensitive {
				return w.maskFn(value)
			}
			return value
		}
	}

	// Priority 2: Environment variable is set
	if key.EnvVar != "" {
		if envVal := os.Getenv(key.EnvVar); envVal != "" {
			return "use environment variable"
		}
	}

	// Priority 3: Default value
	if key.Default != "" {
		return key.Default
	}

	// Priority 4: Suggested default
	if key.SuggestedDefault != "" {
		return key.SuggestedDefault
	}

	// Priority 5: Empty
	return ""
}

// validateAndSave validates the input and saves if valid.
// Returns true if successful, false if validation failed (re-prompt needed).
func (w *Wizard) validateAndSave(key PromptInfo, value string) bool {
	// Pattern validation
	if key.Pattern != "" {
		matched, err := regexp.MatchString(key.Pattern, value)
		if err != nil {
			fmt.Fprintf(w.errOut, "Error: invalid pattern %q\n", key.Pattern)
			return false
		}
		if !matched {
			fmt.Fprintf(w.errOut, "Error: must match pattern %s\n", key.Pattern)
			return false
		}
	}

	// Custom validation
	if key.Validate != nil {
		if err := key.Validate(value); err != nil {
			fmt.Fprintf(w.errOut, "Error: %v\n", err)
			return false
		}
	}

	// Save the value
	if err := w.setter.Set(key.Name, value); err != nil {
		fmt.Fprintf(w.errOut, "Error: %v\n", err)
		return false
	}

	return true
}
