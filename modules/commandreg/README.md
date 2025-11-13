# commandreg - Command Registry Module

## Overview

The `commandreg` module provides automatic CLI command generation and registration from Go code annotations. It generates Cobra command boilerplate for user-defined actions, reducing manual CLI code writing.

## Purpose

This module enables developers to:
- Define CLI commands using annotations in Go code
- Automatically generate Cobra command structures
- Register commands with the root CLI
- Support multiple CLI frameworks (Cobra, Kingpin)
- Reduce boilerplate for CLI development

## Key Components

### CommandReg Module

**File**: `commandreg.go`

The main module that orchestrates command registration.

```go
type CommandReg struct {
    *core.BaseModule
    config    *Config
    actions   []Action
    assembler *Assembler
}
```

**Methods**:
- `Init()`: Initialize module and load configuration
- `Process()`: Parse actions and generate commands
- `Shutdown()`: Cleanup resources

### Action Definition

**File**: `action.go`

Represents a CLI command action parsed from Go code.

```go
type Action struct {
    Name        string      // Command name
    Description string      // Command description
    Handler     string      // Handler function name
    Flags       []Flag      // Command flags
    Args        []Arg       // Command arguments
    Aliases     []string    // Command aliases
}

type Flag struct {
    Name        string
    Short       string
    Type        string
    Default     string
    Description string
    Required    bool
}

type Arg struct {
    Name        string
    Type        string
    Description string
    Required    bool
}
```

### Command Generators

#### Cobra Generator

**File**: `cobra_generator.go`

Generates Cobra command code.

```go
type CobraGenerator struct{}

func (g *CobraGenerator) Generate(action Action) (string, error) {
    // Generate Cobra command code
}
```

**Generated Output**:
```go
var myCmd = &cobra.Command{
    Use:   "my-command",
    Short: "Short description",
    Long:  `Long description`,
    RunE:  runMyCommand,
}

func init() {
    myCmd.Flags().StringP("name", "n", "", "Name flag")
    rootCmd.AddCommand(myCmd)
}

func runMyCommand(cmd *cobra.Command, args []string) error {
    name, _ := cmd.Flags().GetString("name")
    // Command logic
    return nil
}
```

#### Kingpin Generator

**File**: `kingpin_generator.go`

Generates Kingpin command code (alternative CLI framework).

### Assembler

**File**: `assembler.go`

Assembles generated commands and integrates with the CLI structure.

```go
type Assembler struct {
    generator Generator
    output    string
}

func (a *Assembler) Assemble(actions []Action) error {
    // Generate and write command files
}
```

### Configuration

**File**: `config.go`

Module configuration options.

```go
type Config struct {
    Framework     string   // "cobra" or "kingpin"
    OutputDir     string   // Output directory for generated commands
    PackageName   string   // Package name for commands
    IncludeTests  bool     // Generate test files
}
```

## Annotation Syntax

Define commands using annotations in Go code:

```go
// @gometa:command name="create-user" description="Create a new user"
// @flag name="email" type="string" required=true description="User email"
// @flag name="admin" type="bool" default="false" description="Admin privileges"
// @arg name="username" type="string" required=true description="Username"
func CreateUserAction(username string, email string, admin bool) error {
    // Implementation
    return nil
}
```

### Annotation Format

```
@gometa:command name="command-name" description="Description" [aliases="alias1,alias2"]
@flag name="flag-name" [short="f"] type="type" [default="value"] [required=true] description="Description"
@arg name="arg-name" type="type" [required=true] description="Description"
```

**Supported Types**:
- `string`
- `int`, `int64`
- `bool`
- `float64`
- `[]string` (string slice)

## Usage Example

### 1. Define Action with Annotations

```go
// app/actions/user.go

package actions

import "fmt"

// @gometa:command name="create-user" description="Create a new user account"
// @flag name="email" short="e" type="string" required=true description="User email address"
// @flag name="admin" short="a" type="bool" default="false" description="Grant admin privileges"
// @flag name="verbose" short="v" type="bool" default="false" description="Verbose output"
// @arg name="username" type="string" required=true description="Username for new account"
func CreateUserAction(username string, email string, admin bool, verbose bool) error {
    if verbose {
        fmt.Printf("Creating user: %s (%s)\n", username, email)
    }

    // Create user logic

    if verbose {
        fmt.Printf("User created successfully. Admin: %v\n", admin)
    }

    return nil
}
```

