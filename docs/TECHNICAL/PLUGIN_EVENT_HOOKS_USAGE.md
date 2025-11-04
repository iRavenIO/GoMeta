---
title: "Plugin Event Hooks Usage Guide"
type: "Reference"
description: "The Plugin Event Hooks system provides a powerful, priority-based event-driven communication mechanism for GoMeta plugins. It enables plugins to communicate with each other and the core system."
status: "published"
created: "2025-10-01"
updated: "2025-11-04"
tags:
  - "plugin-system"
  - "technical-reference"
audience:
  - "developers"
  - "architects"
complexity: "intermediate"
---

# Plugin Event Hooks Usage Guide

## Overview

The Plugin Event Hooks system provides a powerful, priority-based event-driven communication mechanism for GoMeta plugins. It enables plugins to communicate with each other and the core system through asynchronous and synchronous event handling.

## Quick Start

### Basic Event Publishing and Subscription

```go
package main

import (
    "context"
    "log"
    "github.com/kousha/gometa/plugins/events"
)

func main() {
    // Create event manager
    config := &events.ManagerConfig{
        QueueSize:      1000,
        Workers:        10,
        DeadLetterSize: 100,
        Logger:         slog.Default(),
    }
    manager := events.NewManager(config)

    // Start the manager
    ctx := context.Background()
    if err := manager.Start(ctx); err != nil {
        log.Fatal(err)
    }
    defer manager.Stop()

    // Subscribe to events
    sub, err := manager.Subscribe("plugin.*", func(ctx context.Context, event events.Event) error {
        log.Printf("Received event: %s from %s", event.GetName(), event.GetSource())
        return nil
    })
    if err != nil {
        log.Fatal(err)
    }
    defer manager.Unsubscribe(sub)

    // Publish an event
    event := &events.BaseEvent{
        Type:   events.EventTypePlugin,
        Name:   "plugin.started",
        Source: "my-plugin",
        Data:   map[string]interface{}{"version": "1.0.0"},
    }

    if err := manager.Publish(ctx, event); err != nil {
        log.Printf("Failed to publish: %v", err)
    }
}
```

## Event Types

### System Events

System-level events from GoMeta core:

```go
event := &events.SystemEvent{
    BaseEvent: events.BaseEvent{
        Type:   events.EventTypeSystem,
        Name:   "system.error",
        Source: "core",
    },
    Severity: "critical", // info, warning, error, critical
}
```

### Lifecycle Events

Plugin lifecycle state changes:

```go
event := &events.LifecycleEvent{
    BaseEvent: events.BaseEvent{
        Type:   events.EventTypeLifecycle,
        Name:   "lifecycle.state_changed",
        Source: "plugin-manager",
    },
    PluginName: "my-plugin",
    State:      "started",
    PrevState:  "initialized",
}
```

### Plugin Events

Inter-plugin communication:

```go
event := &events.PluginEvent{
    BaseEvent: events.BaseEvent{
        Type:   events.EventTypePlugin,
        Name:   "plugin.data.processed",
        Source: "data-processor",
    },
    PluginName: "data-processor",
    Target:     "report-generator", // Optional target plugin
}
```

### Custom Events

Plugin-specific custom events:

```go
event := &events.CustomEvent{
    PluginEvent: events.PluginEvent{
        BaseEvent: events.BaseEvent{
            Type:   events.EventTypeCustom,
            Name:   "custom.analysis.complete",
            Source: "analyzer",
        },
        PluginName: "analyzer",
    },
    EventType: "analysis",
    Payload: map[string]interface{}{
        "files_analyzed": 100,
        "issues_found":   5,
        "duration_ms":    1500,
    },
}
```

## Event Subscription

### Basic Subscription

```go
sub, err := manager.Subscribe("pattern.*", handler)
```

### Priority-Based Subscription

Events are processed in priority order (0 = highest, 100 = lowest):

```go
// System priority (0) - executes first
sub1, _ := manager.SubscribeWithPriority("*.error", events.PrioritySystem, criticalHandler)

// Core priority (20)
sub2, _ := manager.SubscribeWithPriority("*.error", events.PriorityCore, coreHandler)

// User priority (60)
sub3, _ := manager.SubscribeWithPriority("*.error", events.PriorityUser, userHandler)
```

### Filtered Subscription

Apply filters to control which events trigger handlers:

```go
// Only handle critical system events
filter := events.NewPredicateFilter("critical-only", func(e events.Event) bool {
    if sys, ok := e.(*events.SystemEvent); ok {
        return sys.Severity == "critical"
    }
    return false
})

sub, err := manager.SubscribeFiltered("system.*", filter, handler)
```

## Event Patterns

Pattern matching supports wildcards:

- `*` - matches any sequence of characters
- `plugin.*` - matches any event starting with "plugin."
- `*.error` - matches any event ending with ".error"
- `plugin.*.error` - matches "plugin.auth.error", "plugin.db.error", etc.

## Event Filters

### Pattern Filter

