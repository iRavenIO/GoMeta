# Develop Built-In Plugins for GoMeta

## Purpose
Create plugins that extend GoMeta ecosystem.

## When to Use
- Creating authentication plugin
- Building admin panel
- Creating payment processing
- Adding API documentation
- Security scanning

## Command Format
```bash
/gometa-dev-plugin create <plugin-name> [options]
```

## Options
- `--name`: Plugin name
- `--description`: Plugin purpose
- `--type`: built-in|community (default: built-in)
- `--with-database`: Include database support
- `--with-routes`: Include HTTP routes
- `--with-commands`: Include CLI commands
- `--priority`: high|medium|low

## Plugin Structure Created
```
plugins/{{plugin-name}}/
├── gometa.plugin.yaml
├── plugin.go
├── config/
│   └── default.yaml
├── pkg/
│   └── [packages]
├── commands/
│   └── commands.go
├── routes/
│   └── routes.go
├── migrations/
│   └── migrations.sql
└── tests/
    └── plugin_test.go
```

## gometa.plugin.yaml Structure
```yaml
name: {{plugin-name}}
version: 1.0.0
description: {{description}}
author: GoMeta Team

compatibility:
  gometa: ">=2.0.0"
  go: ">=1.21"

provides:
  packages:
    - name: {{package}}
      path: pkg/{{package}}
  commands:
    - name: make {{command}}
      description: {{description}}
  routes:
    - prefix: /{{plugin-name}}
      file: routes/{{plugin-name}}.go

dependencies:
  - {{package}}@{{version}}

config:
  file: config/default.yaml
  required:
    - {{config-key}}
```

## Agent Orchestration

### Stages

1. Research (Researcher)
2. Architecture (Architecture Designer)
3. Implementation (Plugin Developer)
4. Testing (Test Engineer)
5. Documentation (Doc Specialist)

### Stage 1: Research
- Agent: Researcher
- Tasks:
  * Research plugin patterns
  * Analyze similar plugins
  * Identify best practices
  * Recommend approach
- Duration: 20 minutes

### Stage 2: Architecture
- Agent: Architecture Designer
- Tasks:
  * Design plugin structure
  * Define interfaces
  * Plan integration points
  * Create manifest
- Duration: 1-2 hours

### Stage 3: Implementation
- Agent: Plugin Developer
- Tasks:
  * Create plugin structure
  * Implement core logic
  * Add commands/routes
  * Configure manifest
- Duration: 4-6 hours

### Stage 4: Testing
- Agent: Test Engineer
- Tasks:
  * Unit tests
  * Integration tests
  * Command tests
  * Route tests
- Duration: 2-3 hours

### Stage 5: Documentation
- Agent: Doc Specialist
- Tasks:
  * Create README
  * Document API
  * Add examples
  * Usage guide
- Duration: 1-2 hours

## Plugin Requirements

- Have gometa.plugin.yaml manifest
- Implement plugin interface
- Independently testable
- Clear isolation
- Document dependencies
- Follow GoMeta patterns
- Comprehensive tests
- Include examples

## Plugin Interface Implementation

```go
package plugin

import (
    "context"
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/pkg/plugin"
)

type {{PluginName}}Plugin struct {
    *core.BaseModule
    config *Config

    // Plugin-specific fields
}

func New() *{{PluginName}}Plugin {
    return &{{PluginName}}Plugin{
        BaseModule: core.NewBaseModule("{{plugin-name}}").
            WithPriority(core.PriorityNormal),
    }
}

// Plugin interface methods
func (p *{{PluginName}}Plugin) Manifest() *plugin.Manifest {
    return &plugin.Manifest{
        Name:        "{{plugin-name}}",
        Version:     "1.0.0",
        Description: "{{description}}",
        Author:      "GoMeta Team",
    }
}

func (p *{{PluginName}}Plugin) Install(ctx context.Context) error {
    // Installation logic
    // Create database tables
    // Setup configurations
    return nil
}

func (p *{{PluginName}}Plugin) Uninstall(ctx context.Context) error {
    // Cleanup logic
    // Remove configurations
    // Drop tables if needed
    return nil
}

func (p *{{PluginName}}Plugin) Configure(config interface{}) error {
    // Parse and validate configuration
    return nil
}
```

## Command Registration

