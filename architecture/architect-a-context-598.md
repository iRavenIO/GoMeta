# Architecture Design: internal/context Package - Task #598

## Design Score: 9.0/10.0

## Overview
Create foundational internal/context package to replace core/context.go, providing thread-safe shared state management for GoMeta modules with MVCC transaction support.

## Module Structure

```
internal/context/
├── context.go          # Main Context struct (this task)
├── keys.go             # Typed key system (next task)
├── transaction.go      # MVCC transactions (next task)
├── context_test.go     # Comprehensive tests (later task)
└── doc.go              # Package documentation
```

## Core Design

### Context Struct
```go
package context

import (
    "log/slog"
    "sync"
    
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/internal/config"
)

// Context provides thread-safe shared state for GoMeta modules
type Context struct {
    mu       sync.RWMutex
    data     map[string]interface{}
    config   *config.Config
    logger   *slog.Logger
    eventBus *core.EventBus
}
```

### Constructor
```go
// NewContext creates a new Context instance with config, logger, and event bus
func NewContext(cfg *config.Config, logger *slog.Logger) *Context {
    return &Context{
        data:     make(map[string]interface{}),
        config:   cfg,
        logger:   logger,
        eventBus: core.NewEventBus(logger),
    }
}
```

## Dependencies

### Import Dependencies
- `internal/config` - for Config struct
- `log/slog` - for Logger
- `core` - for EventBus (will be migrated later)
- `sync` - for RWMutex

### Module Dependencies
- PROVIDES: Thread-safe context for all modules
- DEPENDS ON: internal/config, internal/logger, core/eventbus

## Thread Safety

- Uses sync.RWMutex for concurrent access
- Read operations use RLock()
- Write operations use Lock()
- All public methods are thread-safe

## API Surface

### Public Fields (Exported)
- Config *config.Config
- Logger *slog.Logger
- EventBus *core.EventBus

### Private Fields
- mu sync.RWMutex
- data map[string]interface{}

### Public Methods (this task)
- NewContext(cfg, logger) *Context

### Future Methods (later tasks)
- Set(key, value)
- Get(key) (interface{}, bool)
- Has(key) bool
- Delete(key)
- MustGet(key) interface{}
- BeginTransaction() *Transaction

## Backward Compatibility

Must maintain API compatibility with core.Context:
- Same public field names
- Same method signatures
- Drop-in replacement for existing code

## Design Decisions

1. **Private data field**: Prevents direct access, enforces thread safety
2. **Embedded logger/config**: Direct access for convenience
3. **EventBus integration**: Maintains pub/sub capability
4. **RWMutex**: Optimizes for read-heavy workloads

## Quality Targets

- Thread-safe: 100%
- Test coverage: ≥90%
- Zero race conditions
- API compatibility: 100%

## Next Steps

1. Create directory structure
2. Implement context.go
3. Add package documentation
4. Prepare for keys.go (typed keys)
5. Prepare for transaction.go (MVCC)
