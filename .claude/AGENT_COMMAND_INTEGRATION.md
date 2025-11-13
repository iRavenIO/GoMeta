# Agent-Command Integration Guide

## How Commands Trigger Agents

### Command Reception Flow
1. User enters command: `/gometa-dev-feature auth`
2. Task Manager receives command
3. Task Manager parses command type
4. Task Manager loads corresponding agent orchestration config
5. Task Manager initiates agent chain

### Agent Chain Execution
Each command follows a specific agent chain:

#### gometa-dev-feature Chain
```
Researcher (Analysis, Research)
     ↓
Architecture Designer (Design, Validation)
     ↓
GoMeta Developer (Implementation, Integration)
     ↓
Test Engineer (Testing, Coverage Validation)
     ↓
Doc Specialist (Documentation)
     ↓
GoMeta Developer (Integration Validation)
     ↓
Reporter (Final Report)
```

#### gometa-dev-bugfix Chain
```
Analyzer/Researcher (Analysis, Root Cause)
     ↓
(Researcher - if complex)
     ↓
GoMeta Developer (Fix Implementation)
     ↓
Test Engineer (Regression Testing)
     ↓
GoMeta Developer (Validation)
     ↓
Doc Specialist (Documentation)
     ↓
Reporter (Final Report)
```

#### gometa-dev-module Chain
```
Architecture Designer (Planning)
     ↓
GoMeta Developer (Implementation)
     ↓
Test Engineer (Testing)
     ↓
Doc Specialist (Documentation)
     ↓
GoMeta Developer (Registration)
     ↓
Reporter (Final Report)
```

#### gometa-dev-plugin Chain
```
Researcher (Research)
     ↓
Architecture Designer (Design)
     ↓
Plugin Developer (Implementation)
     ↓
Test Engineer (Testing)
     ↓
Doc Specialist (Documentation)
     ↓
Reporter (Final Report)
```

#### gometa-dev-system Chain
```
Researcher (Deep Research)
     ↓
Architecture Designer (Architecture Design)
     ↓
Task Manager (Detailed Planning)
     ↓
GoMeta Developer (Implementation - Phases)
     ↓
Test Engineer (Comprehensive Testing)
     ↓
Doc Specialist (Documentation)
     ↓
Reporter (Final Report)
```

## Agent Input/Output

### Researcher Agent
**Input**:
```json
{
  "task_id": "TASK-001",
  "question": "How to implement feature X?",
  "context": {
    "framework": "GoMeta",
    "requirements": [...],
    "constraints": [...]
  }
}
```

**Output**:
```json
{
  "sub_questions": [...],
  "architecture_recommendation": {...},
  "risk_assessment": {...},
  "confidence_score": 0.85
}
```

### Architecture Designer Agent
**Input**:
```json
{
  "requirements": {...},
  "researcher_findings": {...},
  "gometa_context": {...}
}
```

**Output**:
```json
{
  "architecture_design": {...},
  "component_diagram": {...},
  "interface_specifications": {...},
  "integration_plan": {...}
}
```

### GoMeta Developer Agent
**Input**:
```json
{
  "architecture_design": {...},
  "requirements": {...},
  "code_context": {...}
}
```

**Output**:
```json
{
  "implemented_code": [...],
  "configuration_files": [...],
  "integration_code": [...],
  "test_scaffolding": [...]
}
```

### Test Engineer Agent
**Input**:
```json
{
  "implementation_code": [...],
  "requirements": {...},
  "testing_strategy": {...}
}
```

**Output**:
```json
{
  "test_suite": [...],
  "coverage_reports": {...},
  "benchmark_results": {...},
  "test_validation": {...}
}
```

### Doc Specialist Agent
**Input**:
```json
{
  "implementation_code": [...],
  "test_results": {...},
  "architecture_design": {...},
  "requirements": {...}
}
```

**Output**:
```json
{
  "api_documentation": {...},
  "user_guides": [...],
  "architecture_documentation": {...},
  "examples": [...]
}
```

### Reporter Agent
**Input**:
```json
{
  "stage_outputs": [...],
  "metrics": {...},
  "status": "success|failure",
  "issues": [...]
}
```

**Output**:
```json
{
  "formatted_report": "...",
  "audio_summary": "...",
  "log_file": "path/to/log",
  "metrics_summary": {...}
}
```

## Data Flow Between Agents

```mermaid
graph TD
    A[User Command] --> B[Task Manager]
    B --> C[Researcher]
    C --> D[Task Manager]
    D --> E[Architecture Designer]
    E --> D
    D --> F[GoMeta Developer]
    F --> D
    D --> G[Test Engineer]
    G --> D
    D --> H[Doc Specialist]
    H --> D
    D --> I[Reporter]
    I --> J[User Report]
```

## Command-Agent Mapping

