---
title: "Architecture Design: Config.Watch() Hot Reload System"
task_id: "PO-303"
architect: "architect-a"
version: "1.0"
date: "2025-11-08"
status: "initial-design"
review_status: "pending-architect-b"
---

# Architecture Design: Config.Watch() Hot Reload System

## Executive Summary

This document presents the initial architectural design for implementing configuration hot reload functionality in GoMeta's internal/config package. The design enables runtime configuration updates without application restart through file system monitoring and safe reload mechanisms.

**Design Score (Self-Assessment)**: 8.5/10.0
- Strengths: Clear separation of concerns, robust error handling, thread-safe
- Areas for improvement: Debounce strategy could be more sophisticated

## 1. System Overview

### 1.1 Purpose
Implement `Config.Watch()` method to monitor configuration file changes and reload configuration at runtime with validation and rollback capabilities.

### 1.2 Scope
- File system monitoring using fsnotify
- Debouncing rapid file changes
- Configuration validation before applying
- Thread-safe configuration updates
- Callback notification system
- Graceful shutdown on context cancellation

### 1.3 Non-Goals
- Remote configuration watching (network sources)
- Multiple file watching (only single config file)
- Configuration merging (only full replacement)
- Plugin-based configuration sources

## 2. Architecture Design

### 2.1 Module Structure

```
internal/config/
├── config.go           # Main Config struct
├── loader.go           # YAML loading (existing)
├── validator.go        # Validation (existing)
├── watcher.go          # NEW: Watch() implementation
├── watcher_test.go     # NEW: Watch() tests
└── debouncer.go        # NEW: Debouncing logic
```

### 2.2 Component Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                     Config.Watch()                          │
└────────────────────┬────────────────────────────────────────┘
                     │
         ┌───────────┴───────────┐
         │                       │
         ▼                       ▼
┌─────────────────┐     ┌─────────────────┐
│  FileWatcher    │     │   Debouncer     │
│  (fsnotify)     │────▶│   (timer)       │
└─────────────────┘     └────────┬────────┘
                                 │
                                 ▼
                        ┌─────────────────┐
                        │  ReloadHandler  │
                        └────────┬────────┘
                                 │
                     ┌───────────┴───────────┐
                     │                       │
                     ▼                       ▼
            ┌─────────────────┐     ┌─────────────────┐
            │   Validator     │     │  CallbackMgr    │
            └─────────────────┘     └─────────────────┘
```

### 2.3 Data Flow

```
1. File Change Detected (fsnotify)
   ↓
2. Debouncer receives event
   ↓ (wait for quiet period)
3. Load new config from file
   ↓
4. Validate new config
   ↓ (validation passes)
5. Acquire write lock
   ↓
6. Swap config (atomic)
   ↓
7. Release write lock
   ↓
8. Call onChange callback
   ↓
9. Emit config.reloaded event
   ↓
10. Log success

If validation fails:
4. Validate new config
   ↓ (validation fails)
5. Log error
   ↓
6. Keep old config (rollback)
   ↓
7. Continue watching
```

## 3. Detailed Component Design

### 3.1 Config.Watch() Method

```go
// Watch monitors the configuration file for changes and reloads automatically.
// It blocks until ctx is cancelled or an unrecoverable error occurs.
//
// The onChange callback is called whenever a valid configuration change is detected.
// If the new configuration fails validation, it is rejected and the old config retained.
//
// File changes are debounced (default 300ms) to prevent reload storms from rapid edits.
//
// Example:
//   ctx := context.Background()
//   err := config.Watch(ctx, func(newCfg *Config) {
//       log.Printf("Config reloaded: %+v", newCfg)
//   })
//
func (c *Config) Watch(ctx context.Context, onChange func(*Config)) error {
    if c.filePath == "" {
        return fmt.Errorf("cannot watch config: no file path set")
    }

    // Create file watcher
    watcher, err := fsnotify.NewWatcher()
    if err != nil {
        return fmt.Errorf("failed to create watcher: %w", err)
    }
    defer watcher.Close()

    // Add config file to watcher
    if err := watcher.Add(c.filePath); err != nil {
        return fmt.Errorf("failed to watch file %s: %w", c.filePath, err)
    }

    // Create debouncer
    debouncer := newDebouncer(300 * time.Millisecond)
    defer debouncer.Stop()

    c.logger.Info("Config file watcher started",
        "file", c.filePath,
        "debounce", "300ms")

    for {
        select {
        case <-ctx.Done():
            c.logger.Info("Config watcher stopped", "reason", "context cancelled")
            return ctx.Err()

        case event, ok := <-watcher.Events:
            if !ok {
                return fmt.Errorf("watcher events channel closed")
            }

            // Filter relevant events (Write, Create, Rename)
            if !isRelevantEvent(event) {
                continue
            }

            c.logger.Debug("Config file event detected",
                "event", event.Op.String(),
                "file", event.Name)

            // Debounce the reload
            debouncer.Trigger(func() {
                c.handleConfigReload(onChange)
            })

        case err, ok := <-watcher.Errors:
            if !ok {
                return fmt.Errorf("watcher errors channel closed")
            }
            c.logger.Error("File watcher error", err)
            // Continue watching despite errors
        }
    }
}
```

### 3.2 Debouncer Component

**File**: `internal/config/debouncer.go`

```go
package config

