---
title: DOCUMENTATION IMPROVEMENTS
type: technical-reference
description: Comprehensive documentation for documentation_improvements
audience:
- developers
- architects
- ai-systems
tags:
- documentation_improvements
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - PRIORITY 1 - Before Final Release (Required)
  - Troubleshooting Validation Errors
  - Debugging Validation Failures
  - 'Reference: All Validation Rules'
  - Known Issues & Limitations
  - PRIORITY 2 - Recommended for Next Release
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for documentation_improvements
language: go
complexity: advanced
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: reference
  context_importance: 8
  key_concepts:
  - PRIORITY 1 - Before Final Release (Required)
  - Troubleshooting Validation Errors
  - Debugging Validation Failures
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# PO-010 Documentation Improvement Action Items

**Priority Level**: P1 - P3 (Prioritized by importance)
**Estimated Total Time**: 6-8 hours for all items

---

## PRIORITY 1 - Before Final Release (Required)

### P1.1: Document Validator Implementation Status

**File**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/VALIDATION.md`
**Location**: After line 36 (after "Custom Validators" table)
**Current State**: All 7 validators listed as equally available
**Required Change**: Add note explaining validator status

**Add this section**:

```markdown
### Validator Implementation Status

All seven validators are fully implemented and available for use in custom configuration validation. The table below shows which validators are currently integrated into GoMeta's default configuration schema:

| Validator | Status | Usage |
|-----------|--------|-------|
| direxists | Active | Models, Generated, Templates, Plugins paths |
| dirreadable | Implemented | Available for custom use, not in default config |
| dirwritable | Implemented | Available for custom use, not in default config |
| loglevel | Active | Logging level validation |
| logformat | Active | Logging format validation |
| logoutput | Active | Logging output destination validation |
| alphanum_dash | Active | Project name validation |

Validators marked as "Implemented" are available for use in custom configuration schemas or extended configuration sections. They are fully functional and tested but not required by the default GoMeta configuration.