```go
package commands

import (
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/pkg/command"
)

func RegisterCommands(registry *command.Registry) {
    registry.Register("make {{plugin-name}}", makeCommand)
    registry.Register("{{plugin-name}} init", initCommand)
}

func makeCommand(ctx *core.Context, args []string) error {
    // Command implementation
    return nil
}
```

## Route Registration

```go
package routes

import (
    "github.com/labstack/echo/v4"
    "github.com/kousha/gometa/pkg/shared/provider"
)

func RegisterRoutes(app *echo.Group) {
    plugin := app.Group("/{{plugin-name}}")

    // Public routes
    plugin.GET("/status", statusHandler)

    // Protected routes
    protected := plugin.Group("")
    protected.Use(provider.AuthMiddleware())
    protected.POST("/action", actionHandler)
}

func statusHandler(c echo.Context) error {
    return c.JSON(200, map[string]string{
        "status": "active",
        "version": "1.0.0",
    })
}
```

## Validation Checklist
- [ ] Manifest valid
- [ ] Plugin interface implemented
- [ ] Install/Uninstall works
- [ ] Commands register correctly
- [ ] Routes register correctly
- [ ] Test coverage >90%
- [ ] Documentation complete
- [ ] No conflicts
- [ ] Configuration loading works
- [ ] Error handling comprehensive

## Usage Examples

### Create Authentication Plugin
```bash
/gometa-dev-plugin create auth \
  --description "JWT authentication with refresh tokens" \
  --with-database \
  --with-routes \
  --with-commands \
  --priority high
```

### Create Admin Panel Plugin
```bash
/gometa-dev-plugin create admin \
  --description "Admin interface and management" \
  --with-database \
  --with-routes \
  --priority high
```

### Create Payment Plugin
```bash
/gometa-dev-plugin create stripe-payments \
  --description "Stripe payment processing" \
  --with-routes \
  --with-commands
```

### Create Migration Plugin
```bash
/gometa-dev-plugin create migration \
  --description "Database migration management" \
  --with-database \
  --with-commands \
  --priority high
```

## Plugin Types

### Authentication Plugins
- JWT authentication
- OAuth2 integration
- Session management
- MFA support

### Admin Plugins
- Admin panel
- User management
- System monitoring
- Configuration UI

### Integration Plugins
- Payment processing
- Email service
- SMS gateway
- Cloud storage

### Developer Plugins
- API documentation
- Testing tools
- Debugging utilities
- Performance profiling

## Configuration Management

### Plugin Configuration
```yaml
# config/default.yaml
plugin:
  enabled: true
  options:
    key: value

database:
  enabled: true
  migrations: auto

routes:
  prefix: /{{plugin-name}}
  middleware:
    - auth
    - cors
```

### Environment Variables
```bash
GOMETA_PLUGIN_{{NAME}}_ENABLED=true
GOMETA_PLUGIN_{{NAME}}_CONFIG=/path/to/config
```

## Testing Strategy

### Unit Tests
```go
func TestPlugin_Install(t *testing.T) {
    plugin := New()
    ctx := context.Background()

    err := plugin.Install(ctx)
    assert.NoError(t, err)

    // Verify installation
}
```

### Integration Tests
```go
func TestPlugin_Integration(t *testing.T) {
    // Setup test environment
    app := setupTestApp()

    // Register plugin
    plugin := New()
    app.RegisterPlugin(plugin)

    // Test functionality
}
```

### Command Tests
```go
func TestCommands(t *testing.T) {
    registry := command.NewRegistry()
    RegisterCommands(registry)

    // Test command execution
    err := registry.Execute("make {{plugin-name}}", []string{})
    assert.NoError(t, err)
}
```

## Output Structure

Plugin deliverables:
```
plugins/{{plugin-name}}/
├── gometa.plugin.yaml      # Manifest
├── plugin.go               # Core implementation
├── config/
│   └── default.yaml        # Default config
├── pkg/
│   ├── models/            # Data models
│   ├── services/          # Business logic
│   └── handlers/          # HTTP handlers
├── commands/
│   └── commands.go        # CLI commands
├── routes/
│   └── routes.go          # HTTP routes
├── migrations/
│   └── 001_initial.sql    # Database schema
├── tests/
│   ├── plugin_test.go     # Unit tests
│   ├── integration_test.go # Integration tests
│   └── e2e_test.go        # E2E tests
├── README.md              # Documentation
└── CHANGELOG.md           # Version history
```