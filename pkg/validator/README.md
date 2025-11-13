# pkg/validator - Input Validation Package

## Overview

The `pkg/validator` package provides input validation for CLI arguments, configuration files, and user-provided data. It ensures data integrity before processing.

## Purpose

- Validate CLI inputs and flags
- Validate configuration files (`gometa.yaml`)
- Validate user models and annotations
- Provide clear error messages for invalid data

## Key Types

```go
type Validator struct {
    rules map[string][]Rule
}

type Rule interface {
    Validate(value interface{}) error
}
```

## Usage Examples

### Basic Validation

```go
import "github.com/kousha/gometa/pkg/validator"

// Create validator
v := validator.New()

// Validate struct
type Config struct {
    Name  string `validate:"required,min=3,max=50"`
    Port  int    `validate:"required,min=1,max=65535"`
    Email string `validate:"required,email"`
}

config := Config{Name: "myapp", Port: 8080, Email: "user@example.com"}
if err := v.Validate(config); err != nil {
    fmt.Println("Validation errors:", err)
}
```

### Custom Validation Rules

```go
// Register custom rule
v.RegisterRule("username", func(value interface{}) error {
    username := value.(string)
    if len(username) < 3 {
        return errors.New("username must be at least 3 characters")
    }
    if !regexp.MustCompile(`^[a-zA-Z0-9_]+$`).MatchString(username) {
        return errors.New("username can only contain letters, numbers, and underscores")
    }
    return nil
})

// Use custom rule
type User struct {
    Username string `validate:"required,username"`
}
```

### Validation in CLI Commands

```go
// cmd/init.go
func runInit(cmd *cobra.Command, args []string) error {
    projectName := args[0]
    module, _ := cmd.Flags().GetString("module")

    // Validate inputs
    v := validator.New()

    if err := v.ValidateProjectName(projectName); err != nil {
        return fmt.Errorf("invalid project name: %w", err)
    }

    if err := v.ValidateModulePath(module); err != nil {
        return fmt.Errorf("invalid module path: %w", err)
    }

    // Proceed with initialization
    return nil
}
```

## Built-in Validation Rules

| Rule | Description | Example |
|------|-------------|---------|
| `required` | Field must not be empty | `Name string 'validate:"required"'` |
| `min=N` | Minimum length/value | `Port int 'validate:"min=1"'` |
| `max=N` | Maximum length/value | `Port int 'validate:"max=65535"'` |
| `email` | Valid email format | `Email string 'validate:"email"'` |
| `url` | Valid URL format | `Homepage string 'validate:"url"'` |
| `alpha` | Alphabetic characters only | `Name string 'validate:"alpha"'` |
| `alphanum` | Alphanumeric only | `Username string 'validate:"alphanum"'` |
| `numeric` | Numeric only | `Code string 'validate:"numeric"'` |

## Error Handling

Validation errors provide detailed information:

```go
err := v.Validate(config)
if err != nil {
    if validationErr, ok := err.(*validator.ValidationError); ok {
        for _, fieldErr := range validationErr.Errors {
            fmt.Printf("Field: %s, Error: %s\n", fieldErr.Field, fieldErr.Message)
        }
    }
}
```

## Testing

```bash
go test ./pkg/validator/...
```

## Dependencies

- `github.com/go-playground/validator/v10` - Validation engine

## See Also

- [cmd/](../../cmd/) - CLI commands using validation
- [internal/config/](../../internal/config/) - Configuration validation
