# GoMeta Master Workflow

## Workflow Activation Commands

### For New Features
```bash
/task-manager create feature "Add payment processing plugin with Stripe"
```

### For Bug Fixes
```bash
/task-manager fix bug "Plugin loader fails on hot reload"
```

### For Refactoring
```bash
/task-manager refactor "Optimize plugin registry performance"
```

### For Plugin Creation
```bash
/task-manager create plugin "authentication" --type jwt --priority high
```

### For Documentation
```bash
/task-manager generate docs --target plugins/auth --comprehensive
```

## Agent Coordination Rules

1. **Serial Processing**
   - Reporter Agent always processes serially
   - Other agents can work in parallel when no dependencies

2. **Research First Policy**
   - Complex tasks always start with Researcher
   - Simple bugs may skip research

3. **Reporting Cadence**
   - Every stage completion triggers Reporter
   - Audio summaries for high-priority tasks

4. **Failure Escalation**
   - Retry once with same agent
   - Try alternative agent
   - Escalate to Researcher
   - Final escalation to human

## Communication Protocol
```json
{
  "message_id": "uuid",
  "from": "agent_name",
  "to": "agent_name",
  "task_id": "TASK-XXX",
  "payload": {},
  "timestamp": "ISO-8601",
  "priority": "high|medium|low"
}
```

## Workflow Definitions

### New Feature Workflow
```yaml
name: new_feature
description: "Create new feature or capability"
stages:
  - name: research
    agent: Researcher
    duration: 30m
    required: true

  - name: architecture
    agent: Architecture Designer
    duration: 2h
    depends_on: research

  - name: implementation
    agent: Plugin Developer
    duration: 4h
    depends_on: architecture

  - name: testing
    agent: Test Engineer
    duration: 2h
    depends_on: implementation
    parallel: false

  - name: documentation
    agent: Documentation Specialist
    duration: 1h
    depends_on: testing

fallback_chain:
  Architecture Designer: [Researcher]
  Plugin Developer: [GoMeta Developer, Researcher]
  Test Engineer: [Plugin Developer]
```

### Bug Fix Workflow
```yaml
name: bug_fix
description: "Fix identified bugs"
stages:
  - name: analysis
    agent: Researcher
    duration: 15m
    required: conditional  # Based on complexity

  - name: implementation
    agent: GoMeta Developer
    duration: 2h
    depends_on: analysis

  - name: testing
    agent: Test Engineer
    duration: 1h
    depends_on: implementation

  - name: documentation
    agent: Documentation Specialist
    duration: 30m
    depends_on: testing
    optional: true
```

### Plugin Creation Workflow
```yaml
name: plugin_creation
description: "Create new GoMeta plugin"
stages:
  - name: research
    agent: Researcher
    duration: 45m
    required: true

  - name: architecture
    agent: Architecture Designer
    duration: 2h
    depends_on: research

  - name: scaffold
    agent: Plugin Developer
    duration: 1h
    depends_on: architecture
    action: "Create plugin structure"

  - name: implementation
    agent: Plugin Developer
    duration: 6h
    depends_on: scaffold
    action: "Implement plugin logic"

  - name: testing
    agent: Test Engineer
    duration: 3h
    depends_on: implementation

  - name: documentation
    agent: Documentation Specialist
    duration: 2h
    depends_on: testing
```

### Performance Optimization Workflow
```yaml
name: performance_optimization
description: "Optimize system performance"
stages:
  - name: profiling
    agent: Researcher
    duration: 1h
    action: "Profile and identify bottlenecks"

  - name: analysis
    agent: Architecture Designer
    duration: 2h
    depends_on: profiling

  - name: optimization
    agent: GoMeta Developer
    duration: 4h
    depends_on: analysis

  - name: benchmarking
    agent: Test Engineer
    duration: 2h
    depends_on: optimization
    action: "Run benchmarks and compare"

  - name: documentation
    agent: Documentation Specialist
    duration: 1h
    depends_on: benchmarking
```

### Refactoring Workflow
```yaml
name: refactoring
description: "Refactor existing code"
stages:
  - name: analysis
    agent: Code Analyzer
    duration: 1h

  - name: planning
    agent: Architecture Designer
    duration: 1h
    depends_on: analysis

  - name: refactoring
    agent: Refactoring Agent
    duration: 3h
    depends_on: planning

  - name: testing
    agent: Test Engineer
    duration: 2h
    depends_on: refactoring

  - name: documentation
    agent: Documentation Specialist
    duration: 30m
    depends_on: testing
    optional: true
```

## Agent Registry