import (
    "sync"
    "time"
)

// debouncer delays function execution until a quiet period occurs.
// This prevents reload storms when files are rapidly modified.
type debouncer struct {
    duration time.Duration
    timer    *time.Timer
    mu       sync.Mutex
    stopped  bool
}

// newDebouncer creates a debouncer with specified quiet period.
func newDebouncer(duration time.Duration) *debouncer {
    return &debouncer{
        duration: duration,
    }
}

// Trigger schedules fn to execute after quiet period.
// Repeated calls reset the timer.
func (d *debouncer) Trigger(fn func()) {
    d.mu.Lock()
    defer d.mu.Unlock()

    if d.stopped {
        return
    }

    // Stop existing timer
    if d.timer != nil {
        d.timer.Stop()
    }

    // Start new timer
    d.timer = time.AfterFunc(d.duration, fn)
}

// Stop prevents future executions and stops pending timer.
func (d *debouncer) Stop() {
    d.mu.Lock()
    defer d.mu.Unlock()

    d.stopped = true
    if d.timer != nil {
        d.timer.Stop()
    }
}
```

**Rationale**: Simple timer-based debouncing is sufficient. More complex strategies (like exponential backoff) are overkill for file watching.

### 3.3 Reload Handler

```go
// handleConfigReload loads, validates, and applies new configuration.
// This is called by the debouncer after the quiet period.
func (c *Config) handleConfigReload(onChange func(*Config)) {
    c.logger.Info("Reloading configuration", "file", c.filePath)

    // Load new config from file
    newConfig, err := Load(c.filePath)
    if err != nil {
        c.logger.Error("Failed to load new config", err,
            "file", c.filePath,
            "action", "keeping current config")
        return
    }

    // Validate new config
    if err := newConfig.Validate(); err != nil {
        c.logger.Error("New config validation failed", err,
            "file", c.filePath,
            "action", "rejecting new config")
        return
    }

    // Acquire write lock for atomic swap
    c.mu.Lock()
    defer c.mu.Unlock()

    // Store old config for logging
    oldVersion := c.Version

    // Atomic swap (update all fields)
    *c = *newConfig

    c.logger.Info("Configuration reloaded successfully",
        "old_version", oldVersion,
        "new_version", c.Version,
        "file", c.filePath)

    // Call user callback (outside lock)
    // Note: We unlock first to prevent deadlock if callback uses config
    c.mu.Unlock()
    if onChange != nil {
        onChange(newConfig)
    }
    c.mu.Lock() // Re-lock for defer unlock

    // Emit event for other modules
    if c.eventBus != nil {
        c.eventBus.Publish("config.reloaded", newConfig)
    }
}
```

### 3.4 Event Filtering

```go
// isRelevantEvent filters file system events to only relevant ones.
// We care about: Write (direct edit), Create (recreate), Rename (atomic save).
func isRelevantEvent(event fsnotify.Event) bool {
    // Ignore chmod and other metadata changes
    if event.Op&fsnotify.Chmod != 0 {
        return false
    }

    // Accept Write, Create, Rename
    return event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename) != 0
}
```

### 3.5 Thread Safety Strategy

```go
type Config struct {
    mu sync.RWMutex  // Protects all fields during reload

    // ... existing fields ...

    filePath string  // Path to config file being watched
    logger   Logger  // For structured logging
    eventBus EventBus // For event publishing (optional)
}

