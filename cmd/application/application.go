package application

import (
	"github.com/spf13/cobra"
)

// NewApplicationCommand creates the application command group
func NewApplicationCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "application",
		Short: "Manage GoMeta applications",
		Long: `Application command group for managing GoMeta projects and applications.

This command provides subcommands for:
  - init: Initialize a new GoMeta project
  - manifest: Manage application manifests (models)
  - create: Create a new application within a project
  - list: List all applications in the current project`,
		Aliases: []string{"app"},
	}

	// Register subcommands
	cmd.AddCommand(NewInitCommand())
	cmd.AddCommand(NewManifestCommand())
	cmd.AddCommand(NewCreateCommand())

	return cmd
}
