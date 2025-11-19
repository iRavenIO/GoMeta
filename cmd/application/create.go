package application

import (
	"fmt"

	"github.com/kousha/gometa/internal/apputil"
	"github.com/kousha/gometa/internal/config"
	"github.com/spf13/cobra"
)

const (
	defaultPort = 8080
)

// NewCreateCommand creates the create subcommand for applications
func NewCreateCommand() *cobra.Command {
	var (
		appDescription string
		appPort        int
	)

	cmd := &cobra.Command{
		Use:   "create <app-name>",
		Short: "Create a new application within the project",
		Long: `Create a new application within an existing GoMeta project.

This command creates:
  - Application directory structure (cmd/<app-name>/)
  - Main application file
  - Provider configuration
  - Updates gometa.yaml with the new application

Examples:
  # Create an admin application
  gometa app create admin --description "Admin panel" --port 8081

  # Create an API application
  gometa app create api --description "Public API" --port 8080`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCreate(args[0], appDescription, appPort)
		},
	}

	cmd.Flags().StringVarP(&appDescription, "description", "d", "", "Application description")
	cmd.Flags().IntVarP(&appPort, "port", "p", defaultPort, "Application server port")

	return cmd
}

func runCreate(appName, description string, port int) error {
	if appName == "" {
		return fmt.Errorf("application name cannot be empty")
	}

	// Load existing project config
	cfg, err := config.LoadWithDefaults()
	if err != nil {
		return fmt.Errorf("failed to load project config (make sure you're in a GoMeta project directory): %w", err)
	}

	// Check if app already exists
	if appExists(cfg, appName) {
		return fmt.Errorf("application '%s' already exists", appName)
	}

	fmt.Printf("\nCreating application '%s'...\n\n", appName)
	if description != "" {
		fmt.Printf("  Description: %s\n", description)
	}
	fmt.Printf("  Port: %d\n", port)
	fmt.Println()

	// Use the apputil to create the application
	if err := apputil.CreateApplication(cfg, appName, true, description); err != nil {
		return fmt.Errorf("failed to create application: %w", err)
	}

	printSuccessMessage(appName)

	return nil
}

// appExists checks if an application with the given name already exists
func appExists(cfg *config.Config, appName string) bool {
	for _, app := range cfg.Apps {
		if app.Name == appName {
			return true
		}
	}
	return false
}

// printSuccessMessage prints the success message and next steps
func printSuccessMessage(appName string) {
	fmt.Printf("\nApplication '%s' created successfully!\n\n", appName)
	fmt.Println("Application Structure:")
	fmt.Printf("  - Main file: cmd/%s/main.go\n", appName)
	fmt.Printf("  - Provider: cmd/%s/provider/\n", appName)
	fmt.Printf("  - Config: cmd/%s/config/provider.yaml\n", appName)
	fmt.Println()
	fmt.Println("Next Steps:")
	fmt.Printf("  1. Edit cmd/%s/main.go to customize settings\n", appName)
	fmt.Printf("  2. Update cmd/%s/config/provider.yaml to configure domains\n", appName)
	fmt.Println("  3. Run 'gometa build' to build all applications")
	fmt.Printf("  4. Run './build/artifacts/%s' to start the application\n", appName)
	fmt.Println()
}
