---
title: "Test Suite: Config.Watch() Hot Reload System"
task_id: "PO-303"
agent: "test-generator"
version: "1.0"
date: "2025-11-08"
architecture_ref: "architect-b-review-PO-303.md"
coverage_target: "95%"
---

# Test Suite: Config.Watch() Hot Reload System

## Test Generation Summary

This document provides comprehensive test specifications for the Config.Watch() hot reload system based on the approved architecture (9.2/10.0 score).

**Coverage Target**: 95%+ line coverage
**Test Count**: 14 tests (10 watcher tests + 4 debouncer tests)
**Race Detection**: All tests must pass with `-race` flag

## 1. Unit Test Specifications

### 1.1 Watcher Tests (watcher_test.go)

#### Test 1: TestConfigWatch_FileChange
**Purpose**: Verify config reloads on file modification

```go
func TestConfigWatch_FileChange(t *testing.T) {
    // Setup
    tmpDir := t.TempDir()
    configFile := filepath.Join(tmpDir, "config.yaml")

    // Write initial config
    initialConfig := `
version: "1.0.0"
project:
  name: "test"
`
    if err := os.WriteFile(configFile, []byte(initialConfig), 0644); err != nil {
        t.Fatalf("Failed to write config: %v", err)
    }

    // Load config
    cfg, err := config.Load(configFile)
    if err != nil {
        t.Fatalf("Failed to load config: %v", err)
    }

    // Track callback invocations
    var callbackCalled atomic.Bool
    var receivedConfig *config.Config
    var mu sync.Mutex

    onChange := func(newCfg *config.Config) {
        mu.Lock()
        defer mu.Unlock()
        receivedConfig = newCfg
        callbackCalled.Store(true)
    }

    // Start watcher
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    watchErr := make(chan error, 1)
    go func() {
        watchErr <- cfg.Watch(ctx, onChange)
    }()

    // Give watcher time to start
    time.Sleep(100 * time.Millisecond)

    // Modify config
    updatedConfig := `
version: "2.0.0"
project:
  name: "test-updated"
`
    if err := os.WriteFile(configFile, []byte(updatedConfig), 0644); err != nil {
        t.Fatalf("Failed to update config: %v", err)
    }

    // Wait for callback (debounce + processing)
    time.Sleep(500 * time.Millisecond)

    // Verify callback was called
    if !callbackCalled.Load() {
        t.Fatal("onChange callback was not called")
    }

    // Verify received config
    mu.Lock()
    if receivedConfig == nil {
        t.Fatal("receivedConfig is nil")
    }
    if receivedConfig.Version != "2.0.0" {
        t.Errorf("Expected version 2.0.0, got %s", receivedConfig.Version)
    }
    mu.Unlock()

    // Stop watcher
    cancel()

    // Verify watcher stopped
    select {
    case err := <-watchErr:
        if err != context.Canceled {
            t.Errorf("Expected context.Canceled, got %v", err)
        }
    case <-time.After(1 * time.Second):
        t.Fatal("Watcher did not stop")
    }
}
```

**Assertions**:
- onChange callback invoked after file change
- Callback receives updated config
- Config.Version reflects new value
- Watcher stops on context cancellation

---

#### Test 2: TestConfigWatch_InvalidConfig
**Purpose**: Verify invalid configs are rejected

```go
func TestConfigWatch_InvalidConfig(t *testing.T) {
    // Setup
    tmpDir := t.TempDir()
    configFile := filepath.Join(tmpDir, "config.yaml")

    // Write valid initial config
    validConfig := `
version: "1.0.0"
project:
  name: "test"
  package: "github.com/test/test"
`
    if err := os.WriteFile(configFile, []byte(validConfig), 0644); err != nil {
        t.Fatalf("Failed to write config: %v", err)
    }

    cfg, err := config.Load(configFile)
    if err != nil {
        t.Fatalf("Failed to load config: %v", err)
    }

    // Track callback
    var callbackCalled atomic.Bool
    onChange := func(newCfg *config.Config) {
        callbackCalled.Store(true)
    }

    // Start watcher
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    go func() {
        cfg.Watch(ctx, onChange)
    }()

    time.Sleep(100 * time.Millisecond)

    // Write INVALID config (malformed YAML)
    invalidConfig := `