### Core Agents
```yaml
agents:
  Researcher:
    type: research
    config: .claude/agents/researcher.md
    capabilities: [web_search, analysis, decomposition]
    timeout: 30m

  Reporter:
    type: reporting
    config: .claude/agents/reporter.md
    capabilities: [text_report, audio_summary, logging]
    serial: true  # Always processes serially

  Task Manager:
    type: orchestration
    config: .claude/agents/task-manager.md
    capabilities: [coordination, monitoring, escalation]
    always_active: true

  Architecture Designer:
    type: design
    config: .claude/agents/architecture-designer.md
    capabilities: [system_design, pattern_application]

  Plugin Developer:
    type: implementation
    config: .claude/agents/plugin-developer.md
    capabilities: [plugin_creation, code_generation]

  Test Engineer:
    type: testing
    config: .claude/agents/test-engineer.md
    capabilities: [test_generation, coverage_analysis]

  Documentation Specialist:
    type: documentation
    config: .claude/agents/doc-specialist.md
    capabilities: [readme_generation, api_docs, diagrams]
```

### Alternative Agents
```yaml
alternative_agents:
  GoMeta Developer:
    type: implementation
    capabilities: [general_coding, bug_fixes]
    fallback_for: [Plugin Developer]

  Code Analyzer:
    type: analysis
    capabilities: [code_review, complexity_analysis]

  Refactoring Agent:
    type: implementation
    capabilities: [code_refactoring, optimization]

  Performance Agent:
    type: optimization
    capabilities: [profiling, benchmarking]

  Issue Analyzer:
    type: analysis
    capabilities: [bug_analysis, root_cause]
```

## Monitoring Dashboard

Track in `~/task_manager/dashboard/`:

### Active Tasks
```json
{
  "active_tasks": [
    {
      "task_id": "TASK-001",
      "type": "plugin_creation",
      "current_stage": "implementation",
      "current_agent": "Plugin Developer",
      "started": "2024-01-15T10:00:00Z",
      "progress": 45,
      "eta": "2024-01-15T18:00:00Z"
    }
  ]
}
```

### Agent Performance
```json
{
  "agent_metrics": {
    "Researcher": {
      "tasks_completed": 25,
      "success_rate": 0.96,
      "avg_duration": "25m",
      "last_active": "2024-01-15T14:30:00Z"
    }
  }
}
```

### System Health
```json
{
  "system_health": {
    "status": "healthy",
    "queue_length": 3,
    "avg_completion_time": "4h 30m",
    "failure_rate": 0.05,
    "agents_online": 7
  }
}
```

## Error Handling

### Failure Types
```yaml
failures:
  timeout:
    action: retry_with_extended_timeout
    max_retries: 1
    escalate_to: Task Manager

  agent_error:
    action: use_fallback_agent
    fallback_timeout: 2x_original
    escalate_to: Researcher

  dependency_failure:
    action: wait_and_retry
    wait_time: 5m
    max_retries: 3

  resource_unavailable:
    action: queue_for_later
    requeue_delay: 30m

  validation_failure:
    action: request_human_intervention
    notification: immediate
```

### Recovery Strategies
1. **Automatic Retry** - For transient failures
2. **Fallback Agent** - Use alternative agent
3. **Research Consultation** - Get new approach from Researcher
4. **Human Escalation** - Request user intervention
5. **Task Postponement** - Queue for later retry

## Quality Gates

### Stage Completion Criteria
```yaml
quality_gates:
  research:
    min_confidence: 0.7
    required_outputs: [findings, architecture_suggestion]

  architecture:
    required_outputs: [design, patterns_applied]
    validation: component_completeness

  implementation:
    required_outputs: [code_files, test_stubs]
    validation: compilation_success

  testing:
    min_coverage: 90
    all_tests_pass: true

  documentation:
    required_sections: [readme, api_reference]
    examples_count: 3
```

## Usage Examples

### Example 1: Create Authentication Plugin
```bash
/task-manager create plugin "jwt-auth" \
  --description "JWT authentication with refresh tokens" \
  --priority high \
  --deadline "2024-01-20"
```

### Example 2: Fix Critical Bug
```bash
/task-manager fix bug \
  --issue-id 123 \
  --description "Memory leak in plugin loader" \
  --priority critical
```

### Example 3: Performance Optimization
```bash
/task-manager optimize performance \
  --target "plugin-registry" \
  --metric "load-time" \
  --goal "reduce by 50%"
```

### Example 4: Generate Documentation
```bash
/task-manager generate documentation \
  --scope "all-plugins" \
  --format "markdown" \
  --include-examples true
```

## Workflow State Management

### State File Location
```
~/task_manager/state.json
```

### State Structure
```json
{
  "version": "1.0.0",
  "active_tasks": [],
  "completed_tasks": [],
  "agent_registry": {},
  "workflow_definitions": {},
  "performance_metrics": {},
  "configuration": {
    "default_timeout": "30m",
    "max_parallel_agents": 5,
    "audio_enabled": true,
    "reporting_level": "detailed"
  }
}
```

## Best Practices

1. **Always Start with Research** for complex tasks
2. **Use Reporter** for every stage completion
3. **Implement Fallback Chains** for critical workflows
4. **Monitor Agent Performance** regularly
5. **Document Failures** for improvement
6. **Maintain State Consistency** across restarts
7. **Version Control Workflows** for reproducibility