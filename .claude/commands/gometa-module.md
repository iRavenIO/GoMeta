# Create a New GoMeta Module (Updated with Agent Integration)

## Overview
This command now integrates with the GoMeta agent system.
When you use this command, multiple agents coordinate to help you.

## Agents Involved
- Researcher Agent (optional): Research module patterns
- Architecture Designer Agent: Design module structure
- GoMeta Developer Agent: Implement module
- Test Engineer Agent: Create comprehensive tests
- Doc Specialist Agent: Generate documentation
- Task Manager Agent: Orchestrate entire workflow
- Reporter Agent: Document progress at each stage

## How This Command Uses the Agent System

### Workflow Flow
```
Researcher → Architecture Designer → Developer → Test Engineer → Doc Specialist
```

### Stage Breakdown

**Stage 1: Research (Optional)**
- Agent: Researcher Agent
- Triggered when: --research flag enabled
- Research topics:
  * "Go module best practices"
  * "GoMeta module patterns"
  * "Error handling strategies for modules"
- Output: Architecture recommendations
- Duration: 15-30 minutes

**Stage 2: Architecture Design**
- Agent: Architecture Designer Agent
- Input: Module requirements
- Design considerations:
  * BaseModule pattern
  * Dependencies (DependsOn)
  * Priority level
  * Public API
  * Integration points
- Output: Module architecture document
- Duration: 1-2 hours

**Stage 3: Implementation**
- Agent: GoMeta Developer Agent
- Input: Architecture design
- Implements:
  * {{MODULE_NAME}}.go file
  * {{MODULE_NAME}}_test.go file
  * doc.go file
  * README.md file
- Follows patterns:
  * Use BaseModule
  * Implement Module interface
  * Setup dependencies
  * Configure priority
  * Add error handling
  * Include event bus integration
  * Support context transactions
- Output: Implemented module code
- Duration: 3-4 hours

**Stage 4: Testing**
- Agent: Test Engineer Agent
- Input: Module implementation
- Creates:
  * Unit tests (>95% coverage)
  * Integration tests
  * Lifecycle tests
  * Error handling tests
- Uses pattern:
  ```go
  tests := []struct {
      name    string
      setup   func(*core.Context)
      input   interface{}
      want    interface{}
      wantErr bool
  }{...}
  ```
- Output: Test suite with coverage reports
- Duration: 2-3 hours

**Stage 5: Documentation**
- Agent: Doc Specialist Agent
- Input: Module code and tests
- Creates:
  * Godoc comments
  * README.md with examples
  * Integration guide
  * Configuration documentation
- Output: Complete documentation
- Duration: 1-2 hours

**Stage 6: Registration & Validation**
- Agent: GoMeta Developer Agent
- Register module in runtime
- Run all tests
- Verify DAG resolution
- Output: Validation report
- Duration: 30 minutes

## Command Usage

### Basic Usage
```bash
/gometa-dev-module create auth
```

### With Research
```bash
/gometa-dev-module create auth --research
```

### With Specific Dependencies
```bash
/gometa-dev-module create cache --dependencies "config,logger"
```

### With Priority Setting
```bash
/gometa-dev-module create metrics --priority high
```

### Full Example
```bash
/gometa-dev-module create authentication \
  --description "User authentication system" \
  --dependencies "config,logger,error-handler" \
  --priority high \
  --research
```

## How Agents Communicate

```
Task Manager receives your command
     ↓
Calls Researcher (optional)
     ↓
Sends findings to Architecture Designer
     ↓
Sends design to GoMeta Developer
     ↓
Sends code to Test Engineer
     ↓
Sends tests to Doc Specialist
     ↓
All send outputs to Reporter Agent
     ↓
Reporter generates consolidated report
```

## Progress Reporting

As each stage completes:
- Reporter Agent generates a report
- Audio summary plays (if enabled)
- Report saved to: ~/reports/gometa/modules/{{MODULE_NAME}}-{{STAGE}}.txt

Final Report Includes:
- Module architecture
- Implementation summary
- Test results and coverage
- Documentation contents
- Integration validation
- Any issues encountered

## Step-by-Step Instructions

1. **First, understand the module requirements** (Task Manager analyzes):
   - Module name: {{MODULE_NAME}}
   - Dependencies: {{DEPENDENCIES}}
   - Priority level: {{PRIORITY}}
   - Purpose: {{PURPOSE}}

2. **Architecture Designer creates this structure**:
   ```
   modules/{{MODULE_NAME}}/
   ├── {{MODULE_NAME}}.go      # Main module implementation
   ├── {{MODULE_NAME}}_test.go # Unit tests
   ├── doc.go                   # Package documentation
   └── README.md                # Module documentation
   ```

3. **GoMeta Developer implements following**:
   - BaseModule pattern for boilerplate reduction
   - Implement core.Module interface
   - Set up proper dependencies
   - Configure priority level
   - Add error handling with structured errors
   - Include event bus integration
   - Support context transactions

4. **Test Engineer creates comprehensive tests**:
   - Table-driven test cases
   - Mock dependencies
   - Test error paths
   - Achieve >95% coverage

5. **GoMeta Developer registers the module**:
   - Update cmd/compile.go or relevant command
   - Add configuration options if needed

6. **Doc Specialist updates documentation**:
   - Add godoc comments
   - Update module list in documentation
   - Add usage examples

7. **GoMeta Developer runs validation**:
   - Execute unit tests
   - Run integration tests
   - Check for circular dependencies
   - Verify DAG resolution

Remember to follow GoMeta patterns from CLAUDE.md and ensure compatibility with the existing module ecosystem.