// All read operations acquire read lock
func (c *Config) GetSomething() string {
    c.mu.RLock()
    defer c.mu.RUnlock()
    return c.something
}

// Reload acquires write lock
// (See handleConfigReload above)
```

## 4. Interface Contracts

### 4.1 Watch() Signature

```go
func (c *Config) Watch(ctx context.Context, onChange func(*Config)) error
```

**Parameters**:
- `ctx`: Context for cancellation (close watcher via `ctx.Done()`)
- `onChange`: Callback invoked with new config after successful validation

**Returns**:
- `error`: Non-nil if watcher cannot start or unrecoverable error occurs

**Behavior**:
- Blocks until context cancelled or fatal error
- Debounces file changes (300ms default)
- Validates config before applying
- Calls onChange only for valid configs
- Logs all reload events
- Thread-safe (concurrent reads allowed during reload)

### 4.2 onChange Callback Contract

```go
func(newConfig *Config)
```

**Guarantees**:
- Called only after validation succeeds
- Called with validated Config instance
- Not called if validation fails
- May be nil (optional notification)

**Threading**:
- Called from watcher goroutine
- Should not block for long periods
- Should not panic (causes watcher to exit)

## 5. Dependencies

### 5.1 External Dependencies

```go
import (
    "context"
    "fmt"
    "sync"
    "time"

    "github.com/fsnotify/fsnotify" // File watching
)
```

**Justification for fsnotify**:
- Cross-platform (works on macOS, Linux, Windows)
- Well-maintained (last update: recent)
- Simple API (low learning curve)
- Used by popular projects (Kubernetes, Docker)
- MIT licensed (compatible)

### 5.2 Internal Dependencies

```
Config.Watch() depends on:
├── Config.Load()      # Existing YAML loader
├── Config.Validate()  # Existing validation
├── Logger             # Structured logging
└── EventBus           # Event publishing (optional)
```

**Dependency Graph**:
```
watcher.go
├── imports config.go (Config struct)
├── imports loader.go (Load function)
├── imports validator.go (Validate method)
└── imports debouncer.go (debouncer type)
```

**No circular dependencies** - all imports are one-way.

## 6. Error Handling Strategy

### 6.1 Error Categories

| Error Type | Handling | Recovery |
|------------|----------|----------|
| Watcher creation failure | Return error immediately | Caller must retry |
| File not found | Return error immediately | Caller must provide valid path |
| Load failure during reload | Log error, keep old config | Continue watching |
| Validation failure | Log error, keep old config | Continue watching |
| Context cancellation | Return ctx.Err() | Normal shutdown |
| Watcher channel closed | Return error | Unrecoverable |

### 6.2 Error Messages

All errors follow GoMeta conventions:
```go
// Good: Wrapped with context
return fmt.Errorf("failed to watch config file %s: %w", path, err)

// Good: Actionable
return fmt.Errorf("cannot watch config: no file path set")

// Bad: Generic
return fmt.Errorf("watch failed")
```

## 7. Testing Strategy

### 7.1 Unit Tests (7 tests)

```go
// Test suite in watcher_test.go

func TestConfigWatch_FileChange(t *testing.T)
func TestConfigWatch_InvalidConfig(t *testing.T)
func TestConfigWatch_RapidChanges(t *testing.T)
func TestConfigWatch_FileDeleted(t *testing.T)
func TestConfigWatch_FileRecreated(t *testing.T)
func TestConfigWatch_ContextCancellation(t *testing.T)
func TestConfigWatch_ValidationFailure(t *testing.T)

// Debouncer tests
func TestDebouncer_SingleTrigger(t *testing.T)
func TestDebouncer_RapidTriggers(t *testing.T)
func TestDebouncer_Stop(t *testing.T)
```

### 7.2 Test Helpers

```go
// createTestConfigFile creates temporary YAML file
func createTestConfigFile(t *testing.T, content string) string

// writeConfigFile atomically writes YAML (simulates editor)
func writeConfigFile(t *testing.T, path, content string)

