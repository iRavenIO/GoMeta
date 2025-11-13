package plugin

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// LoadManifest loads a plugin manifest from a YAML file
func LoadManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest: %w", err)
	}

	var manifest Manifest
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("failed to parse manifest: %w", err)
	}

	// Validate required fields
	if manifest.Name == "" {
		return nil, fmt.Errorf("manifest missing required field: name")
	}
	if manifest.Version == "" {
		return nil, fmt.Errorf("manifest missing required field: version")
	}

	return &manifest, nil
}

// SaveManifest saves a plugin manifest to a YAML file
func SaveManifest(path string, manifest *Manifest) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Marshal to YAML
	data, err := yaml.Marshal(manifest)
	if err != nil {
		return fmt.Errorf("failed to marshal manifest: %w", err)
	}

	// Write to file
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write manifest: %w", err)
	}

	return nil
}

// LoadPluginsManifest loads the project's plugins.yaml file
func LoadPluginsManifest(path string) (*PluginsManifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var manifest PluginsManifest
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("failed to parse plugins manifest: %w", err)
	}

	// Set default version if not specified
	if manifest.Version == "" {
		manifest.Version = "1.0"
	}

	return &manifest, nil
}

// SavePluginsManifest saves the project's plugins.yaml file
func SavePluginsManifest(path string, manifest *PluginsManifest) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Add header comment
	header := `# GoMeta Plugins Manifest
# This file tracks all installed plugins and their configurations
# DO NOT EDIT MANUALLY - Use 'gometa plugin' commands instead

`

	// Marshal to YAML
	data, err := yaml.Marshal(manifest)
	if err != nil {
		return fmt.Errorf("failed to marshal plugins manifest: %w", err)
	}

	// Combine header and YAML content
	content := []byte(header)
	content = append(content, data...)

	// Write to file
	if err := os.WriteFile(path, content, 0644); err != nil {
		return fmt.Errorf("failed to write plugins manifest: %w", err)
	}

	return nil
}

// IsNotExist returns true if the error indicates a file doesn't exist
func IsNotExist(err error) bool {
	return os.IsNotExist(err)
}

// ValidateManifest validates a plugin manifest for completeness and correctness
func ValidateManifest(manifest *Manifest) error {
	if manifest == nil {
		return fmt.Errorf("manifest is nil")
	}

	// Required fields
	if manifest.Name == "" {
		return fmt.Errorf("manifest missing required field: name")
	}
	if manifest.Version == "" {
		return fmt.Errorf("manifest missing required field: version")
	}
	if manifest.Description == "" {
		return fmt.Errorf("manifest missing required field: description")
	}

	// Validate version format (semantic versioning)
	// TODO: Add semantic version validation

	// Validate provides section
	if manifest.Provides.Packages != nil {
		for i, pkg := range manifest.Provides.Packages {
			if pkg.Name == "" {
				return fmt.Errorf("package %d missing name", i)
			}
			if pkg.Path == "" {
				return fmt.Errorf("package %d missing path", i)
			}
		}
	}

	if manifest.Provides.Commands != nil {
		for i, cmd := range manifest.Provides.Commands {
			if cmd.Name == "" {
				return fmt.Errorf("command %d missing name", i)
			}
		}
	}

	if manifest.Provides.Routes != nil {
		for i, route := range manifest.Provides.Routes {
			if route.Prefix == "" {
				return fmt.Errorf("route %d missing prefix", i)
			}
			if route.File == "" {
				return fmt.Errorf("route %d missing file", i)
			}
		}
	}

	// Validate dependencies
	for i, dep := range manifest.Dependencies {
		if dep.Package == "" {
			return fmt.Errorf("dependency %d missing package", i)
		}
	}

	return nil
}

// MergeManifests merges two plugin manifests, with the second taking precedence
func MergeManifests(base, override *PluginsManifest) *PluginsManifest {
	if base == nil {
		return override
	}
	if override == nil {
		return base
	}

	merged := &PluginsManifest{
		Version: override.Version,
		Plugins: make([]PluginConfig, 0),
	}

	// Create a map for quick lookup
	overrideMap := make(map[string]PluginConfig)
	for _, plugin := range override.Plugins {
		overrideMap[plugin.Name] = plugin
	}

	// Add or update plugins from base
	for _, plugin := range base.Plugins {
		if overridePlugin, exists := overrideMap[plugin.Name]; exists {
			merged.Plugins = append(merged.Plugins, overridePlugin)
			delete(overrideMap, plugin.Name)
		} else {
			merged.Plugins = append(merged.Plugins, plugin)
		}
	}

	// Add remaining plugins from override
	for _, plugin := range overrideMap {
		merged.Plugins = append(merged.Plugins, plugin)
	}

	return merged
}
