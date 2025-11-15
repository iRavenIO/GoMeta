package cmd

import (
	"fmt"
	"os"

	"github.com/kousha/gometa/cmd/application"
	"github.com/kousha/gometa/cmd/plugin"
	"github.com/spf13/cobra"
)

var (
	cfgFile string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "GoMeta",
	Short: "GoMeta - Go code generation framework",
	Long: `GoMeta is a powerful code generation framework that automatically generates
production-ready Go code (handlers, services, repositories, tests, migrations)
from annotated struct models.

Quick Start:
  1. Create a project:    gometa new myproject --module github.com/user/myproject
  2. Add a model:         gometa app manifest add User -d "User model"
  3. Generate code:       gometa build
  4. Check status:        gometa status

For detailed help on any command, use: gometa [command] --help`,
	Version: "1.0.0",
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "GoMeta.yaml", "config file")

	// Register commands
	rootCmd.AddCommand(NewBuildCommand())
	rootCmd.AddCommand(NewNewCommand())         // Alias for application init
	rootCmd.AddCommand(NewStatusCommand())
	rootCmd.AddCommand(application.NewApplicationCommand())
	rootCmd.AddCommand(plugin.NewPluginCommand())
}

// exitError prints the error message and exits with code 1
//
//nolint:unused // TODO: Use in command error handlers in future PR
func exitError(err error) {
	_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", err) // Error ignored: about to exit anyway
	os.Exit(1)
}