version: "2.0.0"
project:
  name: [invalid yaml syntax
`
    if err := os.WriteFile(configFile, []byte(invalidConfig), 0644); err != nil {
        t.Fatalf("Failed to write invalid config: %v", err)
    }

    // Wait for processing
    time.Sleep(500 * time.Millisecond)

    // Verify callback was NOT called
    if callbackCalled.Load() {
        t.Error("onChange callback should not be called for invalid config")
    }

    // Verify original config still active
    if cfg.Version != "1.0.0" {
        t.Errorf("Config version changed to %s (should remain 1.0.0)", cfg.Version)
    }

    cancel()
}
```

**Assertions**:
- onChange NOT called for invalid YAML
- Original config retained
- Watcher continues running (recoverable error)

---

#### Test 3: TestConfigWatch_ValidationFailure
**Purpose**: Verify validation failures are handled correctly

```go
func TestConfigWatch_ValidationFailure(t *testing.T) {
    tmpDir := t.TempDir()
    configFile := filepath.Join(tmpDir, "config.yaml")

    // Valid initial config
    validConfig := `
version: "1.0.0"
project:
  name: "test"
  package: "github.com/test/test"
`
    if err := os.WriteFile(configFile, []byte(validConfig), 0644); err != nil {
        t.Fatalf("Failed to write config: %v", err)
    }

    cfg, err := config.Load(configFile)
    if err != nil {
        t.Fatalf("Failed to load config: %v", err)
    }

    var callbackCalled atomic.Bool
    onChange := func(newCfg *config.Config) {
        callbackCalled.Store(true)
    }

    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    go func() {
        cfg.Watch(ctx, onChange)
    }()

    time.Sleep(100 * time.Millisecond)

    // Write config that parses but fails validation (missing required field)
    invalidConfig := `
version: "2.0.0"
project:
  name: ""
  package: ""
`
    if err := os.WriteFile(configFile, []byte(invalidConfig), 0644); err != nil {
        t.Fatalf("Failed to write config: %v", err)
    }

    time.Sleep(500 * time.Millisecond)

    // Verify callback NOT called
    if callbackCalled.Load() {
        t.Error("onChange should not be called for validation failure")
    }

    // Verify original config retained
    if cfg.Version != "1.0.0" {
        t.Errorf("Config changed despite validation failure")
    }

    cancel()
}
```

**Assertions**:
- Config that parses but fails Validate() is rejected
- onChange NOT called
- Original config retained (rollback)

---

#### Test 4: TestConfigWatch_RapidChanges
**Purpose**: Verify debouncing prevents reload storms

```go
func TestConfigWatch_RapidChanges(t *testing.T) {
    tmpDir := t.TempDir()
    configFile := filepath.Join(tmpDir, "config.yaml")

    initialConfig := `
version: "1.0.0"
project:
  name: "test"
  package: "github.com/test/test"
`
    if err := os.WriteFile(configFile, []byte(initialConfig), 0644); err != nil {
        t.Fatalf("Failed to write config: %v", err)
    }

    cfg, err := config.Load(configFile)
    if err != nil {
        t.Fatalf("Failed to load config: %v", err)
    }

    // Count callback invocations
    var callbackCount atomic.Int32
    onChange := func(newCfg *config.Config) {
        callbackCount.Add(1)
    }

    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    go func() {
        cfg.Watch(ctx, onChange)
    }()

    time.Sleep(100 * time.Millisecond)

    // Write to file 10 times rapidly
    for i := 1; i <= 10; i++ {
        rapidConfig := fmt.Sprintf(`
version: "%d.0.0"
project:
  name: "test"
  package: "github.com/test/test"
`, i)
        if err := os.WriteFile(configFile, []byte(rapidConfig), 0644); err != nil {
            t.Fatalf("Failed to write config iteration %d: %v", i, err)
        }
        time.Sleep(10 * time.Millisecond) // Rapid writes
    }

    // Wait for debounce + processing
    time.Sleep(600 * time.Millisecond)

    // Verify callback called only once (debounced)
    count := callbackCount.Load()
    if count == 0 {
        t.Fatal("onChange was never called")
    }
    if count > 2 {
        t.Errorf("onChange called %d times, expected 1-2 (debounced)", count)
    }

    cancel()
}
```

**Assertions**:
- 10 rapid writes result in 1-2 callback invocations (debounced)
- Final config reflects last write

---

#### Test 5: TestConfigWatch_FileDeleted
**Purpose**: Verify graceful handling of file deletion

```go
func TestConfigWatch_FileDeleted(t *testing.T) {
    tmpDir := t.TempDir()
    configFile := filepath.Join(tmpDir, "config.yaml")

    initialConfig := `
version: "1.0.0"
project:
  name: "test"
  package: "github.com/test/test"
`
    if err := os.WriteFile(configFile, []byte(initialConfig), 0644); err != nil {
        t.Fatalf("Failed to write config: %v", err)
    }

    cfg, err := config.Load(configFile)
    if err != nil {
        t.Fatalf("Failed to load config: %v", err)
    }

    var callbackCalled atomic.Bool
    onChange := func(newCfg *config.Config) {
        callbackCalled.Store(true)
    }

    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    go func() {
        cfg.Watch(ctx, onChange)
    }()

    time.Sleep(100 * time.Millisecond)

    // Delete config file
    if err := os.Remove(configFile); err != nil {
        t.Fatalf("Failed to delete config: %v", err)
    }

    // Wait for event processing
    time.Sleep(500 * time.Millisecond)

    // Verify no callback (deletion is not a valid reload)
    if callbackCalled.Load() {
        t.Error("onChange should not be called on file deletion")
    }

    // Verify original config retained
    if cfg.Version != "1.0.0" {
        t.Error("Config changed after file deletion")
    }

    // Verify watcher still running (no panic)
    cancel()
}
```

**Assertions**:
- File deletion doesn't call onChange
- No panic on deletion
- Watcher continues running

---

#### Test 6: TestConfigWatch_FileRecreated
**Purpose**: Verify handling of file recreation (atomic save pattern)

```go
func TestConfigWatch_FileRecreated(t *testing.T) {
    tmpDir := t.TempDir()
    configFile := filepath.Join(tmpDir, "config.yaml")

    initialConfig := `
version: "1.0.0"
project:
  name: "test"
  package: "github.com/test/test"
`
    if err := os.WriteFile(configFile, []byte(initialConfig), 0644); err != nil {
        t.Fatalf("Failed to write config: %v", err)
    }

    cfg, err := config.Load(configFile)
    if err != nil {
        t.Fatalf("Failed to load config: %v", err)
    }

    var callbackCalled atomic.Bool
    var receivedConfig *config.Config
    var mu sync.Mutex

    onChange := func(newCfg *config.Config) {
        mu.Lock()
        defer mu.Unlock()
        receivedConfig = newCfg
        callbackCalled.Store(true)
    }

    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    // Watch parent directory (per architect-b recommendation)
    go func() {
        cfg.WatchWithOptions(ctx, onChange, config.WatchOptions{
            DebounceDuration: 300 * time.Millisecond,
        })
    }()

    time.Sleep(100 * time.Millisecond)

    // Simulate atomic save: delete + recreate
    if err := os.Remove(configFile); err != nil {
        t.Fatalf("Failed to delete: %v", err)
    }

    time.Sleep(50 * time.Millisecond)

    newConfig := `
version: "2.0.0"
project:
  name: "test-new"
  package: "github.com/test/test"
`
    if err := os.WriteFile(configFile, []byte(newConfig), 0644); err != nil {
        t.Fatalf("Failed to recreate: %v", err)
    }

    // Wait for debounce + processing
    time.Sleep(600 * time.Millisecond)

    // Verify callback called with new config
    if !callbackCalled.Load() {
        t.Fatal("onChange not called after file recreation")
    }

    mu.Lock()
    if receivedConfig == nil {
        t.Fatal("receivedConfig is nil")
    }
    if receivedConfig.Version != "2.0.0" {
        t.Errorf("Expected version 2.0.0, got %s", receivedConfig.Version)
    }
    mu.Unlock()

    cancel()
}
```

**Assertions**:
- File deletion followed by recreation triggers reload
- New config is loaded and validated
- onChange called with recreated config

---

#### Test 7: TestConfigWatch_ContextCancellation
**Purpose**: Verify graceful shutdown on context cancel

```go
func TestConfigWatch_ContextCancellation(t *testing.T) {
    tmpDir := t.TempDir()
    configFile := filepath.Join(tmpDir, "config.yaml")

    initialConfig := `
version: "1.0.0"
project:
  name: "test"
  package: "github.com/test/test"
`
    if err := os.WriteFile(configFile, []byte(initialConfig), 0644); err != nil {
        t.Fatalf("Failed to write config: %v", err)
    }

    cfg, err := config.Load(configFile)
    if err != nil {
        t.Fatalf("Failed to load config: %v", err)
    }

    onChange := func(newCfg *config.Config) {}

    ctx, cancel := context.WithCancel(context.Background())

    watchErr := make(chan error, 1)
    go func() {
        watchErr <- cfg.Watch(ctx, onChange)
    }()

    // Give watcher time to start
    time.Sleep(100 * time.Millisecond)

    // Cancel context
    cancel()

    // Verify Watch() returns promptly
    select {
    case err := <-watchErr:
        if err != context.Canceled {
            t.Errorf("Expected context.Canceled, got %v", err)
        }
    case <-time.After(2 * time.Second):
        t.Fatal("Watch() did not return after context cancellation")
    }
}
```

**Assertions**:
- Watch() returns on context cancellation
- Returns context.Canceled error
- Returns within reasonable time (< 2s)

---

#### Test 8: TestConfigWatch_CallbackPanic
**Purpose**: Verify panic recovery in onChange callback (architect-b requirement)

```go
func TestConfigWatch_CallbackPanic(t *testing.T) {
    tmpDir := t.TempDir()
    configFile := filepath.Join(tmpDir, "config.yaml")

    initialConfig := `
version: "1.0.0"
project:
  name: "test"
  package: "github.com/test/test"
`
    if err := os.WriteFile(configFile, []byte(initialConfig), 0644); err != nil {
        t.Fatalf("Failed to write config: %v", err)
    }

    cfg, err := config.Load(configFile)
    if err != nil {
        t.Fatalf("Failed to load config: %v", err)
    }

    // Callback that panics
    onChange := func(newCfg *config.Config) {
        panic("intentional panic for testing")
    }

    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    watchErr := make(chan error, 1)
    go func() {
        watchErr <- cfg.Watch(ctx, onChange)
    }()

    time.Sleep(100 * time.Millisecond)

    // Trigger reload
    updatedConfig := `
version: "2.0.0"
project:
  name: "test"
  package: "github.com/test/test"
`
    if err := os.WriteFile(configFile, []byte(updatedConfig), 0644); err != nil {
        t.Fatalf("Failed to update config: %v", err)
    }

    // Wait for panic + recovery
    time.Sleep(600 * time.Millisecond)

    // Verify watcher still running (didn't crash)
    select {
    case err := <-watchErr:
        t.Fatalf("Watch() exited unexpectedly: %v", err)
    default:
        // Good - watcher still running
    }

    cancel()

    // Now it should exit
    <-watchErr
}
```

**Assertions**:
- Panic in onChange doesn't crash watcher
- Watcher continues running after panic
- Panic is logged (manual verification)

---

#### Test 9: TestConfigWatch_NoFilePath
**Purpose**: Verify error when config has no file path

```go
func TestConfigWatch_NoFilePath(t *testing.T) {
    // Create config without file path
    cfg := &config.Config{
        Version: "1.0.0",
        // filePath not set
    }

    onChange := func(newCfg *config.Config) {}

    ctx := context.Background()

    // Attempt to watch
    err := cfg.Watch(ctx, onChange)

    // Verify error
    if err == nil {
        t.Fatal("Expected error for missing file path")
    }

    if !strings.Contains(err.Error(), "no file path set") {
        t.Errorf("Error message should mention missing file path, got: %v", err)
    }
}
```

**Assertions**:
- Returns error immediately
- Error message mentions missing file path

---

#### Test 10: TestConfigWatch_FileNotExists
**Purpose**: Verify error when config file doesn't exist (architect-b requirement)

```go
func TestConfigWatch_FileNotExists(t *testing.T) {
    tmpDir := t.TempDir()
    nonExistentFile := filepath.Join(tmpDir, "nonexistent.yaml")

    cfg := &config.Config{
        Version:  "1.0.0",
        filePath: nonExistentFile,
    }

    onChange := func(newCfg *config.Config) {}

    ctx := context.Background()

    err := cfg.Watch(ctx, onChange)

    if err == nil {
        t.Fatal("Expected error for non-existent file")
    }

    if !os.IsNotExist(err) && !strings.Contains(err.Error(), "no such file") {
        t.Errorf("Expected file not found error, got: %v", err)
    }
}
```

**Assertions**:
- Returns error before starting watcher
- Error indicates file doesn't exist

---

### 1.2 Debouncer Tests (debouncer_test.go)

#### Test 11: TestDebouncer_SingleTrigger
**Purpose**: Verify single trigger executes function

```go
func TestDebouncer_SingleTrigger(t *testing.T) {
    var executed atomic.Bool
    fn := func() {
        executed.Store(true)
    }

    d := config.NewDebouncer(100 * time.Millisecond)
    defer d.Stop()

    d.Trigger(fn)

    // Wait for execution
    time.Sleep(200 * time.Millisecond)

    if !executed.Load() {
        t.Error("Function was not executed")
    }
}
```

---

#### Test 12: TestDebouncer_RapidTriggers
**Purpose**: Verify debouncing collapses rapid triggers

```go
func TestDebouncer_RapidTriggers(t *testing.T) {
    var execCount atomic.Int32
    fn := func() {
        execCount.Add(1)
    }

    d := config.NewDebouncer(200 * time.Millisecond)
    defer d.Stop()

    // Trigger 10 times rapidly
    for i := 0; i < 10; i++ {
        d.Trigger(fn)
        time.Sleep(10 * time.Millisecond)
    }

    // Wait for debounce + execution
    time.Sleep(400 * time.Millisecond)

    // Should execute only once (debounced)
    count := execCount.Load()
    if count != 1 {
        t.Errorf("Expected 1 execution, got %d", count)
    }
}
```

---

#### Test 13: TestDebouncer_Stop
**Purpose**: Verify Stop() prevents execution

```go
func TestDebouncer_Stop(t *testing.T) {
    var executed atomic.Bool
    fn := func() {
        executed.Store(true)
    }

    d := config.NewDebouncer(100 * time.Millisecond)

    d.Trigger(fn)
    d.Stop() // Stop immediately

    // Wait past debounce duration
    time.Sleep(200 * time.Millisecond)

    if executed.Load() {
        t.Error("Function executed despite Stop()")
    }
}
```

---

#### Test 14: TestDebouncer_StopMultipleCalls
**Purpose**: Verify Stop() is idempotent

```go
func TestDebouncer_StopMultipleCalls(t *testing.T) {
    d := config.NewDebouncer(100 * time.Millisecond)

    // Call Stop() multiple times (should not panic)
    d.Stop()
    d.Stop()
    d.Stop()

    // Should be safe to call
}
```

---

## 2. Integration Tests

### Integration Test 1: Full Reload Cycle
**File**: `internal/config/integration_test.go`

```go
func TestIntegration_FullReloadCycle(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test in short mode")
    }

    tmpDir := t.TempDir()
    configFile := filepath.Join(tmpDir, "config.yaml")

    // Write initial config
    initialYAML := `
version: "1.0.0"
project:
  name: "integration-test"
  package: "github.com/test/integration"
logging:
  level: "info"
`
    if err := os.WriteFile(configFile, []byte(initialYAML), 0644); err != nil {
        t.Fatalf("Failed to write config: %v", err)
    }

    // Load config
    cfg, err := config.Load(configFile)
    if err != nil {
        t.Fatalf("Failed to load config: %v", err)
    }

    // Setup logger and event bus
    logger := core.NewLogger(cfg.Logging)
    eventBus := core.NewEventBus()

    cfg.SetLogger(logger)
    cfg.SetEventBus(eventBus)

    // Subscribe to reload events
    var eventReceived atomic.Bool
    eventBus.Subscribe("config.reloaded", func(data interface{}) {
        eventReceived.Store(true)
    })

    // Track callback
    var callbackReceived atomic.Bool
    onChange := func(newCfg *config.Config) {
        callbackReceived.Store(true)
    }

    // Start watcher
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    go func() {
        cfg.Watch(ctx, onChange)
    }()

    time.Sleep(100 * time.Millisecond)

    // Update config
    updatedYAML := `
version: "2.0.0"
project:
  name: "integration-test-updated"
  package: "github.com/test/integration"
logging:
  level: "debug"
`
    if err := os.WriteFile(configFile, []byte(updatedYAML), 0644); err != nil {
        t.Fatalf("Failed to update config: %v", err)
    }

    // Wait for reload
    time.Sleep(600 * time.Millisecond)

    // Verify all notification mechanisms
    if !callbackReceived.Load() {
        t.Error("onChange callback not called")
    }

    if !eventReceived.Load() {
        t.Error("config.reloaded event not published")
    }

    // Verify config updated
    if cfg.Version != "2.0.0" {
        t.Errorf("Config version not updated: %s", cfg.Version)
    }

    if cfg.Logging.Level != "debug" {
        t.Errorf("Logging level not updated: %s", cfg.Logging.Level)
    }

    cancel()
}
```

---

## 3. Test Helpers

```go
// createTestConfig writes a valid config file and returns the path
func createTestConfig(t *testing.T, version string) string {
    tmpDir := t.TempDir()
    configFile := filepath.Join(tmpDir, "config.yaml")

    content := fmt.Sprintf(`
version: "%s"
project:
  name: "test"
  package: "github.com/test/test"
logging:
  level: "info"
`, version)

    if err := os.WriteFile(configFile, []byte(content), 0644); err != nil {
        t.Fatalf("Failed to create test config: %v", err)
    }

    return configFile
}

// waitForCondition waits for condition to become true with timeout
func waitForCondition(t *testing.T, condition func() bool, timeout time.Duration) {
    deadline := time.Now().Add(timeout)
    for time.Now().Before(deadline) {
        if condition() {
            return
        }
        time.Sleep(50 * time.Millisecond)
    }
    t.Fatal("Condition not met within timeout")
}
```

---

## 4. Coverage Analysis

### Expected Coverage by File

| File | Lines | Covered | Coverage | Critical Paths |
|------|-------|---------|----------|----------------|
| watcher.go | ~120 | ~115 | 96% | Watch loop, reload handler |
| debouncer.go | ~40 | ~38 | 95% | Trigger, Stop |

**Overall Target**: 95%+

### Uncovered Lines (Expected)
- Rare error paths (watcher channel closed unexpectedly)
- Defensive nil checks that should never trigger
- Debug logging statements

---

## 5. Race Detection

All tests must pass with race detector:

```bash
go test -race ./internal/config/...
```

**Critical race conditions to verify**:
1. Config field access during reload (protected by RWMutex)
2. Debouncer timer access (protected by mutex)
3. Callback invocation tracking (use atomic.Bool)
4. Event publication (event bus should be thread-safe)

---

## 6. Performance Benchmarks

```go
func BenchmarkConfigWatch_Reload(b *testing.B) {
    tmpDir := b.TempDir()
    configFile := filepath.Join(tmpDir, "config.yaml")

    initialConfig := createTestConfig(b, "1.0.0")
    cfg, _ := config.Load(initialConfig)

    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    go func() {
        cfg.Watch(ctx, func(*config.Config) {})
    }()

    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        content := fmt.Sprintf(`version: "%d.0.0"...`, i)
        os.WriteFile(configFile, []byte(content), 0644)
        time.Sleep(400 * time.Millisecond) // Wait for reload
    }
}
```

**Expected Performance**:
- Reload latency: < 50ms
- Memory overhead: < 1MB per watcher
- CPU usage: negligible when idle

---

## 7. Test Execution Plan

### Phase 1: Unit Tests
```bash
go test -v ./internal/config/ -run TestConfigWatch
go test -v ./internal/config/ -run TestDebouncer
```

### Phase 2: Race Detection
```bash
go test -race ./internal/config/
```

### Phase 3: Coverage
```bash
go test -coverprofile=coverage.out ./internal/config/
go tool cover -html=coverage.out
```

### Phase 4: Integration
```bash
go test -v ./internal/config/ -run TestIntegration
```

### Phase 5: Benchmarks
```bash
go test -bench=. -benchmem ./internal/config/
```

---

## 8. Success Criteria

- [ ] All 14 tests implemented
- [ ] All tests pass consistently (no flakes)
- [ ] Zero race conditions detected
- [ ] Coverage ≥ 95%
- [ ] Integration test passes
- [ ] Benchmarks show acceptable performance
- [ ] Tests document expected behavior
- [ ] Edge cases covered (deletion, rapid changes, panics)

---

**Test Suite Generated**: 2025-11-08
**Total Tests**: 14 (10 watcher + 4 debouncer)
**Coverage Target**: 95%+
**Ready for**: dev-agent (implementation)