| Command | Primary Agents | Optional Agents | Always Used |
|---------|---------------|-----------------|-------------|
| gometa-dev-feature | Researcher, Architecture, Developer, Test, Doc | - | Task Manager, Reporter |
| gometa-dev-bugfix | Developer, Test | Researcher, Doc | Task Manager, Reporter |
| gometa-dev-module | Architecture, Developer, Test, Doc | Researcher | Task Manager, Reporter |
| gometa-dev-plugin | Researcher, Architecture, Plugin Dev, Test, Doc | - | Task Manager, Reporter |
| gometa-dev-system | All agents | - | Task Manager, Reporter |

## Timeout and Failure Handling

### Stage Timeouts
```yaml
timeouts:
  research: 45 minutes
  architecture: 4 hours
  implementation: 8 hours
  testing: 4 hours
  documentation: 3 hours
```

### Failure Recovery
```yaml
recovery_strategy:
  first_failure:
    action: retry_same_agent
    max_attempts: 1

  second_failure:
    action: use_fallback_agent
    fallback_map:
      Architecture Designer: Researcher
      Plugin Developer: GoMeta Developer

  third_failure:
    action: escalate_to_researcher
    research_depth: comprehensive

  final_failure:
    action: human_escalation
    notification: immediate
```

### Human Escalation
```json
{
  "escalation_type": "critical_failure",
  "failed_stage": "implementation",
  "error_details": {...},
  "attempted_recovery": [...],
  "next_steps": [
    "Review error logs",
    "Check architecture design",
    "Manual implementation required"
  ]
}
```

## Success Criteria Per Stage

### Researcher Stage
```yaml
success_criteria:
  - sub_questions_answered: true
  - architecture_recommendation: provided
  - confidence_score: ">0.75"
  - evidence_quality: documented
```

### Architecture Stage
```yaml
success_criteria:
  - design_follows_patterns: true
  - interfaces_specified: true
  - integration_points: identified
  - no_circular_dependencies: true
```

### Implementation Stage
```yaml
success_criteria:
  - code_follows_patterns: true
  - functionality_implemented: true
  - error_handling: comprehensive
  - compiles_without_errors: true
```

### Testing Stage
```yaml
success_criteria:
  - coverage: ">95%"
  - all_tests_pass: true
  - no_race_conditions: true
  - performance_acceptable: true
```

### Documentation Stage
```yaml
success_criteria:
  - api_docs_complete: true
  - examples_provided: true
  - integration_guide: written
  - user_guide: clear
```

### Integration Stage
```yaml
success_criteria:
  - no_conflicts: true
  - all_tests_pass: true
  - dag_validation: passes
  - performance_unaffected: true
```

## Monitoring and Metrics

### Per-Agent Metrics
```json
{
  "agent_name": "Researcher",
  "metrics": {
    "execution_time": "25 minutes",
    "success_rate": 0.96,
    "output_quality": 0.88,
    "common_errors": ["timeout", "insufficient_context"]
  }
}
```

### Per-Command Metrics
```json
{
  "command": "gometa-dev-feature",
  "metrics": {
    "total_time": "10 hours",
    "agent_breakdown": {
      "researcher": "45 minutes",
      "architecture": "2 hours",
      "implementation": "5 hours",
      "testing": "2 hours",
      "documentation": "15 minutes"
    },
    "test_coverage": 96,
    "documentation_completeness": 100,
    "issues_encountered": 2
  }
}
```

### System Metrics
```json
{
  "system_metrics": {
    "agent_utilization": 0.75,
    "average_command_duration": "6 hours",
    "success_rate_by_command": {
      "gometa-dev-feature": 0.92,
      "gometa-dev-bugfix": 0.98,
      "gometa-dev-module": 0.95,
      "gometa-dev-plugin": 0.90,
      "gometa-dev-system": 0.85
    },
    "common_failure_patterns": [
      "timeout_during_research",
      "test_coverage_below_threshold",
      "architecture_validation_failed"
    ]
  }
}
```

## Agent Communication Protocol

### Message Format
```json
{
  "message_id": "uuid-v4",
  "timestamp": "2024-01-15T10:30:00Z",
  "from_agent": "Researcher",
  "to_agent": "Task Manager",
  "command_id": "TASK-001",
  "stage": "research",
  "payload": {
    "type": "result",
    "data": {...}
  },
  "metadata": {
    "priority": "high",
    "timeout": 1800,
    "retry_count": 0
  }
}
```

### Event Types
```yaml
events:
  stage_started:
    description: "Agent begins processing"
    data: {agent, stage, command_id}

  stage_completed:
    description: "Agent completes successfully"
    data: {agent, stage, results, metrics}

  stage_failed:
    description: "Agent encounters error"
    data: {agent, stage, error, recovery_action}

  report_generated:
    description: "Reporter creates output"
    data: {report_type, content, location}
```

## Integration Testing

### Test Command Integration
```bash
# Test feature development
/test-integration gometa-dev-feature --dry-run

# Test bug fix
/test-integration gometa-dev-bugfix --dry-run

# Validate agent chain
/validate-chain gometa-dev-module
```

### Integration Validation
```yaml
validation_points:
  - command_received: true
  - agents_dispatched: correct_sequence
  - data_flow: uninterrupted
  - timeouts_respected: true
  - failures_handled: gracefully
  - reports_generated: complete
```