package plugin

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/context"
	"github.com/kousha/gometa/internal/logger"
	"github.com/spf13/cobra"
)

// ExternalPlugin represents an external (user-installed) plugin
type ExternalPlugin struct {
	*core.BaseModule
	manifest    *Manifest
	pluginPath  string
	status      Status
	logger      logger.Logger
	commands    []*cobra.Command
	routes      []RouteRegistrar
}

// NewExternalPlugin creates a new external plugin instance
func NewExternalPlugin(manifest *Manifest, pluginPath string, log logger.Logger) (Plugin, error) {
	if manifest == nil {
		return nil, fmt.Errorf("manifest is required")
	}

	plugin := &ExternalPlugin{
		BaseModule: core.NewBaseModule(manifest.Name).
			WithPriority(core.PriorityNormal),
		manifest:   manifest,
		pluginPath: pluginPath,
		status:     StatusNotInstalled,
		logger:     log,
		commands:   []*cobra.Command{},
		routes:     []RouteRegistrar{},
	}

	// Set dependencies if specified
	if len(manifest.Dependencies) > 0 {
		deps := make([]string, 0, len(manifest.Dependencies))
		for _, dep := range manifest.Dependencies {
			// Extract module name from package path
			parts := strings.Split(dep.Package, "/")
			if len(parts) > 0 {
				deps = append(deps, parts[len(parts)-1])
			}
		}
		plugin.BaseModule = plugin.BaseModule.WithDependencies(deps...)
	}

	return plugin, nil
}

// Manifest returns the plugin manifest
func (p *ExternalPlugin) Manifest() *Manifest {
	return p.manifest
}

// Type returns the plugin type
func (p *ExternalPlugin) Type() Type {
	return TypeExternal
}

// Status returns the plugin status
func (p *ExternalPlugin) Status() Status {
	return p.status
}

// Install installs the plugin to the project
func (p *ExternalPlugin) Install(projectPath string) error {
	p.logger.Info("Installing plugin", "name", p.Name(), "version", p.manifest.Version)

	// Copy packages
	if err := p.installPackages(projectPath); err != nil {
		return fmt.Errorf("failed to install packages: %w", err)
	}

	// Copy templates
	if err := p.installTemplates(projectPath); err != nil {
		return fmt.Errorf("failed to install templates: %w", err)
	}

	// Copy migrations
	if err := p.installMigrations(projectPath); err != nil {
		return fmt.Errorf("failed to install migrations: %w", err)
	}

	// Copy config
	if err := p.installConfig(projectPath); err != nil {
		return fmt.Errorf("failed to install config: %w", err)
	}

	// Load commands
	if err := p.loadCommands(); err != nil {
		return fmt.Errorf("failed to load commands: %w", err)
	}

	// Load routes
	if err := p.loadRoutes(); err != nil {
		return fmt.Errorf("failed to load routes: %w", err)
	}

	p.status = StatusInstalled
	p.logger.Info("Plugin installed successfully", "name", p.Name())
	return nil
}

// Uninstall removes the plugin from the project
func (p *ExternalPlugin) Uninstall(projectPath string) error {
	p.logger.Info("Uninstalling plugin", "name", p.Name())

	// Remove symlinks/packages
	if err := p.uninstallPackages(projectPath); err != nil {
		p.logger.Warn("Failed to uninstall packages", "error", err)
	}

	// Note: We don't remove templates, migrations, or config as they may have been modified

	p.status = StatusNotInstalled
	p.logger.Info("Plugin uninstalled successfully", "name", p.Name())
	return nil
}

// Update updates the plugin
func (p *ExternalPlugin) Update() error {
	p.status = StatusUpdating
	defer func() {
		p.status = StatusInstalled
	}()

	// Update logic would be implemented here
	// This might involve re-downloading the plugin and updating files

	return nil
}

// GetCommands returns CLI commands provided by the plugin
func (p *ExternalPlugin) GetCommands() []*cobra.Command {
	return p.commands
}

