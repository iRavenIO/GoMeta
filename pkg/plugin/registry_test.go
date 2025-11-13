package plugin

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/context"
	"github.com/kousha/gometa/internal/logger"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockPlugin implements the Plugin interface for testing
type MockPlugin struct {
	*core.BaseModule
	manifest *Manifest
	commands []*cobra.Command
	routes   []RouteRegistrar
}

func NewMockPlugin(name string, pluginType Type) *MockPlugin {
	return &MockPlugin{
		BaseModule: core.NewBaseModule(name),
		manifest: &Manifest{
			Name:        name,
			Version:     "1.0.0",
			Description: "Mock plugin for testing",
			Type:        pluginType,
		},
		commands: []*cobra.Command{},
		routes:   []RouteRegistrar{},
	}
}

func (m *MockPlugin) Manifest() *Manifest                { return m.manifest }
func (m *MockPlugin) Type() Type                         { return m.manifest.Type }
func (m *MockPlugin) Status() Status                     { return StatusInstalled }
func (m *MockPlugin) Install(projectPath string) error   { return nil }
func (m *MockPlugin) Uninstall(projectPath string) error { return nil }
func (m *MockPlugin) Update() error                      { return nil }
func (m *MockPlugin) GetCommands() []*cobra.Command      { return m.commands }
func (m *MockPlugin) GetRoutes() []RouteRegistrar        { return m.routes }
func (m *MockPlugin) GetPackages() []PackageExport       { return m.manifest.Provides.Packages }
func (m *MockPlugin) GetTemplates() []string             { return m.manifest.Provides.Templates }
func (m *MockPlugin) GetMigrations() []string            { return m.manifest.Provides.Migrations }
func (m *MockPlugin) Validate() error                    { return nil }
func (m *MockPlugin) Process(ctx *context.Context) error { return nil }

func TestRegistry_RegisterBuiltIn(t *testing.T) {
	tests := []struct {
		name    string
		plugin  Plugin
		wantErr bool
		errMsg  string
	}{
		{
			name:    "successful registration",
			plugin:  NewMockPlugin("auth", TypeBuiltIn),
			wantErr: false,
		},
		{
			name: "nil manifest",
			plugin: &MockPlugin{
				BaseModule: core.NewBaseModule("invalid"),
				manifest:   nil,
			},
			wantErr: true,
			errMsg:  "missing manifest",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := logging.NewLogger("test")
			registry := NewRegistry("/tmp/test", logger)

			err := registry.RegisterBuiltIn(tt.plugin)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)

				// Verify plugin is registered
				plugin, ok := registry.Get(tt.plugin.Name())
				assert.True(t, ok)
				assert.Equal(t, tt.plugin.Name(), plugin.Name())

				// Verify it's marked as built-in
				assert.Equal(t, TypeBuiltIn, plugin.Type())

				// Verify default config is created
				config, ok := registry.GetConfig(tt.plugin.Name())
				assert.True(t, ok)
				assert.Equal(t, TypeBuiltIn, config.Type)
				assert.True(t, config.Enabled)
			}
		})
	}
}

func TestRegistry_RegisterExternal(t *testing.T) {
	logger := logging.NewLogger("test")
	registry := NewRegistry("/tmp/test", logger)

	plugin := NewMockPlugin("stripe", TypeExternal)

	err := registry.RegisterExternal(plugin)
	assert.NoError(t, err)

	// Verify plugin is registered
	p, ok := registry.Get("stripe")
	assert.True(t, ok)
	assert.Equal(t, "stripe", p.Name())
	assert.Equal(t, TypeExternal, p.Type())
}

func TestRegistry_Get(t *testing.T) {
	logger := logging.NewLogger("test")
	registry := NewRegistry("/tmp/test", logger)

	// Register both types of plugins
	builtIn := NewMockPlugin("auth", TypeBuiltIn)
	external := NewMockPlugin("stripe", TypeExternal)

	registry.RegisterBuiltIn(builtIn)
	registry.RegisterExternal(external)

	tests := []struct {
		name       string
		pluginName string
		wantFound  bool
		wantType   Type
	}{
		{
			name:       "get built-in plugin",
			pluginName: "auth",
			wantFound:  true,
			wantType:   TypeBuiltIn,
		},
		{
			name:       "get external plugin",
			pluginName: "stripe",
			wantFound:  true,
			wantType:   TypeExternal,
		},
		{
			name:       "plugin not found",
			pluginName: "nonexistent",
			wantFound:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plugin, found := registry.Get(tt.pluginName)

			assert.Equal(t, tt.wantFound, found)
			if tt.wantFound {
				assert.NotNil(t, plugin)
				assert.Equal(t, tt.wantType, plugin.Type())
			}
		})
	}
}

