package integration

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kousha/gometa/internal/context"
	"github.com/kousha/gometa/internal/logging"
	"github.com/kousha/gometa/internal/runtime"
	"github.com/kousha/gometa/pkg/plugin"

	// Import plugins for testing
	adminPlugin "github.com/kousha/gometa/plugins/admin"
	authPlugin "github.com/kousha/gometa/plugins/auth"
	migrationPlugin "github.com/kousha/gometa/plugins/migration"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestPluginSystem_E2E_CompleteLifecycle(t *testing.T) {
	// Create temporary project directory
	tmpDir := t.TempDir()
	projectPath := filepath.Join(tmpDir, "test-project")
	require.NoError(t, os.MkdirAll(projectPath, 0755))

	// Create logger
	logger := logging.NewLogger("test")

	// Test 1: Plugin Registry Creation and Registration
	t.Run("PluginRegistryAndRegistration", func(t *testing.T) {
		registry := plugin.NewRegistry(projectPath, logger)
		assert.NotNil(t, registry)

		// Register built-in plugins
		authP := authPlugin.New(logger)
		adminP := adminPlugin.New(logger)
		migrationP := migrationPlugin.New(logger)

		assert.NoError(t, registry.RegisterBuiltIn(authP))
		assert.NoError(t, registry.RegisterBuiltIn(adminP))
		assert.NoError(t, registry.RegisterBuiltIn(migrationP))

		// Verify plugins are registered
		p, ok := registry.Get("auth")
		assert.True(t, ok)
		assert.Equal(t, "auth", p.Name())
		assert.Equal(t, plugin.TypeBuiltIn, p.Type())

		// Get all plugins
		allPlugins := registry.GetAll()
		assert.Len(t, allPlugins, 3)
	})

	// Test 2: Plugin Enable/Disable
	t.Run("PluginEnableDisable", func(t *testing.T) {
		registry := plugin.NewRegistry(projectPath, logger)

		// Register and configure plugins
		authP := authPlugin.New(logger)
		registry.RegisterBuiltIn(authP)

		// Enable plugin
		assert.NoError(t, registry.Enable("auth"))
		assert.True(t, registry.IsEnabled("auth"))

		// Get enabled plugins
		enabled := registry.GetEnabled()
		assert.Len(t, enabled, 1)

		// Disable plugin
		assert.NoError(t, registry.Disable("auth"))
		assert.False(t, registry.IsEnabled("auth"))

		// Get enabled plugins after disable
		enabled = registry.GetEnabled()
		assert.Len(t, enabled, 0)
	})

	// Test 3: Plugin Manifest Management
	t.Run("PluginManifestManagement", func(t *testing.T) {
		registry := plugin.NewRegistry(projectPath, logger)

		// Register plugins
		authP := authPlugin.New(logger)
		adminP := adminPlugin.New(logger)

		registry.RegisterBuiltIn(authP)
		registry.RegisterBuiltIn(adminP)

		// Configure plugins
		registry.Enable("auth")
		registry.Disable("admin")

		// Save manifest
		gometaDir := filepath.Join(projectPath, ".gometa")
		require.NoError(t, os.MkdirAll(gometaDir, 0755))

		// Create default manifest
		err := registry.LoadManifest()
		assert.NoError(t, err)

		// Verify manifest file was created
		manifestPath := filepath.Join(projectPath, ".gometa", "plugins.yaml")
		assert.FileExists(t, manifestPath)

		// Load and verify manifest content
		data, err := os.ReadFile(manifestPath)
		require.NoError(t, err)

		var manifest plugin.PluginsManifest
		require.NoError(t, yaml.Unmarshal(data, &manifest))

		assert.Equal(t, "1.0", manifest.Version)
		assert.True(t, len(manifest.Plugins) >= 2)
	})

	// Test 4: Plugin Loader for External Plugins
	t.Run("PluginLoader", func(t *testing.T) {
		registry := plugin.NewRegistry(projectPath, logger)
		loader := plugin.NewLoader(registry, projectPath, logger)

		assert.NotNil(t, loader)

		// Create a mock external plugin directory
		mockPluginDir := filepath.Join(tmpDir, "mock-plugin")
		require.NoError(t, os.MkdirAll(mockPluginDir, 0755))

		// Create mock plugin manifest
		mockManifest := &plugin.Manifest{
			Name:        "test-plugin",
			Version:     "1.0.0",
			Description: "Test plugin",
			Author:      "Test",
			Repository:  "github.com/test/plugin",
			License:     "MIT",
			Provides: plugin.Provides{
				Packages: []plugin.PackageExport{
					{Name: "test", Path: "pkg/test"},
				},
			},
		}

		manifestPath := filepath.Join(mockPluginDir, "gometa.plugin.yaml")
		data, err := yaml.Marshal(mockManifest)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(manifestPath, data, 0644))

		// Create package directory
		pkgDir := filepath.Join(mockPluginDir, "pkg", "test")
		require.NoError(t, os.MkdirAll(pkgDir, 0755))

		// Test installing local plugin
		options := plugin.GetOptions{
			Enable: true,
		}

		err = loader.Get("file://"+mockPluginDir, options)
		assert.NoError(t, err)

		// Verify plugin is registered
		p, ok := registry.Get("test-plugin")
		assert.True(t, ok)
		assert.Equal(t, "test-plugin", p.Name())
		assert.Equal(t, plugin.TypeExternal, p.Type())
		assert.True(t, registry.IsEnabled("test-plugin"))
	})

	// Test 5: Plugin Runtime Integration
	t.Run("PluginRuntimeIntegration", func(t *testing.T) {
		// Create plugin runtime
		rt := runtime.NewPluginRuntime(
			runtime.WithLogger(logger),
		)

		assert.NotNil(t, rt)

		// Register built-in plugins
		authP := authPlugin.New(logger)
		adminP := adminPlugin.New(logger)

		assert.NoError(t, rt.RegisterPlugin(authP))
		assert.NoError(t, rt.RegisterPlugin(adminP))

		// Get plugins from runtime
		p, ok := rt.GetPlugin("auth")
		assert.True(t, ok)
		assert.Equal(t, "auth", p.Name())

		// Enable plugin
		assert.NoError(t, rt.EnablePlugin("auth"))

		// Get enabled plugins
		enabled := rt.GetEnabledPlugins()
		assert.True(t, len(enabled) > 0)

		// Create context and execute
		ctx := context.NewContext()
		ctx.Set("test", true)

		// Process plugins
		err := rt.ProcessPlugins(ctx)
		assert.NoError(t, err)

		// Shutdown plugins
		err = rt.ShutdownPlugins(ctx)
		assert.NoError(t, err)
	})

	// Test 6: Plugin Commands and Routes
	t.Run("PluginCommandsAndRoutes", func(t *testing.T) {
		// Test auth plugin commands
		authP := authPlugin.New(logger)

		commands := authP.GetCommands()
		assert.NotEmpty(t, commands)

		// Find make:auth command
		var makeAuthCmd interface{}
		for _, cmd := range commands {
			if cmd.Use == "make:auth" {
				makeAuthCmd = cmd
				break
			}
		}
		assert.NotNil(t, makeAuthCmd)

		// Test admin plugin commands
		adminP := adminPlugin.New(logger)

		commands = adminP.GetCommands()
		assert.NotEmpty(t, commands)

		// Test routes
		routes := authP.GetRoutes()
		assert.NotEmpty(t, routes)
	})

	// Test 7: Plugin Package and Template Export
	t.Run("PluginPackageAndTemplateExport", func(t *testing.T) {
		authP := authPlugin.New(logger)

		// Get packages
		packages := authP.GetPackages()
		assert.NotEmpty(t, packages)

		// Verify auth package
		var authPackage *plugin.PackageExport
		for _, pkg := range packages {
			if pkg.Name == "auth" {
				authPackage = &pkg
				break
			}
		}
		assert.NotNil(t, authPackage)
		assert.Equal(t, "pkg/auth", authPackage.Path)

		// Get templates
		templates := authP.GetTemplates()
		assert.NotEmpty(t, templates)
	})

	// Test 8: Plugin Configuration
	t.Run("PluginConfiguration", func(t *testing.T) {
		registry := plugin.NewRegistry(projectPath, logger)

		// Register plugin
		authP := authPlugin.New(logger)
		registry.RegisterBuiltIn(authP)

		// Update configuration
		config := map[string]interface{}{
			"jwt_secret": "test_secret_key",
			"algorithm":  "HS256",
		}

		assert.NoError(t, registry.UpdateConfig("auth", config))

		// Get configuration
		pluginConfig, ok := registry.GetConfig("auth")
		assert.True(t, ok)
		assert.Equal(t, "test_secret_key", pluginConfig.Config["jwt_secret"])
	})

	// Test 9: Migration Plugin Functionality
	t.Run("MigrationPluginFunctionality", func(t *testing.T) {
		migrationP := migrationPlugin.New(logger)

		// Test migration commands
		commands := migrationP.GetCommands()
		assert.NotEmpty(t, commands)

		// Find make:migration command
		var makeMigrationCmd interface{}
		for _, cmd := range commands {
			if cmd.Use == "make:migration <name>" {
				makeMigrationCmd = cmd
				break
			}
		}
		assert.NotNil(t, makeMigrationCmd)

		// Test migration generation
		ctx := context.NewContext()
		ctx.Set("migration_name", "create_users_table")
		ctx.Set("migration_type", "create")
		ctx.Set("table_name", "users")

		// Initialize plugin
		assert.NoError(t, migrationP.Init(ctx))

		// Get migrations (should be empty initially)
		migrations := migrationP.GetMigrations()
		assert.Empty(t, migrations)
	})

	// Test 10: Full Pipeline Integration
	t.Run("FullPipelineIntegration", func(t *testing.T) {
		// Create plugin runtime
		rt := runtime.NewPluginRuntime(
			runtime.WithLogger(logger),
		)

		// Register all built-in plugins
		plugins := []plugin.Plugin{
			authPlugin.New(logger),
			adminPlugin.New(logger),
			migrationPlugin.New(logger),
		}

		for _, p := range plugins {
			assert.NoError(t, rt.RegisterPlugin(p))
		}

		// Enable auth plugin
		assert.NoError(t, rt.EnablePlugin("auth"))

		// Create execution context
		ctx := context.NewContext()

		// Set some test data
		ctx.Set("project_path", projectPath)
		ctx.Set("generate_auth", true)

		// Execute runtime (without core modules for this test)
		err := rt.ProcessPlugins(ctx)
		assert.NoError(t, err)

		// Verify plugins processed successfully
		enabled := rt.GetEnabledPlugins()
		assert.NotEmpty(t, enabled)

		// Shutdown
		assert.NoError(t, rt.ShutdownPlugins(ctx))
	})

	// Test 11: Plugin Error Handling
	t.Run("PluginErrorHandling", func(t *testing.T) {
		registry := plugin.NewRegistry(projectPath, logger)

		// Try to remove built-in plugin (should fail)
		authP := authPlugin.New(logger)
		registry.RegisterBuiltIn(authP)

		err := registry.Remove("auth")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot remove built-in plugin")

		// Try to enable non-existent plugin
		err = registry.Enable("non-existent")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "plugin not found")

		// Test plugin error type
		pluginErr := plugin.NewPluginError("test", "operation", "test error", nil)
		assert.NotNil(t, pluginErr)
		assert.Contains(t, pluginErr.Error(), "plugin test operation: test error")
	})

	// Test 12: Plugin Sync Functionality
	t.Run("PluginSyncFunctionality", func(t *testing.T) {
		registry := plugin.NewRegistry(projectPath, logger)
		loader := plugin.NewLoader(registry, projectPath, logger)

		// Create a mock manifest
		manifest := &plugin.PluginsManifest{
			Version: "1.0",
			Plugins: []plugin.PluginConfig{
				{
					Name:    "auth",
					Version: "1.0.0",
					Type:    plugin.TypeBuiltIn,
					Enabled: true,
				},
				{
					Name:    "admin",
					Version: "1.0.0",
					Type:    plugin.TypeBuiltIn,
					Enabled: false,
				},
			},
		}

		// Save manifest
		gometaDir := filepath.Join(projectPath, ".gometa")
		require.NoError(t, os.MkdirAll(gometaDir, 0755))
		manifestPath := filepath.Join(gometaDir, "plugins.yaml")

		data, err := yaml.Marshal(manifest)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(manifestPath, data, 0644))

		// Register built-in plugins (they need to exist before sync)
		registry.RegisterBuiltIn(authPlugin.New(logger))
		registry.RegisterBuiltIn(adminPlugin.New(logger))

		// Sync plugins
		err = loader.Sync()
		assert.NoError(t, err)

		// Verify plugin states match manifest
		assert.True(t, registry.IsEnabled("auth"))
		assert.False(t, registry.IsEnabled("admin"))
	})
}

