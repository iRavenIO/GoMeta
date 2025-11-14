package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fatih/color"
	"github.com/kousha/gometa/internal/config"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// NewStatusCommand creates the status command
func NewStatusCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show project status and health",
		Long: `Display comprehensive status information about your GoMeta project including:
  - Project configuration
  - Applications
  - Models/manifests
  - Generated files
  - Build status`,
		Example: `  # Show project status
  gometa status

  # Show status with verbose output
  gometa status --verbose`,
		RunE: func(cmd *cobra.Command, args []string) error {
			verbose, _ := cmd.Flags().GetBool("verbose")
			return runStatus(verbose)
		},
	}

	cmd.Flags().BoolP("verbose", "v", false, "Show detailed status information")

	return cmd
}

func runStatus(verbose bool) error {
	// Load config
	cfgPath := viper.GetString("config")
	if cfgPath == "" {
		cfgPath = "gometa.yaml"
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Header
	printHeader("📊 GoMeta Project Status")
	fmt.Println()

	// Project Info
	printSection("Project Information")
	printKeyValue("Name", cfg.Project.Name)
	printKeyValue("Module", cfg.Project.Module)
	printKeyValue("Root", cfg.Project.Root)
	printKeyValue("Config", cfgPath)
	fmt.Println()

	// Applications
	printSection("Applications")
	if len(cfg.Apps) == 0 {
		printWarning("No applications defined")
	} else {
		for _, app := range cfg.Apps {
			fmt.Printf("  • %s", color.CyanString(app.Name))
			if app.Description != "" {
				fmt.Printf(" - %s", app.Description)
			}
			fmt.Println()
			if verbose {
				fmt.Printf("    Path: %s\n", app.Path)
				if len(app.Domains) > 0 {
					fmt.Printf("    Domains: %s\n", strings.Join(app.Domains, ", "))
				}
			}
		}
	}
	fmt.Println()

	// Models/Manifests
	printSection("Models & Manifests")
	manifestCount, manifestFiles := scanManifests(cfg.Paths.Models)
	if manifestCount == 0 {
		printWarning("No manifests found")
	} else {
		printSuccess(fmt.Sprintf("Found %d manifest(s)", manifestCount))
		if verbose {
			for _, file := range manifestFiles {
				fmt.Printf("  • %s\n", file)
			}
		}
	}
	fmt.Println()

	// Generated Files
	printSection("Generated Code")
	if _, err := os.Stat(cfg.Paths.Generated); os.IsNotExist(err) {
		printWarning("No generated code found (run 'gometa build')")
	} else {
		domainCount := countDomains(cfg.Paths.Generated)
		if domainCount == 0 {
			printWarning("Generated directory exists but is empty")
		} else {
			printSuccess(fmt.Sprintf("Generated code for %d domain(s)", domainCount))
			if verbose {
				domains := listDomains(cfg.Paths.Generated)
				for _, domain := range domains {
					files := countFilesInDomain(filepath.Join(cfg.Paths.Generated, domain))
					fmt.Printf("  • %s (%d files)\n", color.CyanString(domain), files)
				}
			}
		}
	}
	fmt.Println()

	// Database
	printSection("Database")
	printKeyValue("Dialect", cfg.Database.Dialect)

	// Migrations
	migrationsPath := "./database/migrations"
	if cfg.Modules.Generator != nil && cfg.Modules.Generator.Config != nil {
		if path, ok := cfg.Modules.Generator.Config["migrations_path"].(string); ok {
			migrationsPath = path
		}
	}
	migrationCount := countMigrations(migrationsPath)
	if migrationCount > 0 {
		printKeyValue("Migrations", fmt.Sprintf("%d migration(s) found", migrationCount))
	} else {
		printKeyValue("Migrations", "No migrations found")
	}
	fmt.Println()

	// Modules Status
	printSection("Modules")
	printModuleStatus("Parser", cfg.Modules.Parser)
	printModuleStatus("Generator", cfg.Modules.Generator)
	printModuleStatus("Builder", cfg.Modules.Builder)
	fmt.Println()

	// Get domain count for health calculation
	domainCount := countDomains(cfg.Paths.Generated)

	// Health Summary
	printSection("Health Summary")
	health := calculateHealth(cfg, manifestCount, domainCount)
	if health >= 80 {
		printSuccess(fmt.Sprintf("Project health: %d%% - Excellent! ✨", health))
	} else if health >= 50 {
		color.Yellow("  Project health: %d%% - Good, but could be improved", health)
	} else {
		color.Red("  Project health: %d%% - Needs attention", health)
	}

	if health < 100 {
		fmt.Println()
		printSection("Suggestions")
		if manifestCount == 0 {
			fmt.Println("  • Add models with: gometa application manifest add <ModelName>")
		}
		if domainCount == 0 {
			fmt.Println("  • Generate code with: gometa build")
		}
		if migrationCount == 0 && domainCount > 0 {
			fmt.Println("  • Migrations will be generated on next build")
		}
	}

	return nil
}

func scanManifests(path string) (int, []string) {
	var files []string
	count := 0

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return 0, files
	}

	filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if filepath.Ext(p) == ".go" && !strings.HasSuffix(p, "_test.go") {
			relPath, _ := filepath.Rel(path, p)
			files = append(files, relPath)
			count++
		}
		return nil
	})

	return count, files
}

