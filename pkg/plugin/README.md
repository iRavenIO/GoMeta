# pkg/plugin - Plugin System Package

## Overview

The `pkg/plugin` package provides a complete plugin system for GoMeta, enabling external extensions, custom generators, and marketplace-based plugin discovery. This package is the public API for plugin functionality.

## Purpose

Enable developers to:
- Load plugins from local paths or remote repositories
- Register and manage plugin lifecycle
- Discover plugins via marketplace
- Validate plugin manifests
- Execute plugins with process isolation

## Architecture

```
pkg/plugin/
├── types.go              # Core plugin interfaces and types
├── loader.go             # Plugin loading and validation
├── registry.go           # Plugin registration and lookup
├── marketplace.go        # Plugin discovery and installation
├── manifest.go           # Plugin manifest parsing
└── external_plugin.go    # External plugin wrapper (HashiCorp go-plugin)
```

## Key Types

### Plugin Interface

```go
type Plugin interface {
    Name() string
    Version() string
    Description() string
    Author() string
    Execute(ctx context.Context, input interface{}) (interface{}, error)
}
```

### Manifest

```go
type Manifest struct {
    Name         string            `yaml:"name"`
    Version      string            `yaml:"version"`
    Description  string            `yaml:"description"`
    Author       string            `yaml:"author"`
    License      string            `yaml:"license"`
    Repository   string            `yaml:"repository"`
    Homepage     string            `yaml:"homepage"`
    Tags         []string          `yaml:"tags"`
    Dependencies []Dependency      `yaml:"dependencies"`
    Hooks        []string          `yaml:"hooks"`
    Config       map[string]string `yaml:"config"`
}
```

### Loader

```go
type Loader struct {
    // Plugin loading configuration
    pluginDir    string
    validateSigs bool
}

func NewLoader(opts ...LoaderOption) *Loader
func (l *Loader) Load(path string) (Plugin, error)
func (l *Loader) LoadExternal(path string) (Plugin, error)
func (l *Loader) Validate(plugin Plugin) error
```

### Registry

```go
type Registry struct {
    plugins map[string]Plugin
    mu      sync.RWMutex
}

func NewRegistry() *Registry
func (r *Registry) Register(plugin Plugin) error
func (r *Registry) Get(name string) (Plugin, bool)
func (r *Registry) List() []Plugin
func (r *Registry) Unregister(name string) error
```

### Marketplace

```go
type Marketplace struct {
    // Plugin discovery
    repositories []string
    cache        *Cache
}

func NewMarketplace(repos ...string) *Marketplace
func (m *Marketplace) Search(query string) ([]PluginInfo, error)
func (m *Marketplace) Install(name string) error
func (m *Marketplace) Update(name string) error
func (m *Marketplace) Uninstall(name string) error
```

## Usage Examples

### Loading a Plugin

```go
package main

import (
    "context"
    "fmt"
    "github.com/kousha/gometa/pkg/plugin"
)

func main() {
    // Create loader
    loader := plugin.NewLoader(
        plugin.WithPluginDir("./plugins"),
        plugin.WithSignatureValidation(true),
    )

    // Load plugin
    p, err := loader.Load("./plugins/custom-generator")
    if err != nil {
        panic(err)
    }

    fmt.Printf("Loaded plugin: %s v%s\n", p.Name(), p.Version())

    // Execute plugin
    ctx := context.Background()
    input := map[string]interface{}{
        "model": "User",
        "fields": []string{"ID", "Name", "Email"},
    }

    result, err := p.Execute(ctx, input)
    if err != nil {
        panic(err)
    }

    fmt.Printf("Result: %+v\n", result)
}
```

### Plugin Registry

```go
package main

import (
    "github.com/kousha/gometa/pkg/plugin"
)

func main() {
    // Create registry
    registry := plugin.NewRegistry()

    // Load and register plugins
    loader := plugin.NewLoader()

    p1, _ := loader.Load("./plugins/generator")
    p2, _ := loader.Load("./plugins/validator")

    registry.Register(p1)
    registry.Register(p2)

    // List all plugins
    for _, p := range registry.List() {
        fmt.Printf("Plugin: %s v%s - %s\n",
            p.Name(), p.Version(), p.Description())
    }

    // Get specific plugin
    if p, found := registry.Get("generator"); found {
        // Use plugin
    }
}
```

### Plugin Marketplace

```go
package main

import (
    "github.com/kousha/gometa/pkg/plugin"
)

func main() {
    // Create marketplace
    marketplace := plugin.NewMarketplace(
        "https://plugins.gometa.dev",
        "https://github.com/gometa-plugins",
    )

    // Search for plugins
    results, err := marketplace.Search("validation")
    if err != nil {
        panic(err)
    }

    for _, p := range results {
        fmt.Printf("%s - %s\n", p.Name, p.Description)
    }

    // Install plugin
    if err := marketplace.Install("advanced-validator"); err != nil {
        panic(err)
    }

    fmt.Println("Plugin installed successfully")
}
```

### External Plugins (Process Isolation)

```go
package main

import (
    "github.com/kousha/gometa/pkg/plugin"
)

func main() {
    loader := plugin.NewLoader()

    // Load external plugin (runs in separate process)
    p, err := loader.LoadExternal("./plugins/external-processor")
    if err != nil {
        panic(err)
    }

    // Execute plugin (RPC call to separate process)
    result, err := p.Execute(ctx, input)

    // Plugin automatically cleaned up on exit
}
```

## Plugin Manifest

Plugins must include a `plugin.yaml` manifest:

```yaml
name: "custom-generator"
version: "1.0.0"
description: "Custom code generator plugin"
author: "Your Name <you@example.com>"
license: "MIT"
repository: "https://github.com/user/custom-generator"
homepage: "https://github.com/user/custom-generator"

tags:
  - generator
  - custom
  - templates

dependencies:
  - name: "template-engine"
    version: ">=1.0.0"

hooks:
  - "pre-generate"
  - "post-generate"

config:
  template_dir: "./templates"
  output_dir: "./generated"
```

## Manifest Fields

| Field | Required | Description |
|-------|----------|-------------|
| `name` | Yes | Unique plugin identifier |
| `version` | Yes | Semantic version (e.g., "1.0.0") |
| `description` | Yes | Short description |
| `author` | Yes | Author name and email |
| `license` | No | License identifier (e.g., "MIT", "Apache-2.0") |
| `repository` | No | Source code repository URL |
| `homepage` | No | Plugin homepage/documentation URL |
| `tags` | No | Tags for searchability |
| `dependencies` | No | Other plugins this plugin depends on |
| `hooks` | No | Lifecycle hooks this plugin implements |
| `config` | No | Default configuration values |

## Plugin Development

### Creating a Plugin

1. **Create Plugin Structure**:
   ```bash
   mkdir my-plugin
   cd my-plugin
   go mod init github.com/user/my-plugin
   ```

2. **Implement Plugin Interface**:
   ```go
   package main

   import (
       "context"
       "github.com/kousha/gometa/pkg/plugin"
   )

   type MyPlugin struct {
       name    string
       version string
   }

   func (p *MyPlugin) Name() string {
       return "my-plugin"
   }

   func (p *MyPlugin) Version() string {
       return "1.0.0"
   }

   func (p *MyPlugin) Description() string {
       return "My custom plugin"
   }

   func (p *MyPlugin) Author() string {
       return "Your Name"
   }

   func (p *MyPlugin) Execute(ctx context.Context, input interface{}) (interface{}, error) {
       // Plugin logic
       return map[string]interface{}{
           "status": "success",
       }, nil
   }

   // Entry point
   func main() {
       plugin.Serve(&MyPlugin{})
   }
   ```

3. **Create Manifest**:
   ```yaml
   # plugin.yaml
   name: "my-plugin"
   version: "1.0.0"
   description: "My custom plugin"
   author: "Your Name <you@example.com>"
   license: "MIT"
   ```

4. **Build Plugin**:
   ```bash
   go build -o my-plugin .
   ```

5. **Test Plugin**:
   ```bash
   gometa plugin install ./my-plugin
   gometa plugin list
   ```

## Plugin Hooks

Plugins can implement lifecycle hooks:

| Hook | When Called | Purpose |
|------|-------------|---------|
| `pre-parse` | Before model parsing | Modify source files |
| `post-parse` | After model parsing | Augment parsed models |
| `pre-generate` | Before code generation | Modify generation context |
| `post-generate` | After code generation | Post-process generated code |
| `pre-build` | Before binary compilation | Modify build configuration |
| `post-build` | After binary compilation | Post-build tasks |

### Implementing Hooks

```go
type HookPlugin struct{}

func (p *HookPlugin) Execute(ctx context.Context, input interface{}) (interface{}, error) {
    hook := input.(plugin.Hook)

    switch hook.Name {
    case "post-parse":
        models := hook.Data.([]*parser.ModelMetadata)
        // Augment models
        return models, nil

    case "pre-generate":
        genCtx := hook.Data.(*generator.Context)
        // Modify generation context
        return genCtx, nil
    }

    return nil, nil
}
```

## Error Handling

The plugin system provides structured errors:

```go
// Load errors
err := loader.Load("./nonexistent")
switch e := err.(type) {
case *plugin.NotFoundError:
    fmt.Println("Plugin not found:", e.Path)
case *plugin.ValidationError:
    fmt.Println("Invalid manifest:", e.Errors)
case *plugin.LoadError:
    fmt.Println("Failed to load:", e.Reason)
}

// Execution errors
result, err := p.Execute(ctx, input)
if err != nil {
    if errors.Is(err, plugin.ErrTimeout) {
        fmt.Println("Plugin execution timed out")
    }
}
```

## Security

### Plugin Validation

- **Manifest validation**: Required fields, version format
- **Signature verification**: Optional PGP signature checking
- **Sandboxing**: External plugins run in isolated processes
- **Resource limits**: CPU, memory, execution time limits

### Best Practices

1. **Use external plugins for untrusted code**: Process isolation provides security boundary
2. **Validate inputs**: Always validate plugin inputs
3. **Set timeouts**: Prevent infinite loops
4. **Limit resources**: Set memory and CPU limits
5. **Verify signatures**: Enable signature validation in production

## Testing

```bash
# Run plugin package tests
go test ./pkg/plugin/...

# Test with coverage
go test -cover ./pkg/plugin/...

# Test plugin loading
go test -run TestLoader ./pkg/plugin/...

# Test plugin execution
go test -run TestExecution ./pkg/plugin/...
```

## Dependencies

- `github.com/hashicorp/go-plugin` - External plugin support (RPC)
- `gopkg.in/yaml.v3` - Manifest parsing
- Standard library

## See Also

- [modules/plugin/](../../modules/plugin/) - Plugin module (internal)
- [plugins/](../../plugins/) - Example plugins
- [PLUGIN_SYSTEM.md](../../PLUGIN_SYSTEM.md) - Plugin system architecture
- [PLUGIN_DEVELOPMENT_GUIDE.md](../../PLUGIN_DEVELOPMENT_GUIDE.md) - Plugin development guide
