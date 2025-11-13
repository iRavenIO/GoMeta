package plugin

import (
	"fmt"
	"path/filepath"
	"sync"

	"github.com/kousha/gometa/internal/context"
	"github.com/kousha/gometa/internal/logger"
)

// Registry manages all plugins (built-in and external)
type Registry struct {
	mu          sync.RWMutex
	builtIn     map[string]Plugin       // Default plugins that ship with GoMeta
	external    map[string]Plugin       // User-installed plugins
	manifest    *PluginsManifest        // From plugins.yaml
	configs     map[string]PluginConfig // Plugin configurations indexed by name
	logger      logger.Logger
	projectPath string
}

// NewRegistry creates a new plugin registry
func NewRegistry(projectPath string, logger logger.Logger) *Registry {
	return &Registry{
		builtIn:     make(map[string]Plugin),
		external:    make(map[string]Plugin),
		configs:     make(map[string]PluginConfig),
		logger:      logger,
		projectPath: projectPath,
	}
}

// RegisterBuiltIn registers a built-in plugin
func (r *Registry) RegisterBuiltIn(plugin Plugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	manifest := plugin.Manifest()
	if manifest == nil {
		return NewPluginError(plugin.Name(), "register", "missing manifest", nil)
	}

	manifest.Type = TypeBuiltIn
	r.builtIn[manifest.Name] = plugin

	// Add default configuration if not in manifest
	if _, exists := r.configs[manifest.Name]; !exists {
		r.configs[manifest.Name] = PluginConfig{
			Name:    manifest.Name,
			Version: manifest.Version,
			Type:    TypeBuiltIn,
			Enabled: true, // Built-in plugins are enabled by default
		}
	}

	r.logger.Debug("Registered built-in plugin", "name", manifest.Name, "version", manifest.Version)
	return nil
}

// RegisterExternal registers an external plugin
func (r *Registry) RegisterExternal(plugin Plugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	manifest := plugin.Manifest()
	if manifest == nil {
		return NewPluginError(plugin.Name(), "register", "missing manifest", nil)
	}

	manifest.Type = TypeExternal
	r.external[manifest.Name] = plugin

	r.logger.Debug("Registered external plugin", "name", manifest.Name, "version", manifest.Version)
	return nil
}

// Get retrieves a plugin by name
func (r *Registry) Get(name string) (Plugin, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Check built-in plugins first
	if plugin, ok := r.builtIn[name]; ok {
		return plugin, true
	}

	// Then check external plugins
	if plugin, ok := r.external[name]; ok {
		return plugin, true
	}

	return nil, false
}

// GetAll returns all registered plugins
func (r *Registry) GetAll() []Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	plugins := make([]Plugin, 0, len(r.builtIn)+len(r.external))

	// Add built-in plugins
	for _, plugin := range r.builtIn {
		plugins = append(plugins, plugin)
	}

	// Add external plugins
	for _, plugin := range r.external {
		plugins = append(plugins, plugin)
	}

	return plugins
}

// GetEnabled returns all enabled plugins
func (r *Registry) GetEnabled() []Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var enabled []Plugin

	// Check built-in plugins
	for name, plugin := range r.builtIn {
		if config, ok := r.configs[name]; ok && config.Enabled {
			enabled = append(enabled, plugin)
		}
	}

	// Check external plugins
	for name, plugin := range r.external {
		if config, ok := r.configs[name]; ok && config.Enabled {
			enabled = append(enabled, plugin)
		}
	}

	return enabled
}

// IsEnabled checks if a plugin is enabled
func (r *Registry) IsEnabled(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if config, ok := r.configs[name]; ok {
		return config.Enabled
	}
	return false
}

// Enable enables a plugin
func (r *Registry) Enable(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if config, ok := r.configs[name]; ok {
		config.Enabled = true
		r.configs[name] = config
		r.logger.Info("Enabled plugin", "name", name)
		return r.saveManifest()
	}

	return NewPluginError(name, "enable", "plugin not found", nil)
}

// Disable disables a plugin
func (r *Registry) Disable(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if config, ok := r.configs[name]; ok {
		// Don't allow disabling core functionality
		if plugin, exists := r.builtIn[name]; exists {
			manifest := plugin.Manifest()
			if isCore(manifest.Name) {
				return NewPluginError(name, "disable", "cannot disable core plugin", nil)
			}
		}

		config.Enabled = false
		r.configs[name] = config
		r.logger.Info("Disabled plugin", "name", name)
		return r.saveManifest()
	}

	return NewPluginError(name, "disable", "plugin not found", nil)
}