func countDomains(path string) int {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return 0
	}

	count := 0
	filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() && p != path && filepath.Dir(p) == path {
			count++
		}
		return nil
	})

	return count
}

func listDomains(path string) []string {
	var domains []string
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return domains
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return domains
	}

	for _, entry := range entries {
		if entry.IsDir() {
			domains = append(domains, entry.Name())
		}
	}

	return domains
}

func countFilesInDomain(path string) int {
	count := 0
	filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if filepath.Ext(p) == ".go" {
			count++
		}
		return nil
	})
	return count
}

func countMigrations(path string) int {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return 0
	}

	count := 0
	filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if strings.HasSuffix(p, ".sql") {
			count++
		}
		return nil
	})

	return count
}

func printModuleStatus(name string, module *config.ModuleConfig) {
	if module == nil {
		fmt.Printf("  • %s: %s\n", name, color.RedString("disabled"))
		return
	}

	if module.Enabled {
		fmt.Printf("  • %s: %s\n", name, color.GreenString("enabled"))
	} else {
		fmt.Printf("  • %s: %s\n", name, color.YellowString("disabled"))
	}
}

func calculateHealth(cfg *config.Config, manifestCount, domainCount int) int {
	health := 0

	// Config exists and valid: 20%
	if cfg != nil {
		health += 20
	}

	// Has manifests: 25%
	if manifestCount > 0 {
		health += 25
	}

	// Has generated code: 25%
	if domainCount > 0 {
		health += 25
	}

	// Has applications: 15%
	if len(cfg.Apps) > 0 {
		health += 15
	}

	// Modules enabled: 15%
	enabled := 0
	if cfg.Modules.Parser != nil && cfg.Modules.Parser.Enabled {
		enabled++
	}
	if cfg.Modules.Generator != nil && cfg.Modules.Generator.Enabled {
		enabled++
	}
	if cfg.Modules.Builder != nil && cfg.Modules.Builder.Enabled {
		enabled++
	}
	health += (enabled * 5)

	return health
}

func printHeader(text string) {
	color.New(color.Bold, color.FgCyan).Println(text)
}

func printSection(title string) {
	color.New(color.Bold, color.FgWhite).Printf("━━━ %s\n", title)
}

func printKeyValue(key, value string) {
	fmt.Printf("  • %s: %s\n", color.WhiteString(key), color.CyanString(value))
}

func printSuccess(message string) {
	fmt.Printf("  %s %s\n", color.GreenString("✓"), message)
}

func printWarning(message string) {
	fmt.Printf("  %s %s\n", color.YellowString("⚠"), message)
}
