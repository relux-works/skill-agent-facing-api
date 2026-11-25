package cobraext

import (
	"github.com/relux-works/skill-agent-facing-api/agentquery"
	"github.com/spf13/cobra"
)

// CommandOptions customizes generated Cobra commands without breaking legacy required-flag defaults.
type CommandOptions struct {
	// DefaultFormat sets a default output format ("compact", "llm", or "json").
	// When non-empty, --format becomes optional instead of required.
	DefaultFormat string
}

// QueryCommandWithOptions creates a "q" subcommand with configurable defaults (e.g. DefaultFormat="compact").
func QueryCommandWithOptions[T any](schema *agentquery.Schema[T], opts CommandOptions) *cobra.Command {
	cmd := QueryCommand(schema)
	applyFormatOption(cmd, opts.DefaultFormat)
	return cmd
}

// MutateCommandWithOptions creates an "m" subcommand with configurable defaults.
func MutateCommandWithOptions[T any](schema *agentquery.Schema[T], opts CommandOptions) *cobra.Command {
	cmd := MutateCommand(schema)
	applyFormatOption(cmd, opts.DefaultFormat)
	return cmd
}

// SearchCommandWithOptions creates a "grep" subcommand with configurable defaults.
func SearchCommandWithOptions[T any](schema *agentquery.Schema[T], opts CommandOptions) *cobra.Command {
	cmd := SearchCommand(schema)
	applyFormatOption(cmd, opts.DefaultFormat)
	return cmd
}

// AddCommandsWithOptions registers q, grep, and (when present) m using opts.
func AddCommandsWithOptions[T any](parent *cobra.Command, schema *agentquery.Schema[T], opts CommandOptions) {
	parent.AddCommand(QueryCommandWithOptions(schema, opts))
	parent.AddCommand(SearchCommandWithOptions(schema, opts))
	if schema.HasMutations() {
		parent.AddCommand(MutateCommandWithOptions(schema, opts))
	}
}

func applyFormatOption(cmd *cobra.Command, def string) {
	if def == "" {
		return
	}
	if f := cmd.Flags().Lookup("format"); f != nil {
		f.DefValue = def
		_ = f.Value.Set(def)
		delete(f.Annotations, cobra.BashCompOneRequiredFlag)
	}
}