// LoadManifest loads the plugins.yaml manifest file
func (r *Registry) LoadManifest() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	manifestPath := filepath.Join(r.projectPath, ".gometa", "plugins.yaml")
	manifest, err := LoadPluginsManifest(manifestPath)
	if err != nil {
		// If file doesn't exist, create default manifest
		if IsNotExist(err) {
			r.manifest = r.createDefaultManifest()
			return r.saveManifest()
		}
		return err
	}

	r.manifest = manifest

	// Update configs from manifest
	for _, config := range manifest.Plugins {
		r.configs[config.Name] = config
	}

	return nil
}

// SaveManifest saves the current plugin configuration to plugins.yaml
func (r *Registry) saveManifest() error {
	if r.manifest == nil {
		r.manifest = r.createDefaultManifest()
	}

	// Update manifest with current configs
	r.manifest.Plugins = make([]PluginConfig, 0, len(r.configs))
	for _, config := range r.configs {
		r.manifest.Plugins = append(r.manifest.Plugins, config)
	}

	manifestPath := filepath.Join(r.projectPath, ".gometa", "plugins.yaml")
	return SavePluginsManifest(manifestPath, r.manifest)
}

// createDefaultManifest creates a default plugins manifest
func (r *Registry) createDefaultManifest() *PluginsManifest {
	manifest := &PluginsManifest{
		Version: "1.0",
		Plugins: []PluginConfig{},
	}

	// Add built-in plugins to manifest
	for name, plugin := range r.builtIn {
		pluginManifest := plugin.Manifest()
		config := PluginConfig{
			Name:    name,
			Version: pluginManifest.Version,
			Type:    TypeBuiltIn,
			Enabled: !isOptionalBuiltIn(name), // Some built-ins start disabled
		}
		manifest.Plugins = append(manifest.Plugins, config)
		r.configs[name] = config
	}

	return manifest
}

// Remove removes an external plugin
func (r *Registry) Remove(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if it's a built-in plugin
	if _, ok := r.builtIn[name]; ok {
		return NewPluginError(name, "remove", "cannot remove built-in plugin", nil)
	}

	// Check if plugin exists
	plugin, ok := r.external[name]
	if !ok {
		return NewPluginError(name, "remove", "plugin not found", nil)
	}

	// Uninstall the plugin
	if err := plugin.Uninstall(r.projectPath); err != nil {
		return NewPluginError(name, "remove", "uninstall failed", err)
	}

	// Remove from registry
	delete(r.external, name)
	delete(r.configs, name)

	r.logger.Info("Removed plugin", "name", name)
	return r.saveManifest()
}

// InitializeAll initializes all enabled plugins
func (r *Registry) InitializeAll(ctx *context.Context) error {
	for _, plugin := range r.GetEnabled() {
		if err := plugin.Init(ctx); err != nil {
			return fmt.Errorf("failed to initialize plugin %s: %w", plugin.Name(), err)
		}
	}
	return nil
}

// ProcessAll runs the Process method on all enabled plugins
func (r *Registry) ProcessAll(ctx *context.Context) error {
	for _, plugin := range r.GetEnabled() {
		if err := plugin.Process(ctx); err != nil {
			return fmt.Errorf("failed to process plugin %s: %w", plugin.Name(), err)
		}
	}
	return nil
}

// ShutdownAll shuts down all enabled plugins
func (r *Registry) ShutdownAll(ctx *context.Context) error {
	for _, plugin := range r.GetEnabled() {
		if err := plugin.Shutdown(ctx); err != nil {
			// Log but don't fail on shutdown errors
			r.logger.Error("Plugin shutdown error", "plugin", plugin.Name(), "error", err)
		}
	}
	return nil
}

// GetConfig returns the configuration for a plugin
func (r *Registry) GetConfig(name string) (PluginConfig, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	config, ok := r.configs[name]
	return config, ok
}

// UpdateConfig updates the configuration for a plugin
func (r *Registry) UpdateConfig(name string, config map[string]interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if pluginConfig, ok := r.configs[name]; ok {
		pluginConfig.Config = config
		r.configs[name] = pluginConfig
		return r.saveManifest()
	}

	return NewPluginError(name, "update-config", "plugin not found", nil)
}

// Helper functions

// isCore checks if a plugin is a core module that cannot be disabled
func isCore(name string) bool {
	coreModules := []string{"parser", "generator", "template", "scaffold", "builder", "compiler"}
	for _, core := range coreModules {
		if name == core {
			return true
		}
	}
	return false
}

// isOptionalBuiltIn checks if a built-in plugin should start disabled
func isOptionalBuiltIn(name string) bool {
	optional := []string{"admin"}
	for _, opt := range optional {
		if name == opt {
			return true
		}
	}
	return false
}
