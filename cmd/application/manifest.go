package application

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kousha/gometa/internal/config"
	"github.com/spf13/cobra"
)

// NewManifestCommand creates the manifest command group
func NewManifestCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "manifest",
		Short: "Manage model manifests",
		Long: `Manifest command group for managing GoMeta model manifests.

This command provides subcommands for:
  - list: List all manifests in the project
  - get: Get details of a specific manifest
  - add: Create a new manifest with default values
  - remove: Remove a manifest from the project`,
		Aliases: []string{"m"},
	}

	// Register subcommands
	cmd.AddCommand(NewListCommand())
	cmd.AddCommand(NewGetCommand())
	cmd.AddCommand(NewAddCommand())
	cmd.AddCommand(NewRemoveCommand())

	return cmd
}

// NewListCommand creates the list subcommand
func NewListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all manifests",
		Long: `List all model manifests in the project.

Shows all Go model files in the app/manifests directory.

Example:
  gometa manifest list
  gometa m list`,
		Aliases: []string{"ls"},
		RunE:    runList,
	}
}

// NewGetCommand creates the get subcommand
func NewGetCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "get <name>",
		Short: "Get details of a specific manifest",
		Long: `Display the contents and details of a specific manifest.

Example:
  gometa manifest get User
  gometa m get Post`,
		Args: cobra.ExactArgs(1),
		RunE: runGet,
	}
}

// NewAddCommand creates the add subcommand
func NewAddCommand() *cobra.Command {
	var description string
	var resource string
	var policy string

	cmd := &cobra.Command{
		Use:   "add <name>",
		Short: "Create a new manifest with default values",
		Long: `Create a new model manifest file with default structure and fields.

The manifest will include:
  - Basic CRUD fields (ID, CreatedAt, UpdatedAt)
  - GoMeta annotations (@gometa:model, @http:resource, @policy:role)
  - Placeholder fields you can customize

Example:
  gometa manifest add Product
  gometa manifest add Product --resource=/products --policy=admin
  gometa m add Order --resource=/orders`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAdd(cmd, args, description, resource, policy)
		},
	}

	cmd.Flags().StringVarP(&description, "description", "d", "", "Model description")
	cmd.Flags().StringVarP(&resource, "resource", "r", "", "HTTP resource path (e.g., /products)")
	cmd.Flags().StringVarP(&policy, "policy", "p", "", "Policy role (e.g., admin, user)")

	return cmd
}

// NewRemoveCommand creates the remove subcommand
func NewRemoveCommand() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove a manifest from the project",
		Long: `Remove a model manifest file from the project.

This will delete the manifest file from app/manifests directory.
WARNING: This action cannot be undone unless you have version control.

Example:
  gometa manifest remove Product
  gometa manifest remove Product --force  # Skip confirmation
  gometa m remove Order`,
		Aliases: []string{"rm", "delete"},
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRemove(cmd, args, force)
		},
	}

	cmd.Flags().BoolVarP(&force, "force", "f", false, "Skip confirmation prompt")

	return cmd
}

// runList lists all manifests
func runList(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadWithDefaults()
	if err != nil {
		return fmt.Errorf("failed to load config: %w (make sure you're in a GoMeta project directory)", err)
	}

	manifestsPath := cfg.Paths.Models
	if !filepath.IsAbs(manifestsPath) {
		manifestsPath = filepath.Join(".", manifestsPath)
	}

	// Check if directory exists
	if _, err := os.Stat(manifestsPath); os.IsNotExist(err) {
		fmt.Printf("No manifests directory found at: %s\n", manifestsPath)
		fmt.Println("\nCreate your first manifest with:")
		fmt.Println("  gometa manifest add <ModelName>")
		return nil
	}

	// Read directory
	entries, err := os.ReadDir(manifestsPath)
	if err != nil {
		return fmt.Errorf("failed to read manifests directory: %w", err)
	}

	// Filter .go files
	var manifests []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") {
			// Remove .go extension for display
			name := strings.TrimSuffix(entry.Name(), ".go")
			manifests = append(manifests, name)
		}
	}

	if len(manifests) == 0 {
		fmt.Println("No manifests found.")
		fmt.Println("\nCreate your first manifest with:")
		fmt.Println("  gometa manifest add <ModelName>")
		return nil
	}

	fmt.Printf("\n📋 Manifests in %s:\n\n", manifestsPath)
	for i, name := range manifests {
		fmt.Printf("  %d. %s\n", i+1, name)
	}
	fmt.Printf("\nTotal: %d manifest(s)\n\n", len(manifests))

	return nil
}

// runGet displays a specific manifest
func runGet(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadWithDefaults()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	manifestName := args[0]
	fileName := toSnakeCase(manifestName) + ".go"
	filePath := filepath.Join(cfg.Paths.Models, fileName)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("manifest '%s' not found at: %s", manifestName, filePath)
	}

	// Read and display file
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read manifest: %w", err)
	}

	fmt.Printf("\n📄 Manifest: %s\n", manifestName)
	fmt.Printf("📁 Path: %s\n", filePath)
	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println(string(content))
	fmt.Println(strings.Repeat("─", 60) + "\n")

	return nil
}

