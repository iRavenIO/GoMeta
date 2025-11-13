# Command Usage Examples

## Feature Development Examples

### Example 1: Implement Plugin System
```bash
/gometa-dev-feature "plugin system" \
  --description "Complete plugin management system with hot reload" \
  --modules-affected "core,runtime,config" \
  --complexity complex \
  --priority critical \
  --research
```

**Expected output**:
- Plugin manager module
- Hot-reload capability
- Plugin discovery system
- Comprehensive tests (>95% coverage)
- Complete documentation

**Estimated time**: 12-16 hours

### Example 2: Add Observability
```bash
/gometa-dev-feature "observability" \
  --description "Metrics, logging, and tracing system" \
  --modules-affected "runtime,modules" \
  --complexity moderate \
  --priority high
```

**Expected output**:
- Observability module
- Metrics collection
- Event logging
- Distributed tracing
- Documentation

**Estimated time**: 8-10 hours

### Example 3: Implement Workflow Engine
```bash
/gometa-dev-feature "workflow-engine" \
  --description "DAG-based workflow execution" \
  --modules-affected "core,runtime" \
  --complexity complex \
  --priority critical \
  --research \
  --deadline "2024-02-15"
```

**Expected output**:
- Workflow definition language
- Execution engine
- State management
- Error handling
- Complete test suite

**Estimated time**: 14-18 hours

## Bug Fix Examples

### Example 1: Fix Race Condition
```bash
/gometa-dev-bugfix "race condition in registry" \
  --issue-id 123 \
  --severity critical \
  --affected-modules "core" \
  --priority immediate
```

**Agents used**:
- Analyzer: Find root cause
- Developer: Fix implementation
- Test Engineer: Regression testing
- Doc Specialist: Document fix

**Estimated time**: 3-4 hours

### Example 2: Fix Memory Leak
```bash
/gometa-dev-bugfix "plugin loader memory leak" \
  --severity high \
  --affected-modules "plugin" \
  --research
```

**Agents used**:
- Researcher: Similar issues research
- Developer: Fix implementation
- Test Engineer: Performance validation

**Estimated time**: 4-5 hours

### Example 3: Fix Compilation Performance
```bash
/gometa-dev-bugfix "slow compilation for large projects" \
  --description "Compilation takes >5 minutes" \
  --severity medium \
  --affected-modules "parser,generator"
```

**Expected output**:
- Performance profiling results
- Optimized code
- Benchmark comparisons
- No functionality regression

**Estimated time**: 5-6 hours

## Module Creation Examples

### Example 1: Create Metrics Module
```bash
/gometa-dev-module create metrics \
  --description "Prometheus metrics collection" \
  --dependencies "config,logger" \
  --priority high \
  --with-events
```

**Output**:
- Metrics module with BaseModule pattern
- Event publishing integration
- 95%+ test coverage
- Complete documentation

**Estimated time**: 8-10 hours

### Example 2: Create Cache Module
```bash
/gometa-dev-module create cache \
  --description "In-memory caching system" \
  --dependencies "config" \
  --priority normal \
  --type extension
```

**Output**:
- Cache module implementation
- Eviction policies
- Thread-safe operations
- Benchmark tests

**Estimated time**: 6-8 hours

### Example 3: Create Security Module
```bash
/gometa-dev-module create security \
  --description "Security scanning and validation" \
  --dependencies "parser,config" \
  --priority critical \
  --with-cli \
  --with-events
```

**Output**:
- Security module
- CLI commands
- Event notifications
- Vulnerability scanning
- Audit logging

**Estimated time**: 10-12 hours

## Plugin Creation Examples

### Example 1: Create Admin Panel Plugin
```bash
/gometa-dev-plugin create admin \
  --description "Admin interface and management" \
  --with-database \
  --with-routes \
  --with-commands \
  --priority high
```

**Output**:
- Complete admin plugin
- Web interface routes
- Admin commands
- Database models
- Tests >90% coverage

**Estimated time**: 12-14 hours

### Example 2: Create Payment Plugin
```bash
/gometa-dev-plugin create stripe-payments \
  --description "Stripe payment processing" \
  --with-routes \
  --with-commands
```

**Output**:
- Stripe integration plugin
- Payment routes
- Configuration system
- Webhooks handling
- Complete documentation

**Estimated time**: 10-12 hours

### Example 3: Create Authentication Plugin
```bash
/gometa-dev-plugin create jwt-auth \
  --description "JWT authentication with refresh tokens" \
  --with-database \
  --with-routes \
  --with-commands \
  --priority high
```

**Output**:
- JWT authentication
- Refresh token system
- User management
- Protected routes
- Migration scripts

