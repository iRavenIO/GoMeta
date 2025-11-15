package cmd

import (
	"github.com/kousha/gometa/cmd/application"
	"github.com/spf13/cobra"
)

// NewNewCommand creates an alias for "application init" for better UX
func NewNewCommand() *cobra.Command {
	// Get the actual init command
	initCmd := application.NewInitCommand()

	// Create wrapper with friendly name
	cmd := &cobra.Command{
		Use:   "new <project-name>",
		Short: "Create a new GoMeta project (alias for 'application init')",
		Long: `Create a new GoMeta project with the specified name.

This is a convenient alias for 'gometa application init'.

The command will:
  • Create project directory structure
  • Generate gometa.yaml configuration
  • Create a default application
  • Set up templates directory
  • Initialize go.mod
  • Create README and QUICK_START guide`,
		Example: `  # Create a new project
  gometa new myproject --module github.com/user/myproject

  # Create with specific database
  gometa new myproject --module github.com/user/myproject --dialect postgres`,
		Args: cobra.MinimumNArgs(1),
		RunE: initCmd.RunE,
	}

	// Copy flags from init command
	cmd.Flags().AddFlagSet(initCmd.Flags())

	return cmd
}
