# GoMeta Plugin System Documentation

## Overview

GoMeta's plugin system provides a powerful way to extend the framework's functionality through installable plugins. This architecture separates core modules (essential built-in features) from plugins (optional extensions), similar to how `go get` works for Go packages.

## Table of Contents

1. [Architecture](#architecture)
2. [Plugin Types](#plugin-types)
3. [Directory Structure](#directory-structure)
4. [Plugin Manifest](#plugin-manifest)
5. [Installation & Management](#installation--management)
6. [Creating Plugins](#creating-plugins)
7. [Built-in Plugins](#built-in-plugins)
8. [API Reference](#api-reference)
9. [Best Practices](#best-practices)

## Architecture

### Separation of Concerns

GoMeta now distinguishes between:

- **Core Modules**: Essential functionality that ships with GoMeta (parser, generator, template, scaffold, builder, compiler)
- **Built-in Plugins**: Optional features that ship with GoMeta but can be disabled (auth, admin, migration, api)
- **External Plugins**: Community or custom plugins installed via `gometa get`

### Key Components

```
GoMeta/
├── modules/                 # Core modules (cannot be removed)
│   ├── parser/             # Go AST parsing
│   ├── generator/          # Code generation
│   ├── template/           # Template engine
│   ├── scaffold/           # Project scaffolding
│   ├── builder/            # Binary compilation
│   └── compiler/           # Compilation orchestration
│
├── plugins/                 # Built-in plugins (can be disabled)
│   ├── auth/               # Authentication system
│   ├── admin/              # Admin panel
│   ├── migration/          # Database migrations
│   └── api/                # REST API helpers
│
├── pkg/plugin/             # Plugin system implementation
│   ├── types.go            # Plugin interfaces and types
│   ├── registry.go         # Plugin registry
│   ├── loader.go           # Plugin loader and installer
│   ├── manifest.go         # Manifest handling
│   └── external_plugin.go  # External plugin implementation
│
└── .gometa/                # Project-specific (gitignored)
    ├── plugins.yaml        # Installed plugins manifest
    └── plugins/            # Downloaded external plugins
```

## Plugin Types

### Built-in Plugins

- Ship with GoMeta installation
- Can be enabled/disabled but not removed
- Updated with GoMeta itself
- Examples: auth, admin, migration

### External Plugins

- Installed via `gometa get <repository-url>`
- Can be added, updated, and removed
- Tracked in `plugins.yaml` for version control
- Community or custom developed

## Directory Structure

### Plugin Structure

Every plugin must follow this standard structure:

```
plugin-name/
├── gometa.plugin.yaml      # Plugin manifest (required)
├── config/
│   └── default.yaml        # Default configuration
├── pkg/                    # Shared packages
│   └── [packages]          # Copied/symlinked to app/pkg/
├── commands/               # CLI commands to register
│   └── commands.go
├── routes/                 # HTTP routes to register
│   └── routes.go
├── templates/              # Code generation templates
│   └── *.tmpl
├── migrations/             # Database migrations
│   └── *.sql
└── plugin.go               # Plugin implementation (for Go plugins)
```

## Plugin Manifest

### gometa.plugin.yaml

Each plugin requires a manifest file:

```yaml
name: stripe-payments
version: 2.1.0
description: Stripe payment integration for GoMeta
author: GoMeta Community
repository: github.com/gometa-plugins/stripe
license: MIT

compatibility:
  gometa: ">=2.0.0 <3.0.0"
  go: ">=1.21"

provides:
  packages:
    - name: stripe
      path: pkg/stripe
    - name: payments
      path: pkg/payments

  commands:
    - name: make:payment
      description: Generate payment handling code
    - name: stripe:webhook
      description: Set up Stripe webhooks

  routes:
    - prefix: /payments
      file: routes/payments.go
    - prefix: /webhooks/stripe
      file: routes/webhooks.go

  templates:
    - "payment/*.tmpl"
    - "webhook/*.tmpl"

  migrations:
    - "*.sql"

  config:
    file: config/default.yaml
    required:
      - stripe_api_key
      - stripe_webhook_secret
    optional:
      - currency
      - payment_methods

dependencies:
  - package: github.com/stripe/stripe-go/v74
    version: v74.0.0

hooks:
  post_install:
    - run: "go mod tidy"
    - message: "Run 'gometa migrate' to create payment tables"

  post_update:
    - message: "Check CHANGELOG for breaking changes"
```

### Project plugins.yaml

The project's plugin manifest (`<project>/.gometa/plugins.yaml`) tracks all installed plugins:

```yaml
version: "1.0"
plugins:
  # Built-in plugins
  - name: auth
    version: 1.0.0
    type: built-in
    enabled: true
    config:
      jwt_secret: ${JWT_SECRET}
      algorithm: HS256

  - name: admin
    version: 1.0.0
    type: built-in
    enabled: false

  # External plugins
  - name: stripe-payments
    version: 2.1.0
    type: external
    source: github.com/gometa-plugins/stripe
    enabled: true
    installed_at: 2024-01-15T10:30:00Z
    config:
      stripe_api_key: ${STRIPE_API_KEY}
      currency: USD
```

## Installation & Management

### Installing Plugins

```bash
# Install from GitHub
gometa get github.com/gometa-plugins/stripe

# Install specific version
gometa get github.com/gometa-plugins/stripe@v2.0.0

# GitHub shorthand
gometa get gometa-plugins/stripe

# Install from local path
gometa get file:///path/to/local/plugin

# Install and enable immediately
gometa get github.com/gometa-plugins/stripe --enable
```

### Managing Plugins

```bash
# List all plugins
gometa plugin list

# Show plugin details
gometa plugin info auth

# Enable/disable plugin
gometa plugin enable auth
gometa plugin disable admin

# Update plugin
gometa plugin update stripe

# Update all external plugins
gometa plugin update --all

# Remove external plugin
gometa plugin remove stripe

# Sync plugins from manifest
gometa plugin sync
```

### Plugin Lifecycle

1. **Installation**
   - Download plugin from repository
   - Validate manifest and compatibility
   - Run pre-install hooks
   - Copy/symlink packages, templates, etc.
   - Register in plugin registry
   - Run post-install hooks

2. **Activation**
   - Load plugin configuration
   - Register CLI commands
   - Register HTTP routes
   - Initialize plugin module

3. **Execution**
   - Plugin participates in GoMeta pipeline
   - Provides packages for import
   - Templates available for generation
   - Commands available in CLI

4. **Update**
   - Download new version
   - Run pre-update hooks
   - Update files and registration
   - Run post-update hooks

5. **Removal**
   - Run pre-uninstall hooks
   - Remove symlinks/files
   - Unregister from registry
   - Run post-uninstall hooks

## Creating Plugins

### Step 1: Create Plugin Structure

```bash
mkdir my-plugin
cd my-plugin

# Create required directories
mkdir -p pkg config templates migrations commands routes

# Create manifest
cat > gometa.plugin.yaml << 'EOF'
name: my-plugin
version: 1.0.0
description: My custom GoMeta plugin
# ... rest of manifest
EOF
```

### Step 2: Implement Plugin (Go)

```go
// plugin.go
package myplugin

import (
    "github.com/kousha/gometa/pkg/plugin"
    "github.com/kousha/gometa/core"
)

type MyPlugin struct {
    *core.BaseModule
    manifest *plugin.Manifest
}

func New() plugin.Plugin {
    return &MyPlugin{
        BaseModule: core.NewBaseModule("my-plugin"),
        manifest: loadManifest(),
    }
}

func (p *MyPlugin) Manifest() *plugin.Manifest {
    return p.manifest
}

func (p *MyPlugin) Install(projectPath string) error {
    // Installation logic
    return nil
}

// ... implement other Plugin interface methods
```

### Step 3: Add Functionality

#### Packages

```go
// pkg/myfeature/myfeature.go
package myfeature

func DoSomething() error {
    // Package functionality
    return nil
}
```

#### Templates

```go
// templates/mytemplate.tmpl
package {{ .Package }}

// Generated by {{ .Plugin }} plugin
type {{ .Name }}Feature struct {
    // Implementation
}
```

#### Commands

```go
// commands/commands.go
package commands

import "github.com/spf13/cobra"

func GetCommands() []*cobra.Command {
    return []*cobra.Command{
        {
            Use:   "my-command",
            Short: "Does something useful",
            RunE:  runMyCommand,
        },
    }
}
```

### Step 4: Publish Plugin

```bash
# Create git repository
git init
git add .
git commit -m "Initial plugin implementation"

# Push to GitHub
git remote add origin github.com/username/my-plugin
git push -u origin main

# Tag version
git tag v1.0.0
git push --tags
```

### Step 5: Install Plugin

```bash
# Users can now install your plugin
gometa get github.com/username/my-plugin
```

## Built-in Plugins

### Authentication Plugin

Complete authentication system with JWT, password hashing, and user management.

```bash
# Enable auth plugin
gometa plugin enable auth

# Generate auth scaffolding
gometa make:auth

# Generate user model
gometa make:user Customer
```

**Features:**
- JWT token generation and validation
- Password hashing with bcrypt
- User registration and login
- Password reset functionality
- Session management
- OAuth2 support (configurable)

### Admin Plugin

Administrative panel for managing application data.

```bash
# Enable admin plugin
gometa plugin enable admin

# Generate admin panel
gometa make:admin
```

**Features:**
- CRUD interface generation
- User management
- Role-based access control
- Activity logging
- Dashboard with metrics

### Migration Plugin

Database migration management system.

```bash
# Enable migration plugin
gometa plugin enable migration

# Create new migration
gometa make:migration create_products_table

# Run migrations
gometa migrate up

# Rollback migrations
gometa migrate down
```

**Features:**
- Version-controlled migrations
- Up/down migration support
- Migration history tracking
- Automatic migration generation from models

### API Plugin

REST API helpers and utilities.

```bash
# Enable API plugin
gometa plugin enable api

# Generate API endpoints
gometa make:api Product
```

**Features:**
- RESTful endpoint generation
- API documentation generation
- Rate limiting middleware
- API key authentication
- Response formatting

## API Reference

### Plugin Interface

```go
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
```

### Registry Methods

```go
// Register a built-in plugin
registry.RegisterBuiltIn(plugin Plugin) error

// Register an external plugin
registry.RegisterExternal(plugin Plugin) error

// Get a plugin by name
registry.Get(name string) (Plugin, bool)

// Get all plugins
registry.GetAll() []Plugin

// Get enabled plugins
registry.GetEnabled() []Plugin

// Enable/disable a plugin
registry.Enable(name string) error
registry.Disable(name string) error

// Remove an external plugin
registry.Remove(name string) error
```

### Loader Methods

```go
// Install a plugin from URL
loader.Get(pluginURL string, options GetOptions) error

// Update a plugin
loader.Update(name string) error

// Sync all plugins from manifest
loader.Sync() error
```

## Best Practices

### Plugin Development

1. **Follow Standard Structure**: Use the recommended directory layout
2. **Comprehensive Manifest**: Include all metadata and dependencies
3. **Version Semantics**: Use semantic versioning (v1.2.3)
4. **Clear Documentation**: Include README with usage examples
5. **Test Coverage**: Include tests for plugin functionality
6. **Error Handling**: Graceful error handling with clear messages
7. **Configuration**: Sensible defaults with override options
8. **Hooks**: Use hooks sparingly for essential setup/cleanup

### Security

1. **Validate Input**: Always validate configuration and user input
2. **Secure Defaults**: Use secure default configurations
3. **Dependency Management**: Keep dependencies updated
4. **Secret Management**: Never hardcode secrets
5. **Permission Checking**: Implement proper authorization
6. **Audit Logging**: Log security-relevant events

### Performance

1. **Lazy Loading**: Load resources only when needed
2. **Caching**: Cache expensive operations
3. **Async Operations**: Use goroutines for long-running tasks
4. **Resource Cleanup**: Properly clean up resources
5. **Minimal Dependencies**: Keep dependency footprint small

### Compatibility

1. **Version Constraints**: Specify compatible GoMeta versions
2. **Go Version**: Specify minimum Go version
3. **Breaking Changes**: Document in CHANGELOG
4. **Migration Guides**: Provide upgrade instructions
5. **Backward Compatibility**: Maintain when possible

## Examples

### Example: Creating a Caching Plugin

```bash
# Create plugin structure
mkdir gometa-cache
cd gometa-cache

# Create manifest
cat > gometa.plugin.yaml << 'EOF'
name: cache
version: 1.0.0
description: Caching system for GoMeta applications
author: Your Name
repository: github.com/yourusername/gometa-cache
license: MIT

compatibility:
  gometa: ">=2.0.0"
  go: ">=1.21"

provides:
  packages:
    - name: cache
      path: pkg/cache

  commands:
    - name: cache:clear
      description: Clear application cache

  config:
    file: config/default.yaml
    required:
      - driver
    optional:
      - ttl
      - max_size

dependencies:
  - package: github.com/go-redis/redis/v8
    version: v8.11.5
EOF

# Create package
mkdir -p pkg/cache
cat > pkg/cache/cache.go << 'EOF'
package cache

import "time"

type Cache interface {
    Get(key string) (interface{}, error)
    Set(key string, value interface{}, ttl time.Duration) error
    Delete(key string) error
    Clear() error
}
EOF

# Create config
mkdir config
cat > config/default.yaml << 'EOF'
driver: memory  # memory, redis, memcached
ttl: 1h
max_size: 100MB

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
EOF

# Initialize git and push
git init
git add .
git commit -m "Initial cache plugin"
git remote add origin github.com/yourusername/gometa-cache
git push -u origin main
git tag v1.0.0
git push --tags
```

### Example: Installing and Using a Plugin

```bash
# Install the cache plugin
gometa get github.com/yourusername/gometa-cache

# Enable the plugin
gometa plugin enable cache

# Configure the plugin
cat >> app/config/cache.yaml << 'EOF'
driver: redis
redis:
  host: ${REDIS_HOST}
  port: ${REDIS_PORT}
EOF

# Use in your code
import "myproject/app/pkg/cache"

func main() {
    c := cache.New()
    c.Set("key", "value", 5*time.Minute)
    val, _ := c.Get("key")
}

# Clear cache using plugin command
gometa cache:clear
```

## Troubleshooting

### Common Issues

1. **Plugin Not Found**
   ```
   Error: plugin 'name' not found
   Solution: Check plugin name and ensure it's installed
   ```

2. **Version Incompatibility**
   ```
   Error: plugin requires GoMeta >=3.0.0
   Solution: Update GoMeta or use compatible plugin version
   ```

3. **Circular Dependencies**
   ```
   Error: circular dependency detected
   Solution: Review plugin dependencies and remove cycles
   ```

4. **Missing Configuration**
   ```
   Error: required config 'jwt_secret' not found
   Solution: Add missing configuration to app/config/
   ```

### Debug Mode

```bash
# Enable debug logging
GOMETA_LOG_LEVEL=debug gometa plugin list

# Verbose plugin installation
gometa get github.com/plugin/repo --verbose

# Check plugin status
gometa plugin info <plugin-name>
```

## Migration from Module System

For existing GoMeta projects using the old module system:

1. **Identify Plugin Candidates**: Review modules that should become plugins
2. **Create Plugin Structure**: Convert module to plugin structure
3. **Update Manifest**: Create gometa.plugin.yaml
4. **Test Migration**: Test in development environment
5. **Update Documentation**: Update project documentation
6. **Team Sync**: Run `gometa plugin sync` across team

## Future Enhancements

Planned improvements to the plugin system:

1. **Plugin Marketplace**: Central registry for discovering plugins
2. **Plugin Signing**: Cryptographic signatures for security
3. **Plugin Sandboxing**: Isolated execution environment
4. **Hot Reload**: Update plugins without restart
5. **Plugin Dependencies**: Inter-plugin dependencies
6. **WebAssembly Support**: WASM plugins for language agnostic extensions
7. **Plugin Analytics**: Usage metrics and telemetry
8. **Auto-updates**: Automatic security updates

## Contributing

To contribute a plugin to the GoMeta ecosystem:

1. Follow the plugin structure and naming conventions
2. Include comprehensive tests
3. Document all features and configuration
4. Submit to the community registry
5. Maintain compatibility with latest GoMeta

## Support

For plugin-related support:

- Documentation: https://gometa.dev/docs/plugins
- Issues: https://github.com/kousha/gometa/issues
- Community: https://discord.gg/gometa
- Examples: https://github.com/gometa-plugins