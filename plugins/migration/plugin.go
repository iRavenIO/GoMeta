package migration

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/context"
	"github.com/kousha/gometa/internal/logger"
	"github.com/kousha/gometa/pkg/plugin"
	"github.com/spf13/cobra"
)

// MigrationPlugin implements database migration functionality
type MigrationPlugin struct {
	*core.BaseModule
	manifest *plugin.Manifest
	logger   logger.Logger
	config   MigrationConfig
	db       *sql.DB
}

// MigrationConfig represents the migration plugin configuration
type MigrationConfig struct {
	Database struct {
		Driver string `yaml:"driver"`
		DSN    string `yaml:"dsn"`
	} `yaml:"database"`
	MigrationsPath  string `yaml:"migrations_path"`
	MigrationsTable string `yaml:"migrations_table"`
	AutoMigrate     bool   `yaml:"auto_migrate"`
	Verbose         bool   `yaml:"verbose"`
}

// New creates a new migration plugin instance
func New(logger logger.Logger) plugin.Plugin {
	manifest := &plugin.Manifest{
		Name:        "migration",
		Version:     "1.0.0",
		Description: "Database migration management system for GoMeta applications",
		Author:      "GoMeta Team",
		Repository:  "github.com/kousha/gometa/plugins/migration",
		License:     "MIT",
		Type:        plugin.TypeBuiltIn,
		Compatibility: plugin.Compatibility{
			GoMeta: ">=2.0.0 <3.0.0",
			Go:     ">=1.21",
		},
		Provides: plugin.Provides{
			Packages: []plugin.PackageExport{
				{Name: "migration", Path: "pkg/migration"},
				{Name: "migration/driver", Path: "pkg/driver"},
			},
			Commands: []plugin.CommandExport{
				{Name: "make:migration", Description: "Create a new migration file"},
				{Name: "migrate", Description: "Run database migrations"},
				{Name: "migrate:up", Description: "Run pending migrations"},
				{Name: "migrate:down", Description: "Rollback migrations"},
				{Name: "migrate:status", Description: "Show migration status"},
				{Name: "migrate:reset", Description: "Reset all migrations"},
				{Name: "migrate:fresh", Description: "Drop all tables and re-run migrations"},
			},
			Templates: []string{"migration/*.tmpl", "seeder/*.tmpl"},
		},
		Dependencies: []plugin.Dependency{
			{Package: "github.com/golang-migrate/migrate/v4", Version: "v4.16.2"},
			{Package: "github.com/lib/pq", Version: "v1.10.9"},
			{Package: "github.com/go-sql-driver/mysql", Version: "v1.7.1"},
			{Package: "github.com/mattn/go-sqlite3", Version: "v1.14.17"},
		},
	}

	return &MigrationPlugin{
		BaseModule: core.NewBaseModule("migration").
			WithPriority(core.PriorityNormal).
			WithDependencies("parser", "generator"),
		manifest: manifest,
		logger:   logger,
		config: MigrationConfig{
			MigrationsPath:  "migrations",
			MigrationsTable: "schema_migrations",
			AutoMigrate:     false,
		},
	}
}

// Manifest returns the plugin manifest
func (p *MigrationPlugin) Manifest() *plugin.Manifest {
	return p.manifest
}

// Type returns the plugin type
func (p *MigrationPlugin) Type() plugin.Type {
	return plugin.TypeBuiltIn
}

// Status returns the plugin status
func (p *MigrationPlugin) Status() plugin.Status {
	return plugin.StatusInstalled
}

// Install installs the plugin (no-op for built-in plugins)
func (p *MigrationPlugin) Install(projectPath string) error {
	// Create migrations directory
	migrationsDir := filepath.Join(projectPath, p.config.MigrationsPath)
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		return fmt.Errorf("failed to create migrations directory: %w", err)
	}
	return nil
}

// Uninstall uninstalls the plugin (not allowed for built-in plugins)
func (p *MigrationPlugin) Uninstall(projectPath string) error {
	return plugin.NewPluginError(p.Name(), "uninstall", "cannot uninstall built-in plugin", nil)
}

// Update updates the plugin (no-op for built-in plugins)
func (p *MigrationPlugin) Update() error {
	return nil
}

// GetCommands returns CLI commands provided by the plugin
func (p *MigrationPlugin) GetCommands() []*cobra.Command {
	return []*cobra.Command{
		p.makeMakeMigrationCommand(),
		p.makeMigrateCommand(),
		p.makeMigrateUpCommand(),
		p.makeMigrateDownCommand(),
		p.makeMigrateStatusCommand(),
		p.makeMigrateResetCommand(),
		p.makeMigrateFreshCommand(),
	}
}