### 2. Generate Command

Run GoMeta compile:

```bash
gometa compile
```

### 3. Generated Command File

```go
// cmd/create_user.go

package cmd

import (
    "github.com/spf13/cobra"
    "myapp/app/actions"
)

var createUserCmd = &cobra.Command{
    Use:   "create-user [username]",
    Short: "Create a new user account",
    Args:  cobra.ExactArgs(1),
    RunE:  runCreateUser,
}

func init() {
    createUserCmd.Flags().StringP("email", "e", "", "User email address")
    createUserCmd.MarkFlagRequired("email")

    createUserCmd.Flags().BoolP("admin", "a", false, "Grant admin privileges")
    createUserCmd.Flags().BoolP("verbose", "v", false, "Verbose output")

    rootCmd.AddCommand(createUserCmd)
}

func runCreateUser(cmd *cobra.Command, args []string) error {
    username := args[0]
    email, _ := cmd.Flags().GetString("email")
    admin, _ := cmd.Flags().GetBool("admin")
    verbose, _ := cmd.Flags().GetBool("verbose")

    return actions.CreateUserAction(username, email, admin, verbose)
}
```

### 4. Use Generated Command

```bash
# Help
./myapp create-user --help

# Create user
./myapp create-user john --email john@example.com

# Create admin user with verbose output
./myapp create-user admin --email admin@example.com --admin --verbose
```

## Processing Pipeline

1. **Parse Go Files**
   - Scan `app/actions/` directory
   - Extract functions with `@gometa:command` annotations
   - Parse flags and arguments

2. **Validate Actions**
   - Ensure required fields present
   - Validate type specifications
   - Check for naming conflicts

3. **Generate Commands**
   - Use CobraGenerator or KingpinGenerator
   - Generate command files
   - Generate test files (if enabled)

4. **Register Commands**
   - Import generated commands in root.go
   - Wire up command tree

## Configuration

Configure in `gometa.yaml`:

```yaml
commandreg:
  framework: "cobra"           # CLI framework
  output_dir: "./cmd"          # Output directory
  package_name: "cmd"          # Package name
  include_tests: true          # Generate tests
  actions_dir: "./app/actions" # Actions source directory
```

## Testing

**File**: `commandreg_test.go`, `cobra_generator_test.go`

Test command generation:

```bash
go test ./modules/commandreg/...
```

Tests verify:
- Annotation parsing
- Command generation
- Flag and argument handling
- Integration with Cobra

## Error Handling

Common errors:
- **Invalid annotations**: Malformed `@gometa:command` syntax
- **Type mismatches**: Handler function signature doesn't match annotations
- **Duplicate commands**: Multiple actions with same name
- **Missing required fields**: Command missing name or description

## Advanced Features

### Command Groups

Group related commands:

```go
// @gometa:command name="user:create" description="Create user" group="user"
// @gometa:command name="user:delete" description="Delete user" group="user"
```

Generates:
```
myapp user create
myapp user delete
```

### Command Aliases

```go
// @gometa:command name="create-user" aliases="cu,user-create"
```

### Persistent Flags

Flags available to all subcommands:

```go
// @gometa:command name="user" description="User management"
// @persistent-flag name="config" type="string" description="Config file"
```

## Dependencies

- **parser**: Parses Go files for annotations
- **cobra**: CLI framework (github.com/spf13/cobra)
- **kingpin**: Alternative CLI framework (optional)

## Module Execution

**Priority**: `PriorityNormal`

**Dependencies**: `["parser"]`

**Lifecycle**:
1. `Init()`: Load configuration, initialize generator
2. `Process()`: Parse actions, generate commands
3. `Shutdown()`: Cleanup

## See Also

- [cmd/](../../cmd/) - CLI command implementations
- [modules/parser/](../parser/) - Annotation parsing
- [CLAUDE.md](../../CLAUDE.md) - CLI architecture
