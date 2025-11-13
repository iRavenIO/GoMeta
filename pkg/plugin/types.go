// Package plugin provides the plugin management system for GoMeta.
// It implements a plugin ecosystem where core modules are built-in and
// plugins are installable extensions that can be managed via CLI.
package plugin

import (
	"time"

	"github.com/kousha/gometa/core"
	"github.com/spf13/cobra"
)

// Type represents the type of plugin
type Type string

const (
	// TypeBuiltIn represents plugins that ship with GoMeta
	TypeBuiltIn Type = "built-in"
	// TypeExternal represents user-installed plugins
	TypeExternal Type = "external"
)

// Status represents the current status of a plugin
type Status string

const (
	StatusInstalled    Status = "installed"
	StatusNotInstalled Status = "not-installed"
	StatusUpdating     Status = "updating"
	StatusError        Status = "error"
)

// Plugin extends the Module interface with plugin-specific functionality
type Plugin interface {
	core.Module

	// Plugin-specific methods
	Manifest() *Manifest
	Type() Type
	Status() Status
	Install(projectPath string) error
	Uninstall(projectPath string) error
	Update() error
	GetCommands() []*cobra.Command
	GetRoutes() []RouteRegistrar
	GetPackages() []PackageExport
	GetTemplates() []string
	GetMigrations() []string
	Validate() error
}

// Manifest represents the plugin manifest (gometa.plugin.yaml)
type Manifest struct {
	Name          string        `yaml:"name" json:"name"`
	Version       string        `yaml:"version" json:"version"`
	Description   string        `yaml:"description" json:"description"`
	Author        string        `yaml:"author" json:"author"`
	Repository    string        `yaml:"repository" json:"repository"`
	License       string        `yaml:"license" json:"license"`
	Type          Type          `yaml:"type" json:"type"`
	Compatibility Compatibility `yaml:"compatibility" json:"compatibility"`
	Provides      Provides      `yaml:"provides" json:"provides"`
	Dependencies  []Dependency  `yaml:"dependencies" json:"dependencies"`
	Config        ConfigSchema  `yaml:"config" json:"config"`
	Hooks         Hooks         `yaml:"hooks" json:"hooks"`
}

// Compatibility defines version requirements
type Compatibility struct {
	GoMeta string `yaml:"gometa" json:"gometa"`
	Go     string `yaml:"go" json:"go"`
}

// Provides defines what the plugin provides to the system
type Provides struct {
	Packages   []PackageExport `yaml:"packages" json:"packages"`
	Commands   []CommandExport `yaml:"commands" json:"commands"`
	Routes     []RouteExport   `yaml:"routes" json:"routes"`
	Templates  []string        `yaml:"templates" json:"templates"`
	Migrations []string        `yaml:"migrations" json:"migrations"`
	Config     ConfigProvision `yaml:"config" json:"config"`
}

// PackageExport defines a package exported by the plugin
type PackageExport struct {
	Name string `yaml:"name" json:"name"`
	Path string `yaml:"path" json:"path"`
}

// CommandExport defines a CLI command exported by the plugin
type CommandExport struct {
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description" json:"description"`
}

// RouteExport defines HTTP routes exported by the plugin
type RouteExport struct {
	Prefix string `yaml:"prefix" json:"prefix"`
	File   string `yaml:"file" json:"file"`
}

// ConfigProvision defines configuration provided by the plugin
type ConfigProvision struct {
	File     string   `yaml:"file" json:"file"`
	Required []string `yaml:"required" json:"required"`
	Optional []string `yaml:"optional" json:"optional"`
}

// Dependency represents a plugin dependency
type Dependency struct {
	Package string `yaml:"package" json:"package"`
	Version string `yaml:"version" json:"version"`
}

// ConfigSchema defines the plugin's configuration schema
type ConfigSchema struct {
	File     string                 `yaml:"file" json:"file"`
	Required []string               `yaml:"required" json:"required"`
	Optional []string               `yaml:"optional" json:"optional"`
	Defaults map[string]interface{} `yaml:"defaults" json:"defaults"`
}

// Hooks defines lifecycle hooks for the plugin
type Hooks struct {
	PreInstall    []Hook `yaml:"pre_install" json:"pre_install"`
	PostInstall   []Hook `yaml:"post_install" json:"post_install"`
	PreUninstall  []Hook `yaml:"pre_uninstall" json:"pre_uninstall"`
	PostUninstall []Hook `yaml:"post_uninstall" json:"post_uninstall"`
	PreUpdate     []Hook `yaml:"pre_update" json:"pre_update"`
	PostUpdate    []Hook `yaml:"post_update" json:"post_update"`
}

// Hook represents a lifecycle hook
type Hook struct {
	Run     string `yaml:"run" json:"run"`         // Command to run
	Message string `yaml:"message" json:"message"` // Message to display
}

// RouteRegistrar is a function that registers routes with the Echo server
type RouteRegistrar func(e interface{}) error

// PluginsManifest represents the project's plugins.yaml file
type PluginsManifest struct {
	Version string         `yaml:"version" json:"version"`
	Plugins []PluginConfig `yaml:"plugins" json:"plugins"`
}

// PluginConfig represents a plugin configuration in plugins.yaml
type PluginConfig struct {
	Name        string                 `yaml:"name" json:"name"`
	Version     string                 `yaml:"version" json:"version"`
	Type        Type                   `yaml:"type" json:"type"`
	Source      string                 `yaml:"source,omitempty" json:"source,omitempty"`
	Enabled     bool                   `yaml:"enabled" json:"enabled"`
	InstalledAt *time.Time             `yaml:"installed_at,omitempty" json:"installed_at,omitempty"`
	Config      map[string]interface{} `yaml:"config,omitempty" json:"config,omitempty"`
}

// PluginError represents a plugin-specific error
type PluginError struct {
	Plugin  string
	Op      string
	Message string
	Err     error
}

func (e *PluginError) Error() string {
	if e.Err != nil {
		return "plugin " + e.Plugin + " " + e.Op + ": " + e.Message + ": " + e.Err.Error()
	}
	return "plugin " + e.Plugin + " " + e.Op + ": " + e.Message
}

func (e *PluginError) Unwrap() error {
	return e.Err
}

// NewPluginError creates a new plugin error
func NewPluginError(plugin, op, message string, err error) *PluginError {
	return &PluginError{
		Plugin:  plugin,
		Op:      op,
		Message: message,
		Err:     err,
	}
}