func TestRegistry_EnableDisable(t *testing.T) {
	logger := logging.NewLogger("test")
	registry := NewRegistry("/tmp/test", logger)

	// Create temp directory for manifest
	tmpDir := t.TempDir()
	registry.projectPath = tmpDir

	// Register a plugin
	plugin := NewMockPlugin("testplugin", TypeExternal)
	registry.RegisterExternal(plugin)
	registry.configs["testplugin"] = PluginConfig{
		Name:    "testplugin",
		Version: "1.0.0",
		Type:    TypeExternal,
		Enabled: false,
	}

	// Test enabling
	err := registry.Enable("testplugin")
	assert.NoError(t, err)
	assert.True(t, registry.IsEnabled("testplugin"))

	// Test disabling
	err = registry.Disable("testplugin")
	assert.NoError(t, err)
	assert.False(t, registry.IsEnabled("testplugin"))

	// Test enabling non-existent plugin
	err = registry.Enable("nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "plugin not found")

	// Test disabling core plugin
	corePlugin := NewMockPlugin("parser", TypeBuiltIn)
	registry.RegisterBuiltIn(corePlugin)
	registry.configs["parser"] = PluginConfig{
		Name:    "parser",
		Version: "1.0.0",
		Type:    TypeBuiltIn,
		Enabled: true,
	}

	err = registry.Disable("parser")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot disable core plugin")
}

func TestRegistry_GetAll(t *testing.T) {
	logger := logging.NewLogger("test")
	registry := NewRegistry("/tmp/test", logger)

	// Register multiple plugins
	plugins := []Plugin{
		NewMockPlugin("auth", TypeBuiltIn),
		NewMockPlugin("admin", TypeBuiltIn),
		NewMockPlugin("stripe", TypeExternal),
		NewMockPlugin("custom", TypeExternal),
	}

	for i, p := range plugins[:2] {
		registry.RegisterBuiltIn(p)
		// Enable first built-in only
		registry.configs[p.Name()] = PluginConfig{
			Name:    p.Name(),
			Enabled: i == 0,
		}
	}

	for i, p := range plugins[2:] {
		registry.RegisterExternal(p)
		// Enable first external only
		registry.configs[p.Name()] = PluginConfig{
			Name:    p.Name(),
			Enabled: i == 0,
		}
	}

	// Test GetAll
	all := registry.GetAll()
	assert.Len(t, all, 4)

	// Test GetEnabled
	enabled := registry.GetEnabled()
	assert.Len(t, enabled, 2)

	// Verify enabled plugins
	enabledNames := make(map[string]bool)
	for _, p := range enabled {
		enabledNames[p.Name()] = true
	}
	assert.True(t, enabledNames["auth"])
	assert.True(t, enabledNames["stripe"])
	assert.False(t, enabledNames["admin"])
	assert.False(t, enabledNames["custom"])
}

func TestRegistry_Remove(t *testing.T) {
	logger := logging.NewLogger("test")
	registry := NewRegistry("/tmp/test", logger)

	// Create temp directory for manifest
	tmpDir := t.TempDir()
	registry.projectPath = tmpDir

	// Register plugins
	builtIn := NewMockPlugin("auth", TypeBuiltIn)
	external := NewMockPlugin("stripe", TypeExternal)

	registry.RegisterBuiltIn(builtIn)
	registry.RegisterExternal(external)

	// Try to remove built-in plugin (should fail)
	err := registry.Remove("auth")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot remove built-in plugin")

	// Remove external plugin (should succeed)
	err = registry.Remove("stripe")
	assert.NoError(t, err)

	// Verify plugin is removed
	_, found := registry.Get("stripe")
	assert.False(t, found)

	// Try to remove non-existent plugin
	err = registry.Remove("nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "plugin not found")
}

func TestRegistry_LoadSaveManifest(t *testing.T) {
	logger := logging.NewLogger("test")

	// Create temp directory
	tmpDir := t.TempDir()
	registry := NewRegistry(tmpDir, logger)

	// Register some plugins
	auth := NewMockPlugin("auth", TypeBuiltIn)
	stripe := NewMockPlugin("stripe", TypeExternal)

	registry.RegisterBuiltIn(auth)
	registry.RegisterExternal(stripe)

	// Set configs
	registry.configs["auth"] = PluginConfig{
		Name:    "auth",
		Version: "1.0.0",
		Type:    TypeBuiltIn,
		Enabled: true,
		Config: map[string]interface{}{
			"jwt_secret": "test_secret",
		},
	}

	registry.configs["stripe"] = PluginConfig{
		Name:    "stripe",
		Version: "2.0.0",
		Type:    TypeExternal,
		Source:  "github.com/test/stripe",
		Enabled: true,
		Config: map[string]interface{}{
			"api_key": "sk_test_123",
		},
	}

	// Save manifest
	err := registry.saveManifest()
	assert.NoError(t, err)

	// Verify file exists
	manifestPath := filepath.Join(tmpDir, ".gometa", "plugins.yaml")
	assert.FileExists(t, manifestPath)

	// Create new registry and load manifest
	registry2 := NewRegistry(tmpDir, logger)
	err = registry2.LoadManifest()
	assert.NoError(t, err)

	// Verify configs are loaded correctly
	authConfig, ok := registry2.GetConfig("auth")
	assert.True(t, ok)
	assert.Equal(t, "1.0.0", authConfig.Version)
	assert.Equal(t, TypeBuiltIn, authConfig.Type)
	assert.True(t, authConfig.Enabled)

	stripeConfig, ok := registry2.GetConfig("stripe")
	assert.True(t, ok)
	assert.Equal(t, "2.0.0", stripeConfig.Version)
	assert.Equal(t, TypeExternal, stripeConfig.Type)
	assert.Equal(t, "github.com/test/stripe", stripeConfig.Source)
}

func TestRegistry_InitializeAll(t *testing.T) {
	logger := logging.NewLogger("test")
	registry := NewRegistry("/tmp/test", logger)
	ctx := context.NewContext()

	// Create mock plugins with different behaviors
	successPlugin := NewMockPlugin("success", TypeBuiltIn)
	registry.RegisterBuiltIn(successPlugin)
	registry.configs["success"] = PluginConfig{Name: "success", Enabled: true}

	// Test successful initialization
	err := registry.InitializeAll(ctx)
	assert.NoError(t, err)
}

func TestRegistry_ProcessAll(t *testing.T) {
	logger := logging.NewLogger("test")
	registry := NewRegistry("/tmp/test", logger)
	ctx := context.NewContext()

	// Register enabled plugin
	plugin := NewMockPlugin("processor", TypeBuiltIn)
	registry.RegisterBuiltIn(plugin)
	registry.configs["processor"] = PluginConfig{Name: "processor", Enabled: true}

	// Test successful processing
	err := registry.ProcessAll(ctx)
	assert.NoError(t, err)
}

func TestRegistry_UpdateConfig(t *testing.T) {
	logger := logging.NewLogger("test")
	registry := NewRegistry(t.TempDir(), logger)

	// Register plugin with config
	plugin := NewMockPlugin("configurable", TypeExternal)
	registry.RegisterExternal(plugin)
	registry.configs["configurable"] = PluginConfig{
		Name:    "configurable",
		Version: "1.0.0",
		Type:    TypeExternal,
		Config: map[string]interface{}{
			"key1": "value1",
		},
	}

	// Update config
	newConfig := map[string]interface{}{
		"key1": "updated",
		"key2": "new",
	}

	err := registry.UpdateConfig("configurable", newConfig)
	assert.NoError(t, err)

	// Verify config is updated
	config, ok := registry.GetConfig("configurable")
	assert.True(t, ok)
	assert.Equal(t, "updated", config.Config["key1"])
	assert.Equal(t, "new", config.Config["key2"])

	// Update non-existent plugin
	err = registry.UpdateConfig("nonexistent", newConfig)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "plugin not found")
}