// waitForCallback waits for onChange with timeout
func waitForCallback(t *testing.T, called *atomic.Bool, timeout time.Duration)
```

### 7.3 Coverage Target

- **Line coverage**: 90%+ (target: 95%)
- **Branch coverage**: All error paths tested
- **Race detection**: All tests pass with `-race` flag

## 8. Performance Considerations

### 8.1 Resource Usage

| Resource | Impact | Mitigation |
|----------|--------|------------|
| Goroutines | +1 per Watch() call | Expected - one watcher per config |
| Memory | Minimal (one Config copy during reload) | Acceptable |
| File handles | +1 for fsnotify | Released on context cancel |
| CPU | Minimal (event-driven) | Debouncing reduces load |

### 8.2 Latency

- **File change to reload**: ~300ms (debounce period)
- **Reload duration**: ~10-50ms (load + validate)
- **Total latency**: ~350ms (acceptable for config reload)

### 8.3 Scalability

- **Single config file**: Optimal
- **Multiple watchers**: Not supported (use single Watch() instance)
- **Large config files**: O(n) for load + validate (acceptable)

## 9. Security Considerations

### 9.1 File Access

- Watch() requires read access to config file
- No write operations performed
- File permissions respected (fails if unreadable)

### 9.2 Validation

- All config reloads go through Validate()
- Invalid configs rejected (no partial updates)
- Rollback on failure (old config retained)

### 9.3 Denial of Service

**Threat**: Rapid file modifications cause CPU spike

**Mitigation**: Debouncing (300ms) limits reload frequency to ~3/second max

## 10. Future Enhancements (Out of Scope)

### 10.1 Configurable Debounce
```go
// Future: Allow custom debounce duration
func (c *Config) WatchWithOptions(ctx context.Context, opts WatchOptions) error
```

### 10.2 Partial Reloads
```go
// Future: Reload only changed sections
func (c *Config) WatchPartial(ctx context.Context, sections []string) error
```

### 10.3 Remote Config
```go
// Future: Watch remote config sources (etcd, Consul)
func (c *Config) WatchRemote(ctx context.Context, source RemoteSource) error
```

## 11. Implementation Plan

### Phase 1: Core Implementation (6 hours)
1. Create `watcher.go` with Watch() method
2. Create `debouncer.go` with debouncer type
3. Implement handleConfigReload()
4. Add thread-safety (RWMutex)

### Phase 2: Testing (4 hours)
1. Write 7 unit tests
2. Write 3 debouncer tests
3. Test with `-race` flag
4. Verify 90%+ coverage

### Phase 3: Documentation (2 hours)
1. Add godoc comments
2. Create usage examples
3. Update MODULES.md

### Phase 4: Integration (2 hours)
1. Manual testing with real config files
2. Test on macOS (target platform)
3. Verify with different editors (vim, vscode)

**Total**: 14 hours (within 16-hour budget)

## 12. Acceptance Criteria

- [ ] Watch() method implemented and functional
- [ ] File changes trigger config reload
- [ ] Invalid configs rejected (validation works)
- [ ] onChange callback called with valid configs only
- [ ] Debouncing prevents reload storms
- [ ] Context cancellation stops watcher gracefully
- [ ] All tests pass with `-race` flag
- [ ] Coverage ≥ 90%
- [ ] Godoc documentation complete
- [ ] Manual testing successful

## 13. Risks and Mitigations

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Race conditions in config access | Medium | High | RWMutex for all field access |
| fsnotify platform differences | Low | Medium | Test on macOS, handle common events |
| Debounce timing issues | Low | Low | Make duration configurable later |
| Callback panics crash watcher | Medium | High | Recover from panics in callback |
| File deleted during watch | Low | Medium | Handle gracefully, continue watching |

## 14. Review Notes for Architect-B

### Questions for Review
1. Is 300ms debounce duration appropriate?
2. Should we recover from panics in onChange callback?
3. Should Watch() support watching parent directory (handles file recreation better)?
4. Should we add metrics for reload count/failures?

### Areas Needing Validation
1. Thread-safety strategy (RWMutex usage)
2. Error handling for edge cases
3. Debouncer implementation simplicity
4. Event filtering logic completeness

---

**Design Completed**: 2025-11-08
**Self-Assessment**: 8.5/10.0
**Ready for Review**: Yes (architect-b)
**Estimated Implementation**: 14 hours (within 16-hour budget)
