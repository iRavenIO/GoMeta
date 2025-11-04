---
title: "GoMeta Plugin SDK Developer Guide"
type: "Reference"
description: "1. [Introduction](#introduction)"
status: "published"
created: "2025-10-01"
updated: "2025-11-04"
tags:
  - "plugin-system"
  - "guide"
  - "technical-reference"
audience:
  - "developers"
  - "contributors"
  - "architects"
complexity: "intermediate"
---

# GoMeta Plugin SDK Developer Guide

## Table of Contents

1. [Introduction](#introduction)
2. [Getting Started](#getting-started)
3. [SDK Architecture](#sdk-architecture)
4. [Core Components](#core-components)
5. [Development Workflow](#development-workflow)
6. [API Reference](#api-reference)
7. [Best Practices](#best-practices)
8. [Troubleshooting](#troubleshooting)

## Introduction

The GoMeta Plugin SDK provides a comprehensive framework for developing plugins that extend GoMeta's functionality. It simplifies plugin development by offering:

- Base implementations for common functionality
- Type-safe context helpers
- Event-driven architecture
- Configuration management with hot-reload
- Structured logging and metrics
- Comprehensive testing utilities
- Code generation tools

### Why Use the SDK?

1. **Reduced Boilerplate** - Focus on business logic, not infrastructure
2. **Type Safety** - Prevent runtime errors with compile-time checks
3. **Best Practices** - Built-in patterns that follow Go conventions
4. **Testing Support** - Rich testing utilities for reliable plugins
5. **Quick Start** - Generate working plugins in seconds

## Getting Started

### Installation

```bash
go get github.com/kousha/gometa/sdk/plugin
```

### Quick Example

```go
package main

import (
    "github.com/kousha/gometa/sdk/plugin"
    gometaplugin "github.com/kousha/gometa/modules/plugin"
)

type MyPlugin struct {
    plugin.Base
}

func NewMyPlugin() *MyPlugin {
    return &MyPlugin{
        Base: plugin.NewBase(
            "my-plugin",
            "Description",
            "Author",
            plugin.Version{1, 0, 0},
        ),
    }
}

func (p *MyPlugin) Process(ctx *gometaplugin.Context) error {
    input := plugin.GetString(ctx, "input", "")
    // Process input...
    plugin.SetValue(ctx, "output", result)
    return nil
}

func main() {
    plugin.MustServe(NewMyPlugin())
}
```

### Using the Generator

```bash
# Interactive mode
gometa-plugin-gen

# Command-line mode
gometa-plugin-gen \
    --name="DataProcessor" \
    --type=processor \
    --author="Your Name" \
    --output=./my-processor
```

## SDK Architecture

```
sdk/
├── plugin/           # Core SDK components
│   ├── base.go      # Base plugin implementation
│   ├── context.go   # Context helpers
│   ├── events.go    # Event system
│   ├── config.go    # Configuration management
│   ├── logger.go    # Logging utilities
│   └── testing.go   # Testing framework
├── generator/       # Code generation
│   ├── scaffold.go  # Plugin scaffolding
│   ├── cli.go      # CLI interface
│   └── templates/   # Plugin templates
└── examples/        # Example plugins
```

## Core Components

### Base Plugin

The `Base` struct provides default implementations:

```go
type MyPlugin struct {
    plugin.Base  // Embed for default implementations
    // Custom fields...
}

// Automatically provides:
// - Name(), Version(), Description(), Author()
// - Init(), Shutdown()
// - Health(), Capabilities()
// - Metadata(), Validate()
```

### Context Helpers

Type-safe data access:

```go
// Get values with type safety
str := plugin.GetString(ctx, "key", "default")
num := plugin.GetInt(ctx, "key", 0)
data := plugin.GetMap(ctx, "key", nil)

// Set values
plugin.SetValue(ctx, "key", value)

// Check existence
if plugin.HasKey(ctx, "key") {
    // Key exists
}

// Transactions
tx := plugin.BeginTransaction(ctx)
tx.Set("key1", value1)
tx.Set("key2", value2)
tx.Commit()  // Atomic update
```

### Event System

Event-driven communication:

```go
// Subscribe to events
plugin.Subscribe(ctx, "data.*", func(data interface{}) error {
    // Handle event
    return nil
})

// Publish events
event := plugin.NewEvent("my.event", "source", data)
plugin.PublishTypedEvent(ctx, event)

// Lifecycle events
plugin.EmitStarted(ctx, pluginName)
plugin.EmitCompleted(ctx, pluginName, result)
plugin.EmitError(ctx, pluginName, err)

// Wait for events
result, err := plugin.WaitForEvent(ctx, "event.name", 5*time.Second)
```

### Configuration Management

Flexible configuration with validation:

```go
type Config struct {
    Host string `json:"host" validate:"required"`
    Port int    `json:"port" validate:"min=1,max=65535"`
}

// Load configuration
config := &Config{}
if err := plugin.LoadConfig(ctx, config); err != nil {
    return err
}

// Hot-reload support
mgr := plugin.NewConfigManager(config)
mgr.LoadFromFile("config.yaml")
mgr.OnChange(func(newConfig interface{}) {
    // Handle configuration change
})
mgr.StartWatcher()
```

### Logging

Structured logging with performance tracking:

```go
// Create logger
log := plugin.NewLogger(ctx)

// Log with fields
log.Info("Processing",
    "count", itemCount,
    "duration", duration,
)

// Track performance
defer plugin.TrackTime(log, "operation")()

// Performance logger
perf := plugin.NewPerformanceLogger(log)
defer perf.StartTimer("process")()

// ... do work ...

perf.LogSummary()  // Log all metrics
```

### Testing Framework

Comprehensive testing support:

```go
func TestMyPlugin(t *testing.T) {
    p := NewMyPlugin()
    ctx := plugin.NewTestContextWithLogger(t)

    // Set test data
    plugin.SetTestData(ctx, map[string]interface{}{
        "input": "test data",
    })

    // Run plugin
    err := p.Process(ctx.Context)

    // Assertions
    plugin.AssertNoError(t, err)
    plugin.AssertKeyExists(t, ctx, "output")
    plugin.AssertEventPublished(t, ctx, "plugin.completed")
}

// Table-driven tests
plugin.RunTableTests(t, []struct{
    Name      string
    Input     map[string]interface{}
    Expected  map[string]interface{}
    ShouldErr bool
}{
    // Test cases...
})
```

## Development Workflow

### 1. Generate Plugin Scaffold

```bash
gometa-plugin-gen --name="MyPlugin" --type=advanced
```

### 2. Implement Business Logic

Edit `plugin.go`:

```go
func (p *MyPlugin) Process(ctx *gometaplugin.Context) error {
    // Your implementation
}
```

### 3. Write Tests

Edit `plugin_test.go`:

```go
func TestMyPlugin_Process(t *testing.T) {
    // Test implementation
}
```

### 4. Build and Test

```bash
make test     # Run tests
make build    # Build plugin
make run      # Run locally
```

### 5. Deploy

```bash
cp my-plugin /path/to/plugins/
```

## API Reference

### Types

#### Version
```go
type Version struct {
    Major int
    Minor int
    Patch int
}
```

#### Event
```go
type Event struct {
    Name      string
    Source    string
    Timestamp time.Time
    Data      interface{}
    Metadata  map[string]interface{}
}
```

#### Transaction
```go
type Transaction struct {
    Set(key string, value interface{})
    Delete(key string)
    Commit()
    Rollback()
}
```

### Functions

#### Context Operations
- `GetString(ctx, key, default) string`
- `GetInt(ctx, key, default) int`
- `GetFloat(ctx, key, default) float64`
- `GetBool(ctx, key, default) bool`
- `GetTime(ctx, key, default) time.Time`
- `GetDuration(ctx, key, default) time.Duration`
- `GetStringSlice(ctx, key, default) []string`
- `GetMap(ctx, key, default) map[string]interface{}`
- `SetValue(ctx, key, value)`
- `HasKey(ctx, key) bool`
- `RemoveKey(ctx, key)`

#### Event Operations
- `PublishEvent(ctx, name, data) error`
- `Subscribe(ctx, pattern, handler) (string, error)`
- `Unsubscribe(ctx, subscriptionID) error`
- `EmitStarted(ctx, pluginName) error`
- `EmitCompleted(ctx, pluginName, result) error`
- `EmitError(ctx, pluginName, err) error`

#### Configuration
- `LoadConfig(ctx, config) error`
- `ValidateConfig(config) error`
- `GenerateSchema(config) (*ConfigSchema, error)`
- `SaveConfig(path, config) error`

#### Logging
- `NewLogger(ctx) *Logger`
- `TrackTime(logger, operation) func()`
- `LogError(logger, err, msg, args...)`
- `LogPanic(logger)`

#### Testing
- `NewTestContext() *TestContext`
- `SetTestData(ctx, data)`
- `AssertNoError(t, err)`
- `AssertKeyExists(t, ctx, key)`
- `AssertEventPublished(t, ctx, eventName)`

## Best Practices

### 1. Always Embed Base

```go
type MyPlugin struct {
    plugin.Base  // Always embed for standard functionality
}
```

### 2. Validate Configuration

```go
func (c *Config) Validate() error {
    if c.Timeout <= 0 {
        return fmt.Errorf("timeout must be positive")
    }
    return nil
}
```

### 3. Use Transactions for Atomic Updates

```go
tx := plugin.BeginTransaction(ctx)
defer func() {
    if err != nil {
        tx.Rollback()
    } else {
        tx.Commit()
    }
}()
```

### 4. Emit Lifecycle Events

```go
func (p *MyPlugin) Init(ctx *Context) error {
    plugin.EmitStarted(ctx, p.Name())
    // ...
    plugin.EmitReady(ctx, p.Name())
    return nil
}
```

### 5. Handle Errors with Context

```go
if err := operation(); err != nil {
    return plugin.WrapError(err, "operation failed", map[string]interface{}{
        "input": input,
        "config": config,
    })
}
```

### 6. Track Performance

```go
defer plugin.TrackTime(log, "critical_operation")()
```

### 7. Write Comprehensive Tests

```go
// Test normal cases
// Test error cases
// Test edge cases
// Benchmark critical paths
```

## Troubleshooting

### Plugin Won't Start

**Problem:** Plugin exits immediately
**Solution:**
- Ensure `plugin.Serve()` or `plugin.MustServe()` is called in main()
- Check handshake configuration matches

### Configuration Not Loading

**Problem:** Config values are empty
**Solution:**
- Check struct tags are correct
- Verify environment variable names (PLUGIN_ prefix)
- Validate JSON/YAML syntax

### Events Not Received

**Problem:** Event handlers not triggered
**Solution:**
- Verify pattern matches event name (use wildcards: `data.*`)
- Ensure subscription happens before publishing
- Check event bus is available in context

### Type Conversion Errors

**Problem:** GetInt returns 0 for valid data
**Solution:**
- Check actual data type with `fmt.Printf("%T", value)`
- Use appropriate getter for the type
- Consider using GetData for complex types

### Test Context Issues

**Problem:** Tests fail with nil pointer
**Solution:**
- Use `NewTestContextWithLogger(t)` not `NewTestContext()`
- Set test data before calling Process()
- Initialize plugin with Init() before Process()

### Performance Issues

**Problem:** Plugin runs slowly
**Solution:**
- Enable performance logging to identify bottlenecks
- Use goroutines for parallel processing
- Cache expensive operations
- Profile with pprof

## Examples

### Simple Text Processor

```go
func (p *TextProcessor) Process(ctx *Context) error {
    text := plugin.GetString(ctx, "text", "")

    processed := strings.ToUpper(text)

    plugin.SetValue(ctx, "result", processed)
    plugin.EmitCompleted(ctx, p.Name(), processed)

    return nil
}
```

### Configuration with Hot Reload

```go
func (p *MyPlugin) Init(ctx *Context) error {
    mgr := plugin.NewConfigManager(&p.config)
    mgr.LoadFromFile("config.yaml")

    mgr.OnChange(func(newConfig interface{}) {
        p.mu.Lock()
        p.config = newConfig.(*Config)
        p.mu.Unlock()
        log.Info("Configuration reloaded")
    })

    return mgr.StartWatcher()
}
```

### Event-Driven Processing

```go
func (p *MyPlugin) Init(ctx *Context) error {
    plugin.Subscribe(ctx, "data.received", func(data interface{}) error {
        return p.processData(ctx, data)
    })

    plugin.Subscribe(ctx, "shutdown.request", func(_ interface{}) error {
        return p.Shutdown(ctx)
    })

    return nil
}
```

### Batch Processing with Metrics

```go
func (p *BatchProcessor) Process(ctx *Context) error {
    perf := plugin.NewPerformanceLogger(plugin.NewLogger(ctx))

    items := plugin.GetStringSlice(ctx, "items", nil)

    for i, item := range items {
        timer := perf.StartTimer(fmt.Sprintf("item_%d", i))

        result, err := p.processItem(item)
        if err != nil {
            plugin.EmitError(ctx, p.Name(), err)
            continue
        }

        plugin.SetValue(ctx, fmt.Sprintf("result_%d", i), result)
        timer()
    }

    perf.LogSummary()
    return nil
}
```

## Conclusion

The GoMeta Plugin SDK provides everything needed to build robust, maintainable plugins. By following the patterns and best practices outlined in this guide, you can create plugins that integrate seamlessly with GoMeta's architecture while maintaining high code quality and reliability.

For more information and updates, visit the [GoMeta repository](https://github.com/kousha/gometa).