**Estimated time**: 11-13 hours

## System Feature Examples

### Example 1: Implement Workflow Engine
```bash
/gometa-dev-system develop "workflow engine" \
  --description "Complete DAG-based workflow system" \
  --scope system-wide \
  --impact critical \
  --research
```

This triggers deep research, comprehensive architecture design, multi-phase implementation, extensive testing, and documentation.

**Estimated time**: 16-20 hours

### Example 2: Build Security Framework
```bash
/gometa-dev-system develop "security framework" \
  --description "Authentication, authorization, and audit" \
  --scope system-wide \
  --impact critical
```

**Output**:
- Security module
- Authentication system
- Authorization framework
- Vulnerability scanning
- Complete documentation

**Estimated time**: 14-18 hours

### Example 3: Implement Hot-Reload
```bash
/gometa-dev-system develop "hot-reload" \
  --description "Plugin hot-reload capability" \
  --scope module-level \
  --impact high \
  --research
```

**Output**:
- File watching system
- Plugin reload mechanism
- State preservation
- Zero-downtime updates

**Estimated time**: 10-14 hours

## Quick Reference: Command Patterns

### Pattern: Basic Usage
```bash
/gometa-dev-[command-type] [name|description]
```

### Pattern: With Options
```bash
/gometa-dev-[command-type] [name] \
  --description "description" \
  --priority high \
  --complexity moderate
```

### Pattern: With Research
```bash
/gometa-dev-[command-type] [name] \
  --description "description" \
  --research \
  --priority critical
```

## Expected Durations

| Task | Duration | Agents |
|------|----------|--------|
| Simple bug fix | 2-3 hours | 4 agents |
| Complex bug fix | 4-5 hours | 5 agents |
| Module creation | 8-10 hours | 5 agents |
| Plugin creation | 10-14 hours | 6 agents |
| Feature development | 10-16 hours | 7 agents |
| System feature | 14-20 hours | All agents |

## Monitoring Progress

All commands produce reports:

```bash
# View active tasks
/task-manager list active

# View specific task
/task-manager status [TASK-ID]

# View reports
cat ~/reports/gometa/tasks/TASK-XXX-[stage].txt

# View metrics
cat ~/task_manager/logs/TASK-XXX-metrics.json
```

## Complex Workflow Examples

### Full Plugin Development with Testing
```bash
# Step 1: Create plugin
/gometa-dev-plugin create oauth \
  --description "OAuth2 authentication" \
  --with-database \
  --with-routes \
  --research

# Step 2: Generate comprehensive tests
/gometa-test create --path plugins/oauth --coverage 98

# Step 3: Refactor if needed
/gometa-refactor --component plugins/oauth \
  --goals "optimize performance"

# Step 4: Generate documentation
/doc-specialist generate --target plugins/oauth \
  --comprehensive
```

### System-Wide Feature Implementation
```bash
# Step 1: Research and design
/gometa-dev-system develop "agent-system" \
  --description "Complete agent orchestration" \
  --research \
  --scope system-wide

# Step 2: Create supporting modules
/gometa-dev-module create agent-runtime \
  --dependencies "core,events,context"

/gometa-dev-module create agent-registry \
  --dependencies "agent-runtime"

# Step 3: Integration testing
/test-engineer integration --scope agents \
  --comprehensive

# Step 4: Documentation
/doc-specialist generate --scope agent-system \
  --include-architecture \
  --include-examples
```

## Best Practices

### For Feature Development
1. Always enable research for complex features
2. Set realistic deadlines
3. Include all affected modules
4. Specify complexity accurately

### For Bug Fixes
1. Include issue ID when available
2. Set appropriate severity
3. Research similar issues
4. Test thoroughly

### For Module Creation
1. List all dependencies
2. Choose appropriate priority
3. Include events for observability
4. Target >95% test coverage

### For Plugin Development
1. Research existing solutions
2. Plan routes and commands
3. Include database if stateful
4. Document thoroughly

### For System Features
1. Always do deep research
2. Plan phased implementation
3. Consider backward compatibility
4. Include migration guides

## Troubleshooting Commands

### Command Fails to Start
```bash
# Check task manager status
/task-manager status

# View error logs
tail -f ~/task_manager/logs/error.log

# Reset if needed
/task-manager reset --confirm
```

### Agent Timeout
```bash
# Check agent status
/task-manager agent-status [agent-name]

# Extend timeout
/task-manager extend-timeout [TASK-ID] --minutes 30
```

### Research Takes Too Long
```bash
# Use quick research mode
/gometa-dev-feature [name] --research-depth quick

# Skip research
/gometa-dev-feature [name] --research false
```