# cmd - Command-Line Interface

This directory contains the command-line interface (CLI) implementation for GoMeta using the Cobra framework.

## Overview

The `cmd` package implements all GoMeta CLI commands, providing a user-friendly interface for code generation, project initialization, and plugin management.

## Architecture

### Command Structure

```
gometa
├── init                    # Initialize new project
├── make                    # Create applications and models
│   ├── application        # Create new application
│   └── model              # Create model with annotations
├── compile                # Generate code and build binary
├── vendor                 # Copy shared packages locally
├── get                    # Install plugins
└── plugin                 # Plugin management commands
    ├── list               # List installed plugins
    ├── enable             # Enable plugin
    └── disable            # Disable plugin
```

## Files

| File | Purpose | Key Functions |
|------|---------|---------------|
| `root.go` | Root command setup and registration | `Execute()`, command initialization |
| `init.go` | Project initialization command | `NewInitCommand()`, scaffold creation |
| `make.go` | Application and model creation | `NewMakeCommand()`, interactive prompts |
| `compile_with_plugins.go` | Code generation with plugin support | `NewCompileCommand()`, runtime execution |
| `vendor.go` | Shared package vendoring | `NewVendorCommand()`, package copying |
| `get.go` | Plugin installation | `NewGetCommand()`, plugin download |
| `cmd_integration_test.go` | Command integration tests | Test command execution |

### Subdirectories

| Directory | Purpose |
|-----------|---------|
| `plugin/` | Plugin management commands (list, enable, disable) |
| `reviewer/` | Code review automation tools |
| `testgen/` | Test generation utilities |

## Command Details

### init

Initializes a new GoMeta project with scaffolding:

```bash
gometa init <project-name> --module <module-path> --dialect <db-dialect>
```

**Flags:**
- `--module`: Go module path (required)
- `--dialect`: Database dialect (sqlite, postgres, mysql)
- `--verbose`: Enable verbose output

**Creates:**
- Project directory structure
- `gometa.yaml` configuration file
- Base templates
- Initial database setup

### make

Interactive command for creating applications and models:

```bash
# Create application
gometa make application <app-name> --description "App description"

# Create model
gometa make model <ModelName>
```

**Features:**
- Interactive prompts for fields and annotations
- Support for @model, @http, @policy annotations
- Validates Go struct syntax
- Creates models in `app/pkg/model/`

### compile

Generates code from annotated models and builds the binary:

```bash
gometa compile [flags]
```

**Flags:**
- `--no-build`: Skip binary compilation
- `--verbose`: Show detailed execution logs
- `--profile`: Enable performance profiling

**Process:**
1. Parse Go models in `app/pkg/model/`
2. Generate handlers, services, repositories
3. Create database migrations
4. Scaffold routes and main.go
5. Build Go binary in `bin/`

### vendor

Copies shared packages locally for customization:

```bash
gometa vendor [flags]
```

**Flags:**
- `--force`: Overwrite existing vendored packages

**Copies:**
- `github.com/kousha/gometa/pkg/shared/database` → `app/pkg/database`
- `github.com/kousha/gometa/pkg/shared/logger` → `app/pkg/logger`
- `github.com/kousha/gometa/pkg/shared/provider` → `app/pkg/provider`

### get

Installs plugins from GitHub or local paths:

```bash
gometa get <plugin-url-or-path>
```

**Examples:**
```bash
# Install from GitHub
gometa get github.com/user/gometa-plugin

# Install from local path
gometa get ./plugins/custom-plugin
```

## Usage Examples

### Complete Workflow

```bash
# 1. Initialize project
gometa init myapp --module github.com/user/myapp --dialect postgres

# 2. Create application
cd myapp
gometa make application users --description "User management"

# 3. Create model
gometa make model User
# Interactive prompts guide you through field creation

# 4. Generate code
gometa compile

# 5. Run application
./bin/myapp
```

### Development Workflow

```bash
# Make changes to models
vim app/pkg/model/user.go

# Regenerate code without rebuilding
gometa compile --no-build

# Rebuild with verbose output
gometa compile --verbose
```

## Testing

Run command integration tests:

```bash
go test ./cmd/...
```

Integration tests verify:
- Command parsing and flag validation
- File creation and scaffolding
- Error handling
- Plugin integration

## Error Handling

Commands use structured error handling:

```go
if err != nil {
    return fmt.Errorf("failed to initialize project: %w", err)
}
```

Common error categories:
- **Configuration errors**: Invalid config or missing files
- **Validation errors**: Invalid input or annotations
- **Runtime errors**: Module execution failures
- **Plugin errors**: Plugin loading or execution issues

## Configuration

Commands respect the global configuration file:

```yaml
# gometa.yaml
project:
  name: "myapp"
  module: "github.com/user/myapp"

paths:
  models: "./app/pkg/model"
  generated: "./app/domain"
  templates: "./templates"
  plugins: "./plugins"

database:
  dialect: "postgres"
  dsn: "postgres://localhost/myapp"
```

## Adding New Commands

1. Create command file (e.g., `mycommand.go`):

```go
package cmd

import "github.com/spf13/cobra"

func NewMyCommand() *cobra.Command {
    cmd := &cobra.Command{
        Use:   "mycommand",
        Short: "Short description",
        RunE:  runMyCommand,
    }

    // Add flags
    cmd.Flags().StringP("option", "o", "", "Option description")

    return cmd
}

func runMyCommand(cmd *cobra.Command, args []string) error {
    // Implementation
    return nil
}
```

2. Register in `root.go`:

```go
func init() {
    rootCmd.AddCommand(NewMyCommand())
}
```

3. Add tests in `mycommand_test.go`

## Dependencies

- **cobra**: CLI framework (`github.com/spf13/cobra`)
- **viper**: Configuration management (`github.com/spf13/viper`)
- **survey**: Interactive prompts (`github.com/AlecAivazis/survey/v2`)

## See Also

- [QUICK_START.md](../QUICK_START.md) - Complete tutorial
- [internal/runtime/](../internal/runtime/) - Command execution runtime
- [modules/](../modules/) - Code generation modules
- [plugins/](../plugins/) - Plugin system