// makeMakeMigrationCommand creates the make:migration command
func (p *MigrationPlugin) makeMakeMigrationCommand() *cobra.Command {
	var create string
	var table string

	cmd := &cobra.Command{
		Use:   "make:migration <name>",
		Short: "Create a new migration file",
		Long: `Create a new database migration file with up and down methods.

Examples:
  gometa make:migration create_users_table
  gometa make:migration add_email_to_users --table=users
  gometa make:migration create_products_table --create=products`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			// Generate migration file
			timestamp := time.Now().Format("20060102150405")
			filename := fmt.Sprintf("%s_%s.sql", timestamp, name)
			migrationPath := filepath.Join(p.config.MigrationsPath, filename)

			var content string
			if create != "" {
				content = p.generateCreateTableMigration(create)
			} else if table != "" {
				content = p.generateAlterTableMigration(table)
			} else {
				content = p.generateGenericMigration()
			}

			// Write migration file
			if err := os.WriteFile(migrationPath, []byte(content), 0644); err != nil {
				return fmt.Errorf("failed to write migration file: %w", err)
			}

			p.logger.Info("Migration created", "file", migrationPath)
			return nil
		},
	}

	cmd.Flags().StringVar(&create, "create", "", "Create a new table with the given name")
	cmd.Flags().StringVar(&table, "table", "", "The table to migrate")

	return cmd
}

// makeMigrateCommand creates the migrate command
func (p *MigrationPlugin) makeMigrateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "migrate",
		Short: "Run database migrations",
		Long:  "Run all pending database migrations.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return p.runMigrations("up", 0)
		},
	}
}

// makeMigrateUpCommand creates the migrate:up command
func (p *MigrationPlugin) makeMigrateUpCommand() *cobra.Command {
	var steps int

	cmd := &cobra.Command{
		Use:   "migrate:up",
		Short: "Run pending migrations",
		Long:  "Run the next batch of pending migrations.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return p.runMigrations("up", steps)
		},
	}

	cmd.Flags().IntVar(&steps, "step", 0, "Number of migrations to run")

	return cmd
}

// makeMigrateDownCommand creates the migrate:down command
func (p *MigrationPlugin) makeMigrateDownCommand() *cobra.Command {
	var steps int

	cmd := &cobra.Command{
		Use:   "migrate:down",
		Short: "Rollback migrations",
		Long:  "Rollback the last batch of migrations.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return p.runMigrations("down", steps)
		},
	}

	cmd.Flags().IntVar(&steps, "step", 1, "Number of migrations to rollback")

	return cmd
}

// makeMigrateStatusCommand creates the migrate:status command
func (p *MigrationPlugin) makeMigrateStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "migrate:status",
		Short: "Show migration status",
		Long:  "Display the status of all migrations.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return p.showMigrationStatus()
		},
	}
}

// makeMigrateResetCommand creates the migrate:reset command
func (p *MigrationPlugin) makeMigrateResetCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "migrate:reset",
		Short: "Reset all migrations",
		Long:  "Rollback all database migrations.",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Print("Are you sure you want to reset all migrations? This will rollback all changes. (y/N): ")
			var response string
			fmt.Scanln(&response)

			if response != "y" && response != "Y" {
				fmt.Println("Migration reset cancelled")
				return nil
			}

			return p.resetMigrations()
		},
	}
}

// makeMigrateFreshCommand creates the migrate:fresh command
func (p *MigrationPlugin) makeMigrateFreshCommand() *cobra.Command {
	var seed bool

	cmd := &cobra.Command{
		Use:   "migrate:fresh",
		Short: "Drop all tables and re-run migrations",
		Long:  "Drop all database tables and re-run all migrations from scratch.",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Print("WARNING: This will drop all tables and data. Are you sure? (y/N): ")
			var response string
			fmt.Scanln(&response)

			if response != "y" && response != "Y" {
				fmt.Println("Migration fresh cancelled")
				return nil
			}

			if err := p.freshMigrations(); err != nil {
				return err
			}

			if seed {
				p.logger.Info("Running database seeders...")
				// Run seeders
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&seed, "seed", false, "Run database seeders after migration")

	return cmd
}

// GetRoutes returns route registrars (migration plugin doesn't provide routes)
func (p *MigrationPlugin) GetRoutes() []plugin.RouteRegistrar {
	return []plugin.RouteRegistrar{}
}

// GetPackages returns packages exported by the plugin
func (p *MigrationPlugin) GetPackages() []plugin.PackageExport {
	return p.manifest.Provides.Packages
}

// GetTemplates returns template paths provided by the plugin
func (p *MigrationPlugin) GetTemplates() []string {
	return p.manifest.Provides.Templates
}

// GetMigrations returns migration paths provided by the plugin
func (p *MigrationPlugin) GetMigrations() []string {
	// Return migrations from the migrations directory
	pattern := filepath.Join(p.config.MigrationsPath, "*.sql")
	matches, _ := filepath.Glob(pattern)
	return matches
}

// Validate validates the plugin configuration
func (p *MigrationPlugin) Validate() error {
	if p.config.Database.Driver == "" {
		return fmt.Errorf("database driver is required")
	}
	if p.config.Database.DSN == "" {
		return fmt.Errorf("database DSN is required")
	}
	return nil
}

// Process executes the plugin's processing logic
func (p *MigrationPlugin) Process(ctx *context.Context) error {
	// Check if migration generation was requested
	if migrationName, ok := ctx.Get("migration_name"); ok {
		p.logger.Debug("Generating migration", "name", migrationName)
		return p.generateMigration(ctx)
	}

	// Check if auto-migrate is enabled
	if p.config.AutoMigrate {
		p.logger.Info("Running auto-migration")
		return p.runMigrations("up", 0)
	}

	return nil
}

// generateMigration generates a new migration file
func (p *MigrationPlugin) generateMigration(ctx *context.Context) error {
	migrationPath, _ := ctx.Get("migration_path")
	migrationType, _ := ctx.Get("migration_type")
	tableName, _ := ctx.Get("table_name")

	var content string

	switch migrationType {
	case "create":
		content = p.generateCreateTableMigration(tableName.(string))
	case "alter":
		content = p.generateAlterTableMigration(tableName.(string))
	default:
		content = p.generateGenericMigration()
	}

	// Write migration file
	if err := os.WriteFile(migrationPath.(string), []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write migration file: %w", err)
	}

	return nil
}

// generateCreateTableMigration generates a create table migration
func (p *MigrationPlugin) generateCreateTableMigration(tableName string) string {
	return fmt.Sprintf(`-- Create %s table
-- Generated by GoMeta Migration Plugin

-- Up Migration
CREATE TABLE IF NOT EXISTS %s (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create updated_at trigger
CREATE TRIGGER update_%s_updated_at
    BEFORE UPDATE ON %s
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Down Migration
DROP TABLE IF EXISTS %s CASCADE;
`, tableName, tableName, tableName, tableName, tableName)
}

// generateAlterTableMigration generates an alter table migration
func (p *MigrationPlugin) generateAlterTableMigration(tableName string) string {
	return fmt.Sprintf(`-- Alter %s table
-- Generated by GoMeta Migration Plugin

-- Up Migration
ALTER TABLE %s
    ADD COLUMN new_column VARCHAR(255);

-- Down Migration
ALTER TABLE %s
    DROP COLUMN IF EXISTS new_column;
`, tableName, tableName, tableName)
}

// generateGenericMigration generates a generic migration template
func (p *MigrationPlugin) generateGenericMigration() string {
	return `-- Migration
-- Generated by GoMeta Migration Plugin

-- Up Migration
-- Add your up migration SQL here

-- Down Migration
-- Add your down migration SQL here
`
}

// Migration execution methods (simplified implementations)

func (p *MigrationPlugin) runMigrations(direction string, steps int) error {
	p.logger.Info("Running migrations", "direction", direction, "steps", steps)
	// Implementation would use golang-migrate/migrate library
	return nil
}

func (p *MigrationPlugin) showMigrationStatus() error {
	p.logger.Info("Showing migration status")
	// Implementation would query migration table and list files
	return nil
}

func (p *MigrationPlugin) resetMigrations() error {
	p.logger.Info("Resetting all migrations")
	// Implementation would rollback all migrations
	return nil
}

func (p *MigrationPlugin) freshMigrations() error {
	p.logger.Info("Running fresh migrations")
	// Implementation would drop all tables and re-run migrations
	return nil
}

// Init initializes the migration plugin
func (p *MigrationPlugin) Init(ctx *context.Context) error {
	p.logger.Debug("Initializing migration plugin")

	// Load configuration if available
	if config, ok := ctx.Get("migration_config"); ok {
		if cfg, ok := config.(MigrationConfig); ok {
			p.config = cfg
		}
	}

	return p.Validate()
}

// Shutdown performs cleanup for the migration plugin
func (p *MigrationPlugin) Shutdown(ctx *context.Context) error {
	p.logger.Debug("Shutting down migration plugin")

	// Close database connection if open
	if p.db != nil {
		return p.db.Close()
	}

	return nil
}