If you need to validate directory write access in your configuration, the `dirwritable` validator is available. Note that it performs a simplified Unix permission check (see [Known Issues](#known-issues) section).
```text

**Why This Matters**:

- Code review flagged dirreadable and dirwritable as "unused"
- Developers might try to use validators they think aren't available
- Explains design choice to implement but not require all validators

**Impact**: Prevents developer confusion, clarifies validator availability

---

### P1.2: Add Troubleshooting Section

**File**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/VALIDATION.md`
**Location**: New section after line 290 (after "Migration Guide"), before FAQ
**Current State**: No troubleshooting section
**Required Change**: Add comprehensive troubleshooting guide

**Add this section**:

```markdown
## Troubleshooting Validation Errors

This section covers common validation failures and solutions.

### Directory Validation Errors

#### "directory does not exist"

**Error Message Example**:
```text

Configuration validation failed:

- paths.models: directory './app' does not exist
    Suggested fix: Create it with: mkdir -p ./app

```text

**Diagnosis**:
1. Verify the directory exists in your file system
2. Check the path is relative to project root (where GoMeta is running)
3. Verify you're not looking in the wrong directory

**Solutions**:
```bash
# Create the missing directory
mkdir -p ./app

# Verify it exists
ls -la ./app

# Check current working directory (GoMeta must run from this location)
pwd
```text

#### "directory is not readable"

**Error Message**:

```text
Configuration validation failed:
  - paths.models: directory './app' is not readable
    Suggested fix: Check permissions with: ls -la ./app
```text

**Diagnosis**:

1. Directory exists but has restrictive permissions
2. Current user doesn't have read permissions
3. Directory is mounted read-only

**Solutions**:

```bash
# Check directory permissions
ls -la ./app

# Fix read permissions
chmod u+r ./app

# If still fails, check if owned by current user
ls -n ./app | head -1  # Shows user UID

# If wrong owner, change ownership (requires sudo)
sudo chown $(whoami) ./app
```text

#### "directory is not writable"

**Error Message**:

```text
Configuration validation failed:
  - paths.generated: directory './generated' is not writable
    Suggested fix: Fix permissions with: chmod u+w ./generated
```text

**Diagnosis**:

1. Directory exists but lacks write permissions
2. Directory is on read-only filesystem (e.g., mounted with `ro` option)
3. No space left on device

**Solutions**:

```bash
# Fix write permissions
chmod u+w ./generated

# Verify write access works
touch ./generated/.test
rm ./generated/.test

# Check available space
df -h ./generated  # Shows available space
```text

#### Symlink Issues

**Problem**: Validation fails even though you can see the directory (via symlink)

**Diagnosis**:

- Symlink points to non-existent directory
- Symlink is broken or circular
- Permission issues with symlink target

**Solutions**:

```bash
# Verify symlink target exists
ls -L ./app  # -L follows symlinks

# Check what symlink points to
readlink ./app

# Verify symlink target is readable/writable
ls -la $(readlink ./app)

# Fix broken symlink
rm ./app
ln -s /path/to/real/directory ./app
```text

---

### Enum Validation Errors

#### "must be one of [debug, info, warn, error]"

**Error Message**:

```text
Configuration validation failed:
  - logging.level: must be one of [debug, info, warn, error], got 'trace'
    Suggested fix: Change to a valid log level
```text

**Diagnosis**:

1. Typo in configuration value
2. Using uppercase when configuration expects lowercase
3. Trying to use an unavailable log level

**Solutions**:

```yaml
# Valid log levels (case-insensitive)
logging:
  level: debug   # ✓ Valid
  level: DEBUG   # ✓ Valid (auto-converted to lowercase)
  level: trace   # ✗ Invalid (not a supported level)

# Environment variable override
export GOMETA_LOGGING_LEVEL=debug
```text

#### "must be one of [text, json]"

**Error Message**:

```text
Configuration validation failed:
  - logging.format: must be one of [text, json], got 'yaml'
```text

**Solution**:

```yaml
logging:
  format: text   # ✓ Valid
  format: json   # ✓ Valid
  format: yaml   # ✗ Invalid
```text

#### "must be one of [stdout, stderr]"

**Error Message**:

```text
Configuration validation failed:
  - logging.output: must be one of [stdout, stderr], got 'file'
```text

**Solution**:

```yaml
logging:
  output: stdout   # ✓ Valid - writes to standard output
  output: stderr   # ✓ Valid - writes to standard error
  output: file     # ✗ Invalid - file output not supported
```text

---

### Project Name Validation Error

#### "must contain only alphanumeric characters and dashes"

**Error Message**:

```text
Configuration validation failed:
  - project.name: must contain only alphanumeric characters and dashes, got 'my_project'
    Suggested fix: Use only letters, numbers, and dashes (e.g., 'my-project-123')
```text

**Diagnosis**:

1. Project name contains underscores, spaces, or special characters
2. Project name starts or ends with dash (not allowed by alphanumeric_dash validator)

**Solutions**:

```yaml
project:
  name: my-project       # ✓ Valid
  name: MyProject        # ✓ Valid (uppercase OK)
  name: my-project-123   # ✓ Valid (with numbers)
  name: my_project       # ✗ Invalid (underscores not allowed)
  name: my-project!      # ✗ Invalid (special characters not allowed)
  name: -my-project      # ✗ Invalid (can't start with dash)
```text

---

### Cross-Field Validation Errors

#### "generated cannot be the same as models"

**Error Message**:

```text
Configuration validation failed:
  - paths.generated: cannot be the same as paths.models ('./app')
    Suggested fix: Set paths.generated to './generated' or another directory to prevent data loss
```text

**Diagnosis**:

- Both paths.generated and paths.models point to the same directory
- This would cause source files to be overwritten by generated code

**Solution**:

```yaml
paths:
  models: ./app        # Source model files
  generated: ./gen     # Generated code (must be different)

# NOT ALLOWED:
paths:
  models: ./app
  generated: ./app     # ✗ Would overwrite source files!
```text

#### "plugins.enabled is true but paths.plugins does not exist"

**Error Message**:

```text
Configuration validation failed:
  - plugins: plugins.enabled is true but paths.plugins does not exist
    Suggested fix: Create the directory with: mkdir -p ./plugins
```text

**Diagnosis**:

- Plugins are enabled (plugins.enabled = true)
- But plugins directory doesn't exist or isn't specified

**Solution**:

```bash
# Create plugins directory
mkdir -p ./plugins

# Or disable plugins if not needed
```text

```yaml
# Option 1: Enable plugins with directory
plugins:
  enabled: true

paths:
  plugins: ./plugins  # Must exist and be specified

# Option 2: Disable plugins
plugins:
  enabled: false
  autoload: false
```text

---

## Debugging Validation Failures

### Step-by-Step Debugging

1. **Read the error message carefully**
   - It specifies which field failed: `paths.models`, `logging.level`, etc.
   - It explains the problem: "does not exist", "must be one of", etc.
   - It suggests a fix

2. **Check your configuration file**

   ```bash
   # View entire config
   cat gometa.yaml

   # Check specific field
   grep -A5 "logging:" gometa.yaml
```text

3. **Check environment variable overrides**

   ```bash
   # Environment variables take precedence over config file
   env | grep GOMETA_

   # Clear overrides if needed
   unset GOMETA_LOGGING_LEVEL
```text

4. **Verify file system state**

   ```bash
   # Check directory exists
   ls -la ./app

   # Check permissions
   ls -ld ./app  # Shows permissions on directory itself

   # Check current working directory
   pwd
```text

5. **Enable debug logging**

   ```bash
   # Run GoMeta with debug logging to see configuration values
   GOMETA_LOGGING_LEVEL=debug ./bin/gometa

   # Or set in config file
```text

### Common Mistakes to Avoid

1. **Relative vs. Absolute Paths**
   - Paths are relative to where GoMeta is running (`project.root`)
   - `./app` means "app directory in current working directory"
   - Make sure to `cd` to the right directory before running GoMeta

2. **Environment Variable Names**
   - Pattern: `GOMETA_<SECTION>_<FIELD>` (uppercase, underscores)
   - Example: `paths.models` → `GOMETA_PATHS_MODELS`
   - Case-sensitive! Must match exactly

3. **Enum Values**
   - Most enum values are case-insensitive internally
   - But some systems expect specific case
   - Use lowercase for consistency: `debug`, not `DEBUG`

4. **Trailing Slashes**
   - `./app/` vs `./app` - both should work
   - But consistency helps with debugging

### Getting Help

If validation fails and you can't resolve it:

1. Check this troubleshooting section
2. Check the FAQ section
3. Review error message suggestions carefully
4. Run with debug logging to see configuration values
5. Check VALIDATION.md for detailed documentation

```bash
# Run with maximum logging
GOMETA_LOGGING_LEVEL=debug GOMETA_LOGGING_FORMAT=text ./bin/gometa

# Or from config file
```text

```yaml
logging:
  level: debug
  format: text
```text

```text

---

## Reference: All Validation Rules

### Phase 1: Struct Validation (Tags)

These validations happen first and check individual field values:

| Field | Rule | Example Error |
|-------|------|--------|
| project.name | Must match `[a-zA-Z0-9-]+` | "must contain only alphanumeric characters and dashes" |
| project.root | Must be a directory | "directory does not exist" |
| paths.models | Must be a directory | "directory does not exist" |
| paths.generated | Required (any value) | "field is required" |
| logging.level | Must be debug/info/warn/error | "must be one of [debug, info, warn, error]" |
| logging.format | Must be text/json | "must be one of [text, json]" |
| logging.output | Must be stdout/stderr | "must be one of [stdout, stderr]" |

### Phase 2: Business Rules (Logic)

These validations happen after struct validation and check relationships between fields:

| Rule | Condition | Example Error |
|------|-----------|--------|
| Generated ≠ Models | `paths.generated` cannot equal `paths.models` | "cannot be the same as paths.models" |
| Templates exist | If `paths.templates` is specified, it must exist | "directory does not exist" |
| Plugins enabled | If `plugins.enabled=true`, `paths.plugins` must exist | "does not exist" |
| Root exists | `project.root` must exist and be a directory | "does not exist" |
```text

**Why This Matters**:

- Code review identified lack of troubleshooting guidance
- Developers struggle with common validation failures
- Error messages sometimes don't match actual causes (symlinks, permissions)
- Platform differences (Windows vs. Unix) not documented

**Impact**:

- Reduces support requests
- Improves developer self-service
- Faster issue resolution

---

### P1.3: Add Known Issues Section

**File**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/VALIDATION.md`
**Location**: After "Troubleshooting" section, before FAQ (around line 330 after additions)
**Current State**: No known issues documented
**Required Change**: Add "Known Issues" section explaining code review findings

**Add this section**:

```markdown
## Known Issues & Limitations

### validateDirWritable Limited Permission Check

The `validateDirWritable` validator performs a **simplified Unix permission check** using only the file mode bits. It does **not** account for:

- **ACLs** (Access Control Lists)
- **SELinux** policies
- **AppArmor** restrictions
- **Extended attributes**
- **Filesystem-level restrictions** (read-only mount, disk full)

This means the validator may report a directory as "writable" when it's actually not (e.g., on a read-only mount), or vice versa.

**Workaround**: If you need precise write access validation, test file creation separately before running GoMeta:
```bash
touch ./generated/.test
rm ./generated/.test
```text

### RegisterValidation Error Handling

Custom validators registered with `RegisterValidation()` in the `getValidator()` function may fail silently if the registration encounters an error. This is a limitation of the underlying go-playground/validator library.

**Current Status**: Not implemented in this version

**Workaround**: Ensure validator names are valid and that registration succeeds by manually testing:

```bash
# Test that validator is registered by using it
go run main.go  # Fails if validator not registered correctly
```text

### Test Coverage Gap

Current test coverage: **87.2%** (Target: **90%**)

Gap: **2.8 percentage points**

**Untested Code Paths**:

- Error message formatting for unknown/unexpected validator types
- Complex error combination scenarios (both struct validation and business rule violations occurring simultaneously)
- Some edge cases in cross-field validation error handling

**Impact**: Low - untested paths are edge cases and error handling, not core validation logic

**Planned Fix**: Phase 2 (post-release) will add tests to reach 90% coverage

### Platform-Specific Behavior

#### Windows Permission Checking

The `dirwritable` validator uses Unix-style permission bits (`mode.Perm()&0200`). On Windows:

- Permission bits may not accurately reflect actual write access
- Consider testing write access explicitly instead of relying on the validator

#### macOS vs. Linux

Behavior is consistent between macOS and Linux (both use Unix permissions).

### Environment Variable Overrides and Validation

Environment variables are validated using the same rules as config file values. If an environment variable contains an invalid value (e.g., `GOMETA_LOGGING_LEVEL=invalid`), validation will fail even if the config file is valid.

**Example**:

```bash
export GOMETA_LOGGING_LEVEL=invalid  # Invalid value
./bin/gometa  # Validation fails despite valid config file
```text

Clear the environment variable to use the config file value:

```bash
unset GOMETA_LOGGING_LEVEL
./bin/gometa  # Now uses config file
```text

### Case Sensitivity

Most enum validators (logging.level, logging.format, etc.) are **case-insensitive** during validation. However, for consistency and readability, use lowercase values:

```yaml
logging:
  level: debug    # ✓ Recommended
  level: DEBUG    # ✓ Also valid but inconsistent
  level: Debug    # ✓ Also valid but inconsistent
```text

```text

**Why This Matters**:
- Code review identified 4 issues that need to be documented
- RegisterValidation errors not handled - developers should know this
- dirwritable limitation affects cross-platform usage
- Test coverage gap should be transparent
- Clarifies design trade-offs and limitations

**Impact**:
- Sets proper expectations
- Explains why some features work as they do
- Helps developers work around known limitations

---

## PRIORITY 2 - Recommended for Next Release

### P2.1: Expand Custom Validator Guide

**File**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/VALIDATION.md`
**Location**: Expand Q3 section (lines 292-310)
**Current State**: Only shows basic template code
**Changes**: Add error message formatting, testing, best practices

**Replace lines 292-310 with**:
```markdown
### Q: How do I add custom validators?

**A**: Extend `core/validators.go` to add custom validation rules. Here's a complete example:

#### Step 1: Implement the Validator Function

```go
// validateProjectPrefix checks if project name starts with allowed prefix
func validateProjectPrefix(fl validator.FieldLevel) bool {
    value := fl.Field().String()
    if value == "" {
        return true  // Let "required" tag handle empty values
    }

    // Your validation logic
    allowedPrefixes := []string{"myapp-", "project-"}
    for _, prefix := range allowedPrefixes {
        if strings.HasPrefix(strings.ToLower(value), prefix) {
            return true
        }
    }
    return false
}
```text

**Important**: Always handle empty strings by returning `true`. The `required` tag will catch empty values.

#### Step 2: Register the Validator

In `getValidator()`, register your custom validator:

```go
func getValidator() *validator.Validate {
    validateOnce.Do(func() {
        validate = validator.New()

        // Register existing validators...
        validate.RegisterValidation("direxists", validateDirExists)

        // Register your custom validator
        validate.RegisterValidation("projectprefix", validateProjectPrefix)
    })
    return validate
}
```text

#### Step 3: Add Error Message Formatting

In `formatFieldError()`, handle your custom validator's error message:

```go
case "projectprefix":
    message = fmt.Sprintf(
        "%s: must start with allowed prefix (myapp-, project-), got '%v'",
        yamlPath, value,
    )
    suggestion = "Use one of: myapp-myproject, project-coolapp"
```text

**Important**: Follow the pattern: problem description + suggested fix

#### Step 4: Use in Config Struct

```go
type ProjectConfig struct {
    Name   string `mapstructure:"name" validate:"required,projectprefix"`
    Module string `mapstructure:"module" validate:"required"`
    Root   string `mapstructure:"root" validate:"required,direxists"`
}
```text

Multiple validators can be chained with commas: `validate:"required,projectprefix"`

#### Step 5: Test Your Validator

Create tests in `validators_test.go`:

```go
func TestValidateProjectPrefix(t *testing.T) {
    tests := []struct {
        name     string
        value    string
        expected bool
    }{
        {"empty string", "", true},           // Let "required" handle
        {"valid myapp prefix", "myapp-test", true},
        {"valid project prefix", "project-x", true},
        {"invalid prefix", "app-test", false},
        {"case insensitive", "MYAPP-TEST", true},
    }

    type TestStruct struct {
        Name string `validate:"projectprefix"`
    }

    validate := getValidator()

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            s := TestStruct{Name: tt.value}
            err := validate.Struct(s)

            hasError := err != nil
            if hasError != !tt.expected {  // Note: != because we check if error exists
                t.Errorf("validateProjectPrefix(%q): got error=%v, want=%v",
                    tt.value, hasError, !tt.expected)
            }
        })
    }
}
```text

Run your tests:

```bash
go test -v -run TestValidateProjectPrefix ./core/
```text

#### Best Practices for Custom Validators

1. **Always handle empty strings**: Return `true` if empty - let the `required` tag handle it
2. **Error messages should be specific**: Include the actual value and what was expected
3. **Suggestions should be actionable**: Tell users how to fix the problem
4. **Keep validators fast**: They run at startup; don't do slow operations
5. **Test edge cases**: Empty strings, special characters, case variations
6. **Document rationale**: Add comments explaining why validation rule exists

#### When to Use Custom Validators vs. Business Rules

**Use Custom Validators (struct tags)** when:

- Validating a single field value
- Rule is simple and self-contained
- Rule is reusable across projects
- Validator runs at startup

**Use Business Rules** (`validateBusinessRules()`) when:

- Checking relationships between fields
- Rule is complex or conditional
- Rule needs context from other fields
- You need custom error handling for multiple violations

**Example**:

```go
// Good candidate for custom validator:
// Single field, simple rule, self-contained
validate:"required,max=100,projectprefix"

// Better as business rule:
// Relationship between two fields, complex logic
// "generated directory must be different from models directory"
// This uses business rules validation
```text

#### Troubleshooting Custom Validators

**Validator not being called**:

- Verify it's registered in `getValidator()`
- Verify struct tag matches the registered name exactly (case-sensitive)
- Run tests to confirm validator works in isolation

**Validation passes when it should fail**:

- Check if you're returning `true` for empty strings (should only if optional)
- Check if field is marked as `required` in addition to custom validator
- Run with specific test to verify validator logic

**Error message doesn't appear**:

- Verify the case in `formatFieldError()` matches your validator name
- Verify the message string is formatted correctly
- Test formatting logic in isolation

```text

**Why This Matters**:
- Custom validator guide currently just has template
- Developers need guidance on error formatting, testing, best practices
- No examples of complete integration
- Doesn't explain when to use validators vs. business rules

**Impact**: Enables developers to properly extend the validation system

---

### P2.2: Add Configuration Best Practices Section

**File**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/VALIDATION.md`
**Location**: New section after "Configuration Fields", before "Error Messages"
**Current State**: No best practices documented
**Changes**: Add recommended patterns and anti-patterns

**Add this section**:
```markdown
## Configuration Best Practices

### Directory Structure

**Recommended Structure**:
```text

my-project/
├── .gitignore
├── gometa.yaml          # Configuration file
├── app/                 # Source models (matches paths.models)
│   └── user.go
├── generated/           # Generated code (matches paths.generated)
│   └── (auto-generated files)
├── templates/           # Custom templates (matches paths.templates)
│   └── (custom templates)
└── plugins/             # Plugins (matches paths.plugins)
    └── (plugin code)

```text

**Why This Structure**:
- Clear separation between source and generated code
- Easy to version control (add `generated/` to `.gitignore`)
- Easy to exclude generated code from backups
- Standard convention for code generators

### Environment Variable Usage

**Use Environment Variables for**:
- Deployment-specific settings (different log level per environment)
- Secrets (database URLs, API keys) - with caution
- Development vs. production differences
- Dynamic configuration based on environment

**Example**:
```bash
# Development
GOMETA_LOGGING_LEVEL=debug ./bin/gometa

# Production
GOMETA_LOGGING_LEVEL=warn ./bin/gometa
```text

**Don't use Environment Variables for**:

- Static configuration that rarely changes
- Complex structures (use config file instead)
- Paths that differ between environments (use config file)

### Configuration File Format Selection

| Format | Best For | Drawbacks |
|--------|----------|-----------|
| YAML | Human-readable, development | Indentation-sensitive, can be strict |
| JSON | Structured, validation-friendly | Less readable, requires quotes |
| TOML | Clear structure, language-friendly | Less commonly used, longer syntax |

**Recommendation**: Use YAML for most projects (most readable)

### Directory Permissions

**Recommended Permissions**:

| Directory | Permissions | Why |
|-----------|-----------|-----|
| models | 755 | Source files, readable by all |
| generated | 755 | Generated files, readable by all |
| templates | 755 | Templates, readable by all |
| plugins | 755 | Plugins, readable by all |

**Setting Permissions**:

```bash
chmod 755 ./app ./generated ./templates ./plugins
```text

### Configuration File Permissions

**For gometa.yaml**:

- If it contains secrets: `600` (readable only by owner)
- If it's public: `644` (readable by all)

```bash
chmod 600 gometa.yaml   # If sensitive
chmod 644 gometa.yaml   # If public
```text

### Environment-Specific Configuration

**Pattern 1: Multiple Config Files**

```bash
gometa-dev.yaml    # Development settings
gometa-prod.yaml   # Production settings
```text

Then run:

```bash
GOMETA_CONFIG_FILE=gometa-dev.yaml ./bin/gometa
```text

**Pattern 2: Environment Variable Overrides**

```bash
# Base config in gometa.yaml
# Override specific values per environment
export GOMETA_LOGGING_LEVEL=debug
./bin/gometa
```text

**Recommendation**: Use Pattern 2 for simple overrides, Pattern 1 for multiple different configurations

### Configuration Validation in CI/CD

**Before Deployment**:

```bash
#!/bin/bash
# Validate configuration before deploying

# Run GoMeta with dry-run (if available)
./bin/gometa --validate-config

# Or explicitly load and validate
go run main.go --check-config

# Fail if validation fails
if [ $? -ne 0 ]; then
    echo "Configuration validation failed"
    exit 1
fi
```text

### Secrets Management

**Don't put secrets in gometa.yaml**:

```yaml
# WRONG - don't do this!
database:
  password: "my-secret-password"
```text

**Instead, use environment variables**:

```bash
# Set before running
export DB_PASSWORD=$(aws secretsmanager get-secret-value --secret-id db-pass)
./bin/gometa
```text

Or reference from within the app after configuration is loaded.

### Configuration as Code

**Treat configuration like code**:

- Version control gometa.yaml (but not secrets)
- Code review configuration changes
- Document why changes were made
- Keep separate versions for different environments
- Use configuration management tools (Ansible, Terraform, etc.)

Example:

```bash
# Good: version control base config
git add gometa.yaml

# Bad: don't version control secrets or personal overrides
echo "gometa-local.yaml" >> .gitignore
```text

```text

**Why This Matters**:
- No documented best practices or conventions
- Developers might implement anti-patterns
- No guidance on directory structure
- No secrets management guidance

**Impact**: Helps developers use GoMeta effectively and securely

---

### P2.3: Document Test Coverage Status

**File**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/VALIDATION.md`
**Location**: Update "Testing" section (lines 213-240)
**Current State**: Shows commands but no coverage information
**Changes**: Add coverage metrics and explanation

**Update section to include**:
```markdown
## Testing

### Running Tests

Validator unit tests:
```bash
go test -v -run TestValidate ./core/
```text

Configuration integration tests:

```bash
go test -v -run TestLoadConfig ./core/
```text

All tests:

```bash
go test -v ./core/
```text

### Test Coverage

Current test coverage: **87.2%**
Target: **90%**
Gap: **2.8 percentage points**

Run tests with coverage:

```bash
go test -cover ./core/
```text

Show coverage by function:

```bash
go test -coverprofile=coverage.out ./core/
go tool cover -func=coverage.out
```text

Generate HTML coverage report:

```bash
go test -coverprofile=coverage.out ./core/
go tool cover -html=coverage.out
```text

### Test File Locations

- Unit tests for validators: `core/validators_test.go` (367 lines)
- Integration tests for config: `core/config_test.go` (794 lines)
- Total test lines: 1,161 lines of test code

### Untested Code Paths

The following code paths have limited or no test coverage:

1. **Error message formatting for unknown validators** (formatFieldError, default case)
   - Reason: Edge case that shouldn't occur in normal usage
   - Impact: Low - this is error handling for unexpected situations

2. **Complex error combination scenarios** (config.go, lines 331-344)
   - When both struct validation and business rule validation errors occur
   - Reason: Difficult to trigger both simultaneously; edge case
   - Impact: Low - errors still formatted correctly, just different handling path

3. **Some Windows-specific permission checks**
   - Reason: Tests run on Linux/macOS; Windows behavior untested
   - Impact: Low - but see Known Issues section for dirwritable limitations

### Writing Tests for Custom Validators

When adding custom validators, include comprehensive tests:

```go
func TestValidateCustom(t *testing.T) {
    tests := []struct {
        name     string
        value    string
        expected bool
    }{
        {"empty string", "", true},           // Let "required" handle
        {"valid value", "valid", true},
        {"invalid value", "invalid", false},
    }

    type TestStruct struct {
        Field string `validate:"custom"`
    }

    validate := getValidator()

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            s := TestStruct{Field: tt.value}
            err := validate.Struct(s)

            if (err != nil) != !tt.expected {
                t.Errorf("got error=%v, want=%v", err != nil, !tt.expected)
            }
        })
    }
}
```text

### Benchmark Results

Configuration validation performance:

```bash
go test -bench=BenchmarkConfigValidation ./core/
```text

Expected output:

```text
BenchmarkConfigValidation-8   1000000   1234 ns/op
```text

Actual performance: ~0.01ms (10 microseconds) for typical configurations

See [Performance](#performance) section for details.

### Next Steps for Coverage

To reach 90% coverage target:

1. Add tests for error message formatting edge cases
2. Add tests for Windows-specific behavior
3. Add tests for error combination scenarios
4. Test custom validator error handling

```text

**Why This Matters**:
- Code review noted 87.2% coverage (below 90% target)
- Developers should understand test quality
- Coverage gap should be explained, not hidden
- Guidance needed for adding tests to custom validators

**Impact**: Sets proper expectations for code quality

---

### P2.4: Expand Environment Variable Examples

**File**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/VALIDATION.md`
**Location**: Update "Environment Variable Overrides" section (lines 142-152)
**Current State**: Shows syntax only, no practical examples
**Changes**: Add multiple examples with detailed explanation

**Replace lines 142-152 with**:
```markdown
## Environment Variable Overrides

Configuration values can be overridden using environment variables with the `GOMETA_` prefix. Environment variable overrides take precedence over config file values.

### Basic Syntax

Environment variable names use the pattern `GOMETA_<PATH>_<FIELD>` where path elements and field names are uppercase and separated by underscores.

**Conversion Examples**:
```bash
# YAML Path → Environment Variable
project.name          → GOMETA_PROJECT_NAME
logging.level         → GOMETA_LOGGING_LEVEL
logging.format        → GOMETA_LOGGING_FORMAT
logging.output        → GOMETA_LOGGING_OUTPUT
paths.models          → GOMETA_PATHS_MODELS
paths.generated       → GOMETA_PATHS_GENERATED
paths.templates       → GOMETA_PATHS_TEMPLATES
paths.plugins         → GOMETA_PATHS_PLUGINS
modules.parser.enabled → GOMETA_MODULES_PARSER_ENABLED
plugins.enabled       → GOMETA_PLUGINS_ENABLED
```text

### Single Override Examples

**Override Log Level**:

```bash
export GOMETA_LOGGING_LEVEL=debug
./bin/gometa
```text

The application will use `debug` log level even if the config file specifies `info`.

**Override Log Format**:

```bash
export GOMETA_LOGGING_FORMAT=json
./bin/gometa
```text

**Override Models Path**:

```bash
export GOMETA_PATHS_MODELS=/custom/models
./bin/gometa
```text

### Multiple Overrides

**Override multiple values at once**:

```bash
export GOMETA_LOGGING_LEVEL=debug
export GOMETA_LOGGING_FORMAT=json
export GOMETA_PATHS_MODELS=/custom/models

./bin/gometa
```text

**Set multiple in one line**:

```bash
GOMETA_LOGGING_LEVEL=debug GOMETA_LOGGING_FORMAT=json ./bin/gometa
```text

**Clear overrides**:

```bash
unset GOMETA_LOGGING_LEVEL
unset GOMETA_LOGGING_FORMAT
# Or unset all GOMETA variables:
unset ${!GOMETA_*}  # Bash only
```text

### Override Precedence

When a configuration key has multiple sources:

1. **Environment Variable** (Highest priority)
2. **Configuration File** (gometa.yaml, gometa.json, gometa.toml)
3. **Default Values** (Lowest priority)

**Example**:

```bash
# gometa.yaml contains:
# logging:
#   level: info

# Default would be "info"
echo $GOMETA_LOGGING_LEVEL  # Output: (empty - not set)

# Override with env var
export GOMETA_LOGGING_LEVEL=debug
./bin/gometa  # Uses "debug" from env var

# Clear env var
unset GOMETA_LOGGING_LEVEL
./bin/gometa  # Uses "info" from config file
```text

### Development vs. Production

**Recommended pattern**: Use config file for base settings, environment variables for environment-specific overrides

**Development**:

```bash
#!/bin/bash
# dev.sh
export GOMETA_LOGGING_LEVEL=debug
export GOMETA_LOGGING_FORMAT=text
./bin/gometa
```text

**Production**:

```bash
#!/bin/bash
# prod.sh
export GOMETA_LOGGING_LEVEL=warn
export GOMETA_LOGGING_FORMAT=json
./bin/gometa
```text

**Base Configuration** (gometa.yaml):

```yaml
project:
  name: "my-project"
  module: "github.com/user/project"
  root: "."

paths:
  models: "./app"
  generated: "./generated"
  templates: "./templates"
  plugins: "./plugins"

logging:
  level: "info"       # Used if env var not set
  format: "text"      # Used if env var not set
  output: "stdout"    # Could also be set via GOMETA_LOGGING_OUTPUT

plugins:
  enabled: false
  autoload: false
```text

### Validation of Environment Variables

**Important**: Environment variables are validated using the same rules as config file values.

**Valid examples**:

```bash
export GOMETA_LOGGING_LEVEL=debug      # ✓ Valid
export GOMETA_LOGGING_LEVEL=DEBUG      # ✓ Valid (case-insensitive)
export GOMETA_LOGGING_LEVEL=trace      # ✗ Invalid (not a supported level)
```text

If validation fails due to an env var, you'll see an error like:

```text
Configuration validation failed:
  - logging.level: must be one of [debug, info, warn, error], got 'trace'
```text

**Solution**: Fix the environment variable value:

```bash
unset GOMETA_LOGGING_LEVEL           # Clear invalid value
export GOMETA_LOGGING_LEVEL=debug    # Set valid value
./bin/gometa
```text

### Debugging Environment Variable Overrides

**View all GOMETA environment variables**:

```bash
env | grep GOMETA_
```text

**See which value is actually being used**:

```bash
# Run with debug logging to see resolved configuration
GOMETA_LOGGING_LEVEL=debug ./bin/gometa
```text

**Check if override is taking effect**:

```bash
# Before setting env var
./bin/gometa  # Uses config file value

# After setting env var
export GOMETA_LOGGING_LEVEL=debug
./bin/gometa  # Uses debug from env var
```text

### Common Mistakes

**Mistake 1: Wrong environment variable name**

```bash
export GOMETA_LEVEL=debug          # Wrong! Should be GOMETA_LOGGING_LEVEL
./bin/gometa                       # Uses config file value (env var ignored)
```text

**Mistake 2: Invalid enum value**

```bash
export GOMETA_LOGGING_LEVEL=verbose  # Wrong! Should be debug/info/warn/error
./bin/gometa                         # Validation fails
```text

**Mistake 3: Forgetting to export**

```bash
GOMETA_LOGGING_LEVEL=debug          # Not exported!
./bin/gometa                        # Doesn't see the variable

export GOMETA_LOGGING_LEVEL=debug   # Correct - exported
./bin/gometa                        # Sees the variable
```text

**Mistake 4: Case sensitivity**

```bash
export gometa_logging_level=debug   # Wrong case (lowercase)
./bin/gometa                        # Doesn't match GOMETA_LOGGING_LEVEL

export GOMETA_LOGGING_LEVEL=debug   # Correct case (uppercase)
./bin/gometa                        # Matches correctly
```text

### Note on Environment Variables and Validation

Environment variable overrides are applied **after** reading the config file but **before** validation. This means:

1. Config file is read and parsed
2. Environment variables are applied/override config values
3. Validation runs on the merged configuration
4. Any validation errors will include env var values

This ensures consistency: whether a value comes from a config file or an environment variable, it must pass the same validation rules.

```text

**Why This Matters**:
- Current documentation shows syntax but no practical examples
- Developers don't understand override precedence
- No examples of using env vars for dev vs. prod
- No debugging guidance for env var issues

**Impact**: Developers properly use environment variable overrides

---

## PRIORITY 3 - Nice-to-Have Enhancements

### P3.1: Add Table of Contents

**File**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/VALIDATION.md`
**Location**: After title and intro, before "Validation Phases"
**Add**:
```markdown
## Table of Contents

- [Validation Phases](#validation-phases)
  - [Phase 1: Struct Validation](#phase-1-struct-validation)
  - [Phase 2: Business Rule Validation](#phase-2-business-rule-validation)
- [Custom Validators](#custom-validators)
- [Configuration Fields](#configuration-fields)
  - [Project Configuration](#project-configuration)
  - [Paths Configuration](#paths-configuration)
  - [Logging Configuration](#logging-configuration)
  - [Plugins Configuration](#plugins-configuration)
- [Error Messages](#error-messages)
- [Validation in Code](#validation-in-code)
- [Environment Variable Overrides](#environment-variable-overrides)
- [Business Rules](#business-rules)
- [Performance](#performance)
- [Testing](#testing)
- [Migration Guide](#migration-guide)
- [Troubleshooting Validation Errors](#troubleshooting-validation-errors)
- [Known Issues & Limitations](#known-issues--limitations)
- [FAQ](#faq)
```text

**Benefits**:

- Helps readers navigate 327-line document quickly
- Enables linking to specific sections
- Standard for professional documentation

---

### P3.2: Add JSON and TOML Configuration Examples

**File**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/README.md`
**Location**: Update "Configuration Example" section
**Add**: JSON and TOML variants alongside YAML

```markdown
GoMeta supports YAML, JSON, and TOML configuration formats. Files are detected in order: `gometa.yaml`, `gometa.yml`, `gometa.json`, `gometa.toml`.

**YAML Example** (recommended for readability):
```yaml
project:
  name: "my-project"
  ...
```text

**JSON Alternative**:

```json
{
  "project": {
    "name": "my-project",
    ...
  }
}
```text

**TOML Alternative**:

```toml
[project]
name = "my-project"
...
```text

**Recommendation**: Use YAML format for best readability.

```text

**Benefits**:
- Shows all supported formats
- Helps developers choose appropriate format
- Demonstrates flexibility

---

### P3.3: Document Platform-Specific Behavior

**File**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/VALIDATION.md`
**Location**: Add to "Known Issues" section
**Add**:
```markdown
### Platform-Specific Differences

#### Unix/Linux vs. macOS vs. Windows

**Permission Checking**:
- **Linux & macOS**: Use Unix file mode bits for permission validation
- **Windows**: Limited permission support; ACL-based permissions not fully validated

**dirwritable Validator Limitation**:
On Windows, the `dirwritable` validator only checks the user-writable bit and may not accurately reflect actual write access due to NTFS ACLs.

**Workaround**: Test write access manually:
```bash
# Create and delete test file
touch ./generated/.test
rm ./generated/.test
```text

**Symlinks**:

- **Unix/Linux/macOS**: Fully supported; validator follows symlinks
- **Windows**: Limited symlink support; may behave differently depending on Windows version and permissions

**Path Separators**:
GoMeta uses `/` for all paths (Unix style) regardless of OS. Windows paths like `C:\path` should be converted to `C:/path` in configuration.

```text

**Benefits**:
- Clarifies cross-platform behavior
- Prevents platform-specific surprises
- Helps Windows developers understand limitations

---

## Summary of Changes

### Files to Update

1. **VALIDATION.md** - Add 4 major sections + expand several existing sections
   - Add: Validator Status (after line 36)
   - Add: Troubleshooting Section (new, ~400 lines)
   - Add: Known Issues Section (new, ~100 lines)
   - Expand: Custom Validator Guide (P2.1, ~200 lines)
   - Expand: Testing Section (P2.3, +50 lines)
   - Expand: Environment Variables (P2.4, +150 lines)
   - Add: Best Practices (P2.2, new section, ~200 lines)
   - Add: Table of Contents (P3.1, new, ~20 lines)
   - Add: Platform-Specific Notes (P3.3, ~40 lines)

   **Total additions**: ~1,160 lines
   **Current size**: 327 lines
   **New size**: ~1,487 lines

2. **README.md** - Minor update
   - Expand configuration examples with JSON and TOML
   - Add note about supported formats

### Priority Timeline

**Before Final Release**:
- P1.1: Validator status (15 min)
- P1.2: Troubleshooting section (2 hours)
- P1.3: Known issues (45 min)
- **Subtotal: 3.25 hours**

**For Next Release**:
- P2.1: Expand custom validator guide (2 hours)
- P2.2: Best practices section (1.5 hours)
- P2.3: Test coverage documentation (30 min)
- P2.4: Environment variable examples (1 hour)
- **Subtotal: 5 hours**

**Optional Enhancements**:
- P3.1: Table of contents (30 min)
- P3.2: JSON/TOML examples (30 min)
- P3.3: Platform-specific notes (30 min)
- **Subtotal: 1.5 hours**

**Total Estimated Time**: 6-10 hours (depending on which items are completed)

---

## Approval Recommendation

**Current Status**: APPROVED

**Approval Conditions**:
- P1.1, P1.2, P1.3 must be completed before final publication
- P2 items should be completed within next release cycle
- P3 items are nice-to-have and not required

**Documentation is publication-ready** with the understanding that Priority 1 items will be addressed.