// TestPluginManifestValidation tests the manifest validation functionality
func TestPluginManifestValidation(t *testing.T) {
	tests := []struct {
		name      string
		manifest  *plugin.Manifest
		wantError bool
		errorMsg  string
	}{
		{
			name: "valid manifest",
			manifest: &plugin.Manifest{
				Name:        "test",
				Version:     "1.0.0",
				Description: "Test plugin",
			},
			wantError: false,
		},
		{
			name: "missing name",
			manifest: &plugin.Manifest{
				Version:     "1.0.0",
				Description: "Test plugin",
			},
			wantError: true,
			errorMsg:  "missing required field: name",
		},
		{
			name: "missing version",
			manifest: &plugin.Manifest{
				Name:        "test",
				Description: "Test plugin",
			},
			wantError: true,
			errorMsg:  "missing required field: version",
		},
		{
			name:      "nil manifest",
			manifest:  nil,
			wantError: true,
			errorMsg:  "manifest is nil",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := plugin.ValidateManifest(tt.manifest)

			if tt.wantError {
				assert.Error(t, err)
				if tt.errorMsg != "" {
					assert.Contains(t, err.Error(), tt.errorMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// BenchmarkPluginRegistry benchmarks plugin registry operations
func BenchmarkPluginRegistry(b *testing.B) {
	logger := logging.NewLogger("bench")
	tmpDir := b.TempDir()

	b.Run("RegisterPlugin", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			registry := plugin.NewRegistry(tmpDir, logger)
			p := authPlugin.New(logger)
			registry.RegisterBuiltIn(p)
		}
	})

	b.Run("GetPlugin", func(b *testing.B) {
		registry := plugin.NewRegistry(tmpDir, logger)
		p := authPlugin.New(logger)
		registry.RegisterBuiltIn(p)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = registry.Get("auth")
		}
	})

	b.Run("EnableDisable", func(b *testing.B) {
		registry := plugin.NewRegistry(tmpDir, logger)
		p := authPlugin.New(logger)
		registry.RegisterBuiltIn(p)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			registry.Enable("auth")
			registry.Disable("auth")
		}
	})
}

// TestPluginConcurrency tests concurrent plugin operations
func TestPluginConcurrency(t *testing.T) {
	logger := logging.NewLogger("test")
	projectPath := t.TempDir()
	registry := plugin.NewRegistry(projectPath, logger)

	// Register plugins
	plugins := []plugin.Plugin{
		authPlugin.New(logger),
		adminPlugin.New(logger),
		migrationPlugin.New(logger),
	}

	for _, p := range plugins {
		registry.RegisterBuiltIn(p)
	}

	// Concurrent operations
	done := make(chan bool, 100)

	for i := 0; i < 100; i++ {
		go func(id int) {
			defer func() { done <- true }()

			// Random operations
			switch id % 4 {
			case 0:
				registry.Enable("auth")
			case 1:
				registry.Disable("admin")
			case 2:
				registry.Get("migration")
			case 3:
				registry.GetEnabled()
			}
		}(i)
	}

	// Wait for all goroutines
	timeout := time.After(5 * time.Second)
	for i := 0; i < 100; i++ {
		select {
		case <-done:
			// Success
		case <-timeout:
			t.Fatal("Test timed out")
		}
	}
}