// GetRoutes returns route registrars provided by the plugin
func (p *ExternalPlugin) GetRoutes() []RouteRegistrar {
	return p.routes
}

// GetPackages returns packages exported by the plugin
func (p *ExternalPlugin) GetPackages() []PackageExport {
	return p.manifest.Provides.Packages
}

// GetTemplates returns template paths provided by the plugin
func (p *ExternalPlugin) GetTemplates() []string {
	return p.manifest.Provides.Templates
}

// GetMigrations returns migration paths provided by the plugin
func (p *ExternalPlugin) GetMigrations() []string {
	return p.manifest.Provides.Migrations
}

// Validate validates the plugin configuration
func (p *ExternalPlugin) Validate() error {
	// Validate required configuration
	if p.manifest.Config.Required != nil {
		// TODO: Check if required config values are present
	}

	// Validate plugin structure
	requiredDirs := []string{"pkg", "templates"}
	for _, dir := range requiredDirs {
		path := filepath.Join(p.pluginPath, dir)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			p.logger.Debug("Optional directory not found", "path", path)
		}
	}

	return nil
}

// Process executes the plugin's main logic
func (p *ExternalPlugin) Process(ctx *context.Context) error {
	// External plugins typically don't have processing logic
	// They provide packages, templates, commands, etc.
	return nil
}

// installPackages installs plugin packages to the project
func (p *ExternalPlugin) installPackages(projectPath string) error {
	if len(p.manifest.Provides.Packages) == 0 {
		return nil
	}

	targetPkgPath := filepath.Join(projectPath, "app", "pkg")
	if err := os.MkdirAll(targetPkgPath, 0755); err != nil {
		return fmt.Errorf("failed to create pkg directory: %w", err)
	}

	for _, pkg := range p.manifest.Provides.Packages {
		sourcePath := filepath.Join(p.pluginPath, pkg.Path)
		targetPath := filepath.Join(targetPkgPath, pkg.Name)

		// Check if source exists
		if _, err := os.Stat(sourcePath); os.IsNotExist(err) {
			p.logger.Warn("Package source not found", "package", pkg.Name, "path", sourcePath)
			continue
		}

		// Create symlink
		if err := os.Symlink(sourcePath, targetPath); err != nil {
			// If symlink fails, try copying
			if err := copyDir(sourcePath, targetPath); err != nil {
				return fmt.Errorf("failed to install package %s: %w", pkg.Name, err)
			}
		}

		p.logger.Debug("Installed package", "name", pkg.Name)
	}

	return nil
}

// uninstallPackages removes plugin packages from the project
func (p *ExternalPlugin) uninstallPackages(projectPath string) error {
	targetPkgPath := filepath.Join(projectPath, "app", "pkg")

	for _, pkg := range p.manifest.Provides.Packages {
		targetPath := filepath.Join(targetPkgPath, pkg.Name)

		// Check if it's a symlink
		if info, err := os.Lstat(targetPath); err == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				// Remove symlink
				if err := os.Remove(targetPath); err != nil {
					p.logger.Warn("Failed to remove package symlink", "package", pkg.Name, "error", err)
				} else {
					p.logger.Debug("Removed package", "name", pkg.Name)
				}
			}
		}
	}

	return nil
}