// runAdd creates a new manifest with default values
func runAdd(cmd *cobra.Command, args []string, description, resource, policy string) error {
	cfg, err := config.LoadWithDefaults()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	manifestName := args[0]
	if manifestName == "" {
		return fmt.Errorf("manifest name cannot be empty")
	}

	// Generate file name
	fileName := toSnakeCase(manifestName) + ".go"
	filePath := filepath.Join(cfg.Paths.Models, fileName)

	// Check if file already exists
	if _, err := os.Stat(filePath); err == nil {
		return fmt.Errorf("manifest '%s' already exists at: %s", manifestName, filePath)
	}

	// Set defaults if not provided
	if resource == "" {
		resource = "/" + strings.ToLower(manifestName) + "s"
	}
	if policy == "" {
		policy = "admin"
	}

	// Generate manifest content
	content := generateDefaultManifest(manifestName, description, resource, policy)

	// Ensure directory exists
	manifestsDir := filepath.Dir(filePath)
	if err := os.MkdirAll(manifestsDir, 0755); err != nil {
		return fmt.Errorf("failed to create manifests directory: %w", err)
	}

	// Write file
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write manifest file: %w", err)
	}

	fmt.Printf("\n✅ Manifest '%s' created successfully!\n\n", manifestName)
	fmt.Printf("📁 Location: %s\n", filePath)
	fmt.Printf("🔗 Resource: %s\n", resource)
	fmt.Printf("🔐 Policy: %s\n\n", policy)
	fmt.Println("Next steps:")
	fmt.Println("  1. Edit the manifest to add custom fields")
	fmt.Println("  2. Run 'gometa build' to generate code")
	fmt.Printf("  3. Access your API at http://localhost:8080%s\n\n", resource)

	return nil
}

// runRemove removes a manifest
func runRemove(cmd *cobra.Command, args []string, force bool) error {
	cfg, err := config.LoadWithDefaults()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	manifestName := args[0]
	fileName := toSnakeCase(manifestName) + ".go"
	filePath := filepath.Join(cfg.Paths.Models, fileName)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("manifest '%s' not found at: %s", manifestName, filePath)
	}

	// Ask for confirmation unless --force is used
	if !force {
		fmt.Printf("⚠️  Are you sure you want to remove manifest '%s'? (y/N): ", manifestName)
		var response string
		fmt.Scanln(&response)
		response = strings.ToLower(strings.TrimSpace(response))

		if response != "y" && response != "yes" {
			fmt.Println("Operation cancelled.")
			return nil
		}
	}

	// Remove file
	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to remove manifest: %w", err)
	}

	fmt.Printf("\n✅ Manifest '%s' removed successfully!\n", manifestName)
	fmt.Printf("📁 Removed: %s\n\n", filePath)
	fmt.Println("Note: Run 'gometa build' to regenerate code without this manifest.")
	fmt.Println()

	return nil
}

// generateDefaultManifest generates a default manifest content
func generateDefaultManifest(name, description, resource, policy string) string {
	var content strings.Builder

	content.WriteString("package manifests\n\n")
	content.WriteString("import \"time\"\n\n")

	// Add description comment if provided
	if description != "" {
		content.WriteString(fmt.Sprintf("// %s - %s\n", name, description))
	} else {
		content.WriteString(fmt.Sprintf("// %s model\n", name))
	}

	// Add annotations
	content.WriteString("// @gometa:model\n")
	content.WriteString(fmt.Sprintf("// @http:resource=%s\n", resource))
	content.WriteString(fmt.Sprintf("// @policy:role=%s\n", policy))

	// Start struct
	content.WriteString(fmt.Sprintf("type %s struct {\n", name))

	// Default fields
	content.WriteString("\t// Primary key\n")
	content.WriteString("\tID        uint      `json:\"id\" gorm:\"primaryKey\"`\n\n")

	// Example custom fields
	content.WriteString("\t// TODO: Add your custom fields here\n")
	content.WriteString("\t// Example:\n")
	content.WriteString(fmt.Sprintf("\t// Name      string    `json:\"name\" gorm:\"size:255;not null\" validate:\"required,min=3,max=255\"`\n"))
	content.WriteString(fmt.Sprintf("\t// IsActive  bool      `json:\"is_active\" gorm:\"default:true\"`\n\n"))

	// Timestamp fields
	content.WriteString("\t// Timestamps\n")
	content.WriteString("\tCreatedAt time.Time `json:\"created_at\" gorm:\"autoCreateTime\"`\n")
	content.WriteString("\tUpdatedAt time.Time `json:\"updated_at\" gorm:\"autoUpdateTime\"`\n")

	// Close struct
	content.WriteString("}\n")

	return content.String()
}

// toSnakeCase converts a string to snake_case
func toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}
