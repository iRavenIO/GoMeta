# GoMeta Plugin Development Guide

A comprehensive guide for creating, testing, and publishing GoMeta plugins.

## Table of Contents

1. [Getting Started](#getting-started)
2. [Plugin Anatomy](#plugin-anatomy)
3. [Creating Your First Plugin](#creating-your-first-plugin)
4. [Plugin Manifest](#plugin-manifest)
5. [Implementing Plugin Interface](#implementing-plugin-interface)
6. [Adding Features](#adding-features)
7. [Testing Plugins](#testing-plugins)
8. [Publishing to Marketplace](#publishing-to-marketplace)
9. [Best Practices](#best-practices)
10. [Advanced Topics](#advanced-topics)

---

## Getting Started

### Prerequisites

- Go 1.21 or higher
- GoMeta installed (`go get github.com/kousha/gometa`)
- Basic understanding of Go modules and interfaces

### Quick Start

```bash
# Create a new plugin using scaffolding
gometa plugin scaffold my-awesome-plugin \
  --author="Your Name" \
  --description="An awesome plugin for GoMeta" \
  --packages="awesome,utils" \
  --with-example

# Navigate to plugin directory
cd my-awesome-plugin

# Test your plugin locally
gometa get file://$(pwd)
```

---

## Plugin Anatomy

A GoMeta plugin consists of several key components:

```
my-plugin/
├── gometa.plugin.yaml    # Plugin manifest (required)
├── plugin.go            # Main plugin implementation
├── config/
│   └── default.yaml     # Default configuration
├── pkg/                 # Exported packages
│   └── myfeature/
│       └── feature.go
├── templates/           # Code generation templates
│   └── model.tmpl
├── migrations/          # Database migrations
│   └── 001_init.sql
├── commands/            # CLI commands
│   └── commands.go
├── routes/              # HTTP route definitions
│   └── routes.go
├── tests/               # Plugin tests
│   └── plugin_test.go
└── README.md            # Documentation
```

---

## Creating Your First Plugin

### Step 1: Initialize Plugin Structure

```bash
# Using scaffolding (recommended)
gometa plugin scaffold hello-world --author="Your Name"

# Or manually
mkdir hello-world && cd hello-world
mkdir -p pkg config templates commands routes migrations
```

### Step 2: Create Plugin Manifest

Create `gometa.plugin.yaml`:

```yaml
name: hello-world
version: 1.0.0
description: A simple Hello World plugin for GoMeta
author: Your Name
repository: github.com/yourusername/hello-world
license: MIT

compatibility:
  gometa: ">=2.0.0 <3.0.0"
  go: ">=1.21"

provides:
  packages:
    - name: hello
      path: pkg/hello

  commands:
    - name: hello
      description: Print hello world
    - name: hello:greet
      description: Greet someone

  templates:
    - "*.tmpl"

  config:
    file: config/default.yaml
    required:
      - greeting
    optional:
      - language

dependencies:
  - package: github.com/fatih/color
    version: v1.15.0

hooks:
  post_install:
    - message: "Hello World plugin installed! 👋"
    - run: "go mod tidy"
```

### Step 3: Implement Plugin

Create `plugin.go`:

```go
package helloworld

import (
    "fmt"
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/internal/context"
    "github.com/kousha/gometa/internal/logging"
    "github.com/kousha/gometa/pkg/plugin"
    "github.com/spf13/cobra"
)

type HelloWorldPlugin struct {
    *core.BaseModule
    manifest *plugin.Manifest
    logger   logging.Logger
    config   Config
}

type Config struct {
    Greeting string `yaml:"greeting"`
    Language string `yaml:"language"`
}

func New(logger logging.Logger) plugin.Plugin {
    // Load manifest
    manifest := &plugin.Manifest{
        Name:        "hello-world",
        Version:     "1.0.0",
        Description: "A simple Hello World plugin",
        // ... other fields
    }

    return &HelloWorldPlugin{
        BaseModule: core.NewBaseModule("hello-world").
            WithPriority(core.PriorityNormal),
        manifest: manifest,
        logger:   logger,
        config: Config{
            Greeting: "Hello",
            Language: "en",
        },
    }
}

// Implement Plugin interface
func (p *HelloWorldPlugin) Manifest() *plugin.Manifest {
    return p.manifest
}

func (p *HelloWorldPlugin) Type() plugin.Type {
    return plugin.TypeExternal
}

func (p *HelloWorldPlugin) Status() plugin.Status {
    return plugin.StatusInstalled
}

func (p *HelloWorldPlugin) Install(projectPath string) error {
    p.logger.Info("Installing Hello World plugin")
    // Copy files, create directories, etc.
    return nil
}

func (p *HelloWorldPlugin) GetCommands() []*cobra.Command {
    return []*cobra.Command{
        {
            Use:   "hello",
            Short: "Print hello world",
            RunE: func(cmd *cobra.Command, args []string) error {
                fmt.Printf("%s, World!\n", p.config.Greeting)
                return nil
            },
        },
        {
            Use:   "hello:greet <name>",
            Short: "Greet someone",
            Args:  cobra.ExactArgs(1),
            RunE: func(cmd *cobra.Command, args []string) error {
                fmt.Printf("%s, %s!\n", p.config.Greeting, args[0])
                return nil
            },
        },
    }
}

// ... implement other required methods
```

---

## Plugin Manifest

The `gometa.plugin.yaml` file defines your plugin's metadata and capabilities.

### Required Fields

```yaml
name: plugin-name         # Unique identifier
version: 1.0.0           # Semantic version
description: Description  # One-line description
```

### Compatibility

Specify version requirements:

```yaml
compatibility:
  gometa: ">=2.0.0 <3.0.0"  # GoMeta version range
  go: ">=1.21"              # Go version requirement
```

### Version Constraints

- `>=2.0.0` - Version 2.0.0 or higher
- `<3.0.0` - Less than version 3.0.0
- `~2.1.0` - Version 2.1.x (patch releases)
- `^2.0.0` - Compatible with version 2.x.x

### Provides Section

Define what your plugin offers:

```yaml
provides:
  packages:           # Go packages to export
    - name: auth
      path: pkg/auth

  commands:           # CLI commands
    - name: make:auth
      description: Generate auth scaffolding

  routes:             # HTTP routes
    - prefix: /api/auth
      file: routes/auth.go

  templates:          # Template files
    - "auth/*.tmpl"
    - "models/*.tmpl"

  migrations:         # Database migrations
    - "*.sql"
```

### Dependencies

Specify Go package dependencies:

```yaml
dependencies:
  - package: github.com/golang-jwt/jwt/v5
    version: v5.0.0
  - package: golang.org/x/crypto
    version: latest
```

### Hooks

Define lifecycle hooks:

```yaml
hooks:
  pre_install:
    - message: "Preparing to install..."

  post_install:
    - run: "go mod tidy"
    - message: "Installation complete!"

  pre_update:
    - message: "Backing up configuration..."

  post_update:
    - run: "gometa migrate:up"
```

---

## Implementing Plugin Interface

All plugins must implement the `plugin.Plugin` interface:

```go
type Plugin interface {
    core.Module  // Extends Module interface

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
```

### Essential Methods

#### Manifest()
Returns the plugin manifest:

```go
func (p *MyPlugin) Manifest() *Manifest {
    return p.manifest
}
```

#### Install()
Handles plugin installation:

```go
func (p *MyPlugin) Install(projectPath string) error {
    // Create directories
    dirs := []string{"config", "templates"}
    for _, dir := range dirs {
        path := filepath.Join(projectPath, dir)
        if err := os.MkdirAll(path, 0755); err != nil {
            return err
        }
    }

    // Copy templates
    if err := p.copyTemplates(projectPath); err != nil {
        return err
    }

    // Create config
    if err := p.createConfig(projectPath); err != nil {
        return err
    }

    return nil
}
```

#### GetCommands()
Provides CLI commands:

```go
func (p *MyPlugin) GetCommands() []*cobra.Command {
    return []*cobra.Command{
        {
            Use:   "my-command",
            Short: "Does something useful",
            RunE:  p.runMyCommand,
        },
    }
}

func (p *MyPlugin) runMyCommand(cmd *cobra.Command, args []string) error {
    // Command implementation
    return nil
}
```

---

## Adding Features

### Providing Packages

Export reusable Go packages:

```go
// pkg/myfeature/feature.go
package myfeature

type Feature struct {
    // Implementation
}

func New() *Feature {
    return &Feature{}
}

func (f *Feature) DoSomething() error {
    // Feature logic
    return nil
}
```

Users can import:
```go
import "myproject/app/pkg/myfeature"

func main() {
    feature := myfeature.New()
    feature.DoSomething()
}
```

### Creating Templates

Add code generation templates:

```go
// templates/model.tmpl
package {{ .Package }}

// Generated by {{ .Plugin }} plugin
type {{ .Name }} struct {
    ID        uint      `json:"id"`
    {{ range .Fields }}
    {{ .Name }} {{ .Type }} `json:"{{ .JSONTag }}"`
    {{ end }}
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

### Adding Routes

Register HTTP routes:

```go
func (p *MyPlugin) GetRoutes() []plugin.RouteRegistrar {
    return []plugin.RouteRegistrar{
        p.registerAPIRoutes,
    }
}

func (p *MyPlugin) registerAPIRoutes(e interface{}) error {
    // Cast to Echo instance
    echo := e.(*echo.Echo)

    // Register routes
    api := echo.Group("/api/v1")
    api.GET("/status", p.handleStatus)
    api.POST("/webhook", p.handleWebhook)

    return nil
}
```

### Database Migrations

Create migration files:

```sql
-- migrations/001_create_tables.sql

-- Up Migration
CREATE TABLE IF NOT EXISTS plugin_data (
    id SERIAL PRIMARY KEY,
    key VARCHAR(255) UNIQUE NOT NULL,
    value TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Down Migration
DROP TABLE IF EXISTS plugin_data;
```

---

## Testing Plugins

### Unit Tests

Test individual components:

```go
// plugin_test.go
package myplugin

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/kousha/gometa/internal/context"
)

func TestPlugin_Process(t *testing.T) {
    // Create plugin
    plugin := New(testLogger)

    // Create context
    ctx := context.NewContext()
    ctx.Set("input", "test data")

    // Process
    err := plugin.Process(ctx)
    assert.NoError(t, err)

    // Verify results
    result, ok := ctx.Get("output")
    assert.True(t, ok)
    assert.Equal(t, "expected", result)
}
```

### Integration Tests

Test with GoMeta runtime:

```go
func TestPlugin_Integration(t *testing.T) {
    // Create runtime
    rt := runtime.NewPluginRuntime()

    // Register plugin
    plugin := New(testLogger)
    err := rt.RegisterPlugin(plugin)
    assert.NoError(t, err)

    // Execute
    ctx := context.NewContext()
    err = rt.Execute(ctx)
    assert.NoError(t, err)
}
```

### Testing Commands

```go
func TestPlugin_Commands(t *testing.T) {
    plugin := New(testLogger)
    commands := plugin.GetCommands()

    assert.NotEmpty(t, commands)

    // Test command execution
    for _, cmd := range commands {
        err := cmd.Execute()
        assert.NoError(t, err)
    }
}
```

---

## Publishing to Marketplace

### Prepare for Publishing

1. **Validate Manifest**
   ```bash
   gometa plugin publish --dry-run
   ```

2. **Tag Version**
   ```bash
   git tag v1.0.0
   git push origin v1.0.0
   ```

3. **Create Repository**
   - Push to GitHub/GitLab
   - Add README with examples
   - Include LICENSE file

### Publish Plugin

```bash
# Get API key from https://marketplace.gometa.dev
export GOMETA_API_KEY="your-api-key"

# Publish
gometa plugin publish \
  --api-key=$GOMETA_API_KEY \
  --category=utility \
  --tags="helper,tools"
```

### Marketplace Listing

Your plugin will appear with:
- Name and description
- Download statistics
- User ratings
- Documentation link
- Installation command

Users can install with:
```bash
gometa get github.com/yourusername/your-plugin
```

---

## Best Practices

### 1. **Follow Naming Conventions**

- Plugin names: lowercase, hyphen-separated (`my-plugin`)
- Package names: lowercase, no separators (`myplugin`)
- Struct names: PascalCase (`MyPlugin`)
- File names: snake_case (`my_plugin.go`)

### 2. **Version Management**

- Use semantic versioning (MAJOR.MINOR.PATCH)
- Tag releases in Git
- Document breaking changes
- Maintain backward compatibility

### 3. **Error Handling**

```go
// Good: Structured errors with context
return plugin.NewPluginError(
    p.Name(),
    "Install",
    "failed to create directory",
    err,
).WithContext("path", dirPath)

// Bad: Generic errors
return fmt.Errorf("error: %v", err)
```

### 4. **Configuration**

```yaml
# Good: Sensible defaults with environment variables
jwt_secret: ${JWT_SECRET:-default-secret}
port: ${PORT:-8080}
debug: ${DEBUG:-false}

# Bad: No defaults, hardcoded values
jwt_secret: my-secret-key
port: 8080
```

### 5. **Documentation**

- Include README with examples
- Document all commands
- Provide configuration reference
- Include troubleshooting section

### 6. **Testing**

- Write unit tests for all exported functions
- Include integration tests
- Test error conditions
- Aim for >80% coverage

### 7. **Security**

- Never hardcode secrets
- Validate all inputs
- Use secure defaults
- Document security considerations

---

## Advanced Topics

### Plugin Composition

Combine multiple features:

```go
type CompositePlugin struct {
    *core.BaseModule
    auth    *AuthFeature
    cache   *CacheFeature
    metrics *MetricsFeature
}

func (p *CompositePlugin) Process(ctx *context.Context) error {
    // Process each feature
    if err := p.auth.Process(ctx); err != nil {
        return err
    }
    if err := p.cache.Process(ctx); err != nil {
        return err
    }
    return p.metrics.Process(ctx)
}
```

### Dynamic Configuration

Load configuration at runtime:

```go
func (p *MyPlugin) Init(ctx *context.Context) error {
    // Load from context
    if config, ok := ctx.Get("plugin.myconfig"); ok {
        p.config = config.(Config)
    }

    // Load from file
    configPath := filepath.Join(projectPath, "config", "myplugin.yaml")
    if data, err := os.ReadFile(configPath); err == nil {
        yaml.Unmarshal(data, &p.config)
    }

    return p.Validate()
}
```

### Plugin Communication

Use event bus for inter-plugin communication:

```go
// Publisher plugin
ctx.EventBus.Publish("data.processed", map[string]interface{}{
    "plugin": p.Name(),
    "count":  processedCount,
})

// Subscriber plugin
ctx.EventBus.Subscribe("data.processed", func(topic string, data interface{}) {
    // React to event
    p.logger.Info("Data processed", "data", data)
})
```

### Hot Reload Support

Implement reload capability:

```go
func (p *MyPlugin) Reload() error {
    p.mu.Lock()
    defer p.mu.Unlock()

    // Reload configuration
    if err := p.loadConfig(); err != nil {
        return err
    }

    // Reinitialize components
    p.initComponents()

    p.logger.Info("Plugin reloaded successfully")
    return nil
}
```

### Metrics and Monitoring

Add observability:

```go
func (p *MyPlugin) Process(ctx *context.Context) error {
    start := time.Now()
    defer func() {
        duration := time.Since(start)
        ctx.Metrics.Histogram("plugin.process.duration").Observe(duration.Seconds())
        ctx.Metrics.Counter("plugin.process.total").Inc()
    }()

    // Processing logic

    return nil
}
```

---

## Troubleshooting

### Common Issues

**Plugin not loading**
- Check manifest validity
- Verify compatibility requirements
- Check for missing dependencies

**Commands not available**
- Ensure GetCommands() returns commands
- Check command registration
- Verify plugin is enabled

**Templates not found**
- Check template paths in manifest
- Verify template syntax
- Ensure templates are copied during install

**Configuration not loaded**
- Check config file location
- Verify YAML syntax
- Check environment variables

### Debug Mode

Enable verbose logging:

```bash
GOMETA_LOG_LEVEL=debug gometa plugin list
```

### Support

- Documentation: https://gometa.dev/docs/plugins
- Issues: https://github.com/kousha/gometa/issues
- Discord: https://discord.gg/gometa
- Marketplace: https://marketplace.gometa.dev

---

## Example Plugins

### Minimal Plugin

```go
package minimal

import (
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/pkg/plugin"
)

type MinimalPlugin struct {
    *core.BaseModule
}

func New() plugin.Plugin {
    return &MinimalPlugin{
        BaseModule: core.NewBaseModule("minimal"),
    }
}

// Implement required methods with minimal functionality
```

### Full-Featured Plugin

See the `plugins/auth/` directory for a complete example with:
- Multiple commands
- Package exports
- Templates
- Migrations
- Configuration
- Routes
- Comprehensive tests

---

## Conclusion

Creating GoMeta plugins is straightforward with the plugin system's comprehensive interface and tooling. Start with the scaffolding command, implement the required interface, test locally, and publish to the marketplace for the community to use.

Remember to follow best practices, write tests, and document your plugin thoroughly. The GoMeta community values quality plugins that solve real problems and integrate seamlessly with the framework.

Happy plugin development! 🚀