// installTemplates copies plugin templates to the project
func (p *ExternalPlugin) installTemplates(projectPath string) error {
	if len(p.manifest.Provides.Templates) == 0 {
		return nil
	}

	targetTemplatePath := filepath.Join(projectPath, "templates", "plugins", p.Name())
	if err := os.MkdirAll(targetTemplatePath, 0755); err != nil {
		return fmt.Errorf("failed to create template directory: %w", err)
	}

	for _, templatePattern := range p.manifest.Provides.Templates {
		// Find matching template files
		sourcePath := filepath.Join(p.pluginPath, "templates")
		matches, err := filepath.Glob(filepath.Join(sourcePath, templatePattern))
		if err != nil {
			return fmt.Errorf("failed to find templates: %w", err)
		}

		for _, match := range matches {
			relPath, _ := filepath.Rel(sourcePath, match)
			targetPath := filepath.Join(targetTemplatePath, relPath)

			// Create target directory
			targetDir := filepath.Dir(targetPath)
			if err := os.MkdirAll(targetDir, 0755); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}

			// Copy template file
			if err := copyFile(match, targetPath); err != nil {
				return fmt.Errorf("failed to copy template %s: %w", relPath, err)
			}

			p.logger.Debug("Installed template", "path", relPath)
		}
	}

	return nil
}

// installMigrations copies plugin migrations to the project
func (p *ExternalPlugin) installMigrations(projectPath string) error {
	if len(p.manifest.Provides.Migrations) == 0 {
		return nil
	}

	targetMigrationPath := filepath.Join(projectPath, "migrations", "plugins", p.Name())
	if err := os.MkdirAll(targetMigrationPath, 0755); err != nil {
		return fmt.Errorf("failed to create migration directory: %w", err)
	}

	for _, migrationPattern := range p.manifest.Provides.Migrations {
		// Find matching migration files
		sourcePath := filepath.Join(p.pluginPath, "migrations")
		matches, err := filepath.Glob(filepath.Join(sourcePath, migrationPattern))
		if err != nil {
			return fmt.Errorf("failed to find migrations: %w", err)
		}

		for _, match := range matches {
			relPath, _ := filepath.Rel(sourcePath, match)
			targetPath := filepath.Join(targetMigrationPath, relPath)

			// Copy migration file
			if err := copyFile(match, targetPath); err != nil {
				return fmt.Errorf("failed to copy migration %s: %w", relPath, err)
			}

			p.logger.Debug("Installed migration", "path", relPath)
		}
	}

	return nil
}

// installConfig copies plugin configuration to the project
func (p *ExternalPlugin) installConfig(projectPath string) error {
	if p.manifest.Provides.Config.File == "" {
		return nil
	}

	sourceConfig := filepath.Join(p.pluginPath, p.manifest.Provides.Config.File)
	targetConfig := filepath.Join(projectPath, "app", "config", p.Name()+".yaml")

	// Check if config already exists
	if _, err := os.Stat(targetConfig); err == nil {
		p.logger.Debug("Config already exists, skipping", "path", targetConfig)
		return nil
	}

	// Create config directory
	configDir := filepath.Dir(targetConfig)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Copy config file
	if err := copyFile(sourceConfig, targetConfig); err != nil {
		return fmt.Errorf("failed to copy config: %w", err)
	}

	p.logger.Debug("Installed config", "path", targetConfig)
	return nil
}

// loadCommands loads CLI commands from the plugin
func (p *ExternalPlugin) loadCommands() error {
	// TODO: Implement dynamic command loading
	// This would involve loading Go code or using a plugin system
	return nil
}

// loadRoutes loads HTTP routes from the plugin
func (p *ExternalPlugin) loadRoutes() error {
	// TODO: Implement dynamic route loading
	// This would involve loading Go code or using a plugin system
	return nil
}

// Helper functions

// copyFile copies a file from source to destination
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}

	// Copy file permissions
	sourceInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	return os.Chmod(dst, sourceInfo.Mode())
}

// copyDir recursively copies a directory
func copyDir(src, dst string) error {
	// Get source directory info
	sourceInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	// Create destination directory
	if err := os.MkdirAll(dst, sourceInfo.Mode()); err != nil {
		return err
	}

	// Read source directory
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		sourcePath := filepath.Join(src, entry.Name())
		destPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			// Recursively copy subdirectory
			if err := copyDir(sourcePath, destPath); err != nil {
				return err
			}
		} else {
			// Copy file
			if err := copyFile(sourcePath, destPath); err != nil {
				return err
			}
		}
	}

	return nil
}