```go
filter := events.NewPatternFilter("plugin.*")
```

### Type Filter

```go
filter := events.NewTypeFilter(
    events.EventTypeSystem,
    events.EventTypePlugin,
)
```

### Source Filter

```go
// Exact match
filter := events.NewSourceFilter("plugin1", "plugin2")

// Regex match
filter, _ := events.NewSourceRegexFilter("plugin-.*")
```

### Metadata Filter

```go
// Various operators: eq, ne, gt, lt, gte, lte, contains, regex
filter, _ := events.NewMetadataFilter("priority", "gt", 50)
filter, _ := events.NewMetadataFilter("message", "contains", "error")
filter, _ := events.NewMetadataFilter("code", "regex", "ERR-\\d+")
```

### Composite Filter

```go
// AND logic (all must match)
filter := events.NewCompositeFilter(
    events.NewPatternFilter("plugin.*"),
    events.NewTypeFilter(events.EventTypePlugin),
    events.NewSourceFilter("trusted-plugin"),
)

// OR logic (at least one must match)
filter := events.NewOrFilter(
    events.NewPatternFilter("*.critical"),
    events.NewPatternFilter("*.error"),
)
```

### Rate Limit Filter

```go
// Limit to 100 events per second
filter := events.NewRateLimitFilter(100)
defer filter.Stop()
```

## Advanced Hook Registration

```go
registration := &events.HookRegistration{
    PluginName:   "my-plugin",
    EventPattern: "data.*",
    Priority:     events.PriorityCore,
    Async:        true,              // Non-blocking execution
    Timeout:      5 * time.Second,   // Handler timeout
    MaxRetries:   3,                 // Retry on failure
    Filter:       customFilter,      // Optional filter
    Handler:      myHandler,
    Metadata: map[string]interface{}{
        "version": "1.0.0",
        "author":  "developer",
    },
}

err := manager.RegisterHookAdvanced(registration)
```

## Asynchronous Event Publishing

```go
// Publish and wait for completion
errChan := manager.PublishAsync(ctx, event)

select {
case err := <-errChan:
    if err != nil {
        log.Printf("Async publish failed: %v", err)
    }
case <-time.After(5 * time.Second):
    log.Println("Publish timeout")
}
```

## Batch Event Publishing

```go
events := []events.Event{
    &events.BaseEvent{Name: "batch.event1"},
    &events.BaseEvent{Name: "batch.event2"},
    &events.BaseEvent{Name: "batch.event3"},
}

err := manager.PublishBatch(ctx, events)
if err != nil {
    log.Printf("Batch publish failed: %v", err)
}
```

## Error Handling

### Dead Letter Queue

Failed events are automatically stored in the dead letter queue:

```go
dlq := manager.GetDeadLetterQueue()
failedEvents := dlq.GetAll()

for _, failed := range failedEvents {
    log.Printf("Failed event: %s, Error: %v, Retries: %d",
        failed.Event.GetName(),
        failed.Error,
        failed.RetryCount)
}

// Clear dead letter queue
dlq.Clear()
```

### Retry Policy

```go
policy := &events.RetryPolicy{
    MaxAttempts:  3,
    InitialDelay: 100 * time.Millisecond,
    MaxDelay:     5 * time.Second,
    Multiplier:   2.0,  // Exponential backoff
    Jitter:       true, // Add random jitter
}
```

### Circuit Breaker

The system automatically implements circuit breaker pattern for failing hooks:

- **Closed**: Normal operation
- **Open**: Too many failures, rejecting requests
- **Half-Open**: Testing recovery

## Monitoring and Statistics

```go
stats := manager.GetStats()

fmt.Printf("Event Statistics:\n")
fmt.Printf("  Total Events: %d\n", stats.TotalEvents)
fmt.Printf("  Events/Second: %.2f\n", stats.EventsPerSecond)
fmt.Printf("  Active Hooks: %d\n", stats.ActiveHooks)
fmt.Printf("  Failed Events: %d\n", stats.FailedEvents)
fmt.Printf("  Queue Size: %d\n", stats.QueueSize)
```

## Best Practices

### 1. Use Appropriate Priorities

```go
// System-critical operations
PrioritySystem (0)

// Core plugin functionality
PriorityCore (20)

// Extension features
PriorityExtension (40)

// Default priority
PriorityDefault (50)

// User-level operations
PriorityUser (60)

// Low priority background tasks
PriorityLow (80)

// Background operations
PriorityBackground (100)
```

### 2. Handle Errors Gracefully

```go
handler := func(ctx context.Context, event events.Event) error {
    // Always check context cancellation
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
    }

    // Process event
    if err := processEvent(event); err != nil {
        // Log but don't crash
        log.Printf("Failed to process %s: %v", event.GetName(), err)

        // Return error for retry if appropriate
        if isRetryable(err) {
            return err
        }
    }

    return nil
}
```

### 3. Use Filters to Reduce Load

```go
// Don't subscribe to all events
sub, _ := manager.Subscribe("*", handler) // BAD

// Be specific with patterns
sub, _ := manager.Subscribe("plugin.auth.*", handler) // GOOD

// Use filters for fine control
filter := events.NewCompositeFilter(
    events.NewPatternFilter("plugin.*"),
    events.NewMetadataFilter("important", "eq", true),
)
sub, _ := manager.SubscribeFiltered("*", filter, handler) // BETTER
```

### 4. Clean Up Resources

```go
// Always unsubscribe when done
sub, _ := manager.Subscribe("test.*", handler)
defer manager.Unsubscribe(sub)

// Stop rate limiters
filter := events.NewRateLimitFilter(100)
defer filter.Stop()

// Stop the manager
defer manager.Stop()
```

### 5. Monitor Performance

```go
// Periodically check statistics
go func() {
    ticker := time.NewTicker(1 * time.Minute)
    defer ticker.Stop()

    for range ticker.C {
        stats := manager.GetStats()
        if stats.FailedEvents > 100 {
            log.Printf("High failure rate: %d events failed", stats.FailedEvents)
        }
        if stats.QueueSize > 900 {
            log.Printf("Queue almost full: %d/1000", stats.QueueSize)
        }
    }
}()
```

## Example Use Cases

### 1. Plugin Communication

```go
// Plugin A publishes data
dataEvent := &events.DataEvent{
    PluginEvent: events.PluginEvent{
        BaseEvent: events.BaseEvent{
            Name:   "data.processed",
            Source: "plugin-a",
        },
        Target: "plugin-b",
    },
    DataType:  "json",
    Operation: "transformed",
    Size:      1024,
}

manager.Publish(ctx, dataEvent)

// Plugin B subscribes to data events
manager.Subscribe("data.processed", func(ctx context.Context, event events.Event) error {
    if data, ok := event.(*events.DataEvent); ok {
        if data.Target == "plugin-b" {
            // Process the data
            return processData(data)
        }
    }
    return nil
})
```

### 2. Error Aggregation

```go
// Central error handler with priority
manager.SubscribeWithPriority("*.error", events.PrioritySystem,
    func(ctx context.Context, event events.Event) error {
        // Log to central system
        logError(event)

        // Send alerts for critical errors
        if sys, ok := event.(*events.SystemEvent); ok {
            if sys.Severity == "critical" {
                sendAlert(sys)
            }
        }

        return nil
    })
```

### 3. Audit Logging

```go
// Audit all plugin lifecycle events
manager.Subscribe("lifecycle.*", func(ctx context.Context, event events.Event) error {
    if lifecycle, ok := event.(*events.LifecycleEvent); ok {
        audit := map[string]interface{}{
            "timestamp":   event.GetTimestamp(),
            "plugin":      lifecycle.PluginName,
            "transition":  fmt.Sprintf("%s -> %s", lifecycle.PrevState, lifecycle.State),
        }
        return writeAuditLog(audit)
    }
    return nil
})
```

## Performance Considerations

1. **Event Processing**: Events are processed asynchronously by default with configurable worker pools
2. **Priority Groups**: Hooks with the same priority execute in parallel
3. **Queue Size**: Configure based on expected load (default: 1000)
4. **Worker Count**: Adjust based on CPU cores (default: 10)
5. **Timeout**: Set appropriate timeouts for handlers (default: 5s)

## Troubleshooting

### Events Not Being Received

1. Check pattern matching: `manager.GetStats()` shows active hooks
2. Verify filter conditions: Test filters independently
3. Check priority: Higher priority hooks may be consuming events
4. Verify manager is started: `manager.Start()` must be called

### High Memory Usage

1. Check dead letter queue size: Clear if too large
2. Reduce queue size: Lower `QueueSize` in config
3. Add rate limiting: Use `RateLimitFilter`
4. Check for memory leaks in handlers

### Performance Issues

1. Profile handlers: Check for slow operations
2. Use async handlers: Set `Async: true` for non-critical operations
3. Reduce pattern complexity: Be specific with patterns
4. Increase workers: Raise `Workers` in config

## Migration from Direct Communication

If migrating from direct plugin communication:

1. **Identify Communication Points**: Find where plugins import each other
2. **Define Event Types**: Create appropriate event structures
3. **Replace Direct Calls**: Use event publishing instead
4. **Add Subscriptions**: Subscribe to relevant events
5. **Test Thoroughly**: Ensure events are properly handled

## Security Considerations

1. **Validate Event Data**: Always validate event payloads
2. **Sanitize Inputs**: Clean data before processing
3. **Use Filters**: Restrict events to trusted sources
4. **Timeout Handlers**: Prevent resource exhaustion
5. **Monitor Failed Events**: Check dead letter queue regularly

## Conclusion

The Plugin Event Hooks system provides a robust, scalable foundation for event-driven plugin communication in GoMeta. By following the patterns and best practices in this guide, you can build responsive, loosely-coupled plugin architectures that scale with your needs.
