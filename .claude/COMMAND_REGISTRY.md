# GoMeta Command Registry

## Command Categories

### User-Facing Commands (Teaching Tools)
These commands teach users how to develop with GoMeta.

| Command | Purpose | Users |
|---------|---------|-------|
| gometa-module | Create modules | GoMeta users |
| gometa-test | Generate tests | GoMeta users |
| gometa-refactor | Refactor code | GoMeta users |
| gometa-template | Create templates | GoMeta users |

### GoMeta Development Commands (Framework Development)
These commands help develop GoMeta itself.

| Command | Purpose | Agents Used | Duration |
|---------|---------|-------------|----------|
| gometa-dev-feature | Develop features | All 7 agents | 8-12 hours |
| gometa-dev-bugfix | Fix bugs | 6 agents | 3-5 hours |
| gometa-dev-module | Create modules | 5 agents | 8-10 hours |
| gometa-dev-plugin | Create plugins | 5 agents | 9-12 hours |
| gometa-dev-system | System features | All 7 agents | 12-20 hours |

## Command Usage by Task

### Task: Add New Feature to GoMeta
```bash
/gometa-dev-feature {{feature-name}} --priority high --complexity moderate
```
**Agents**: Researcher → Architecture → Developer → Test → Doc
**Estimated Time**: 8-12 hours

### Task: Fix Bug in GoMeta
```bash
/gometa-dev-bugfix {{issue-description}} --severity high
```
**Agents**: Analyzer → Developer → Test → Doc
**Estimated Time**: 3-5 hours

### Task: Create New Module for GoMeta
```bash
/gometa-dev-module create {{module-name}} --dependencies {{list}}
```
**Agents**: Architecture → Developer → Test → Doc
**Estimated Time**: 8-10 hours

### Task: Create Built-In Plugin
```bash
/gometa-dev-plugin create {{plugin-name}} --with-routes --with-commands
```
**Agents**: Researcher → Architecture → Developer → Test → Doc
**Estimated Time**: 9-12 hours

### Task: Implement System Feature
```bash
/gometa-dev-system develop {{feature}} --impact critical --research
```
**Agents**: All 7 agents
**Estimated Time**: 12-20 hours

## Agent Responsibilities in Commands

### Researcher Agent
- Analyzes requirements
- Researches patterns
- Recommends approaches
- Provides evidence-based guidance
- Used in: All dev commands

### Architecture Designer Agent
- Designs structures
- Plans interfaces
- Validates patterns
- Creates specifications
- Used in: All dev commands

### GoMeta Developer Agent
- Implements code
- Follows patterns
- Adds integration
- Validates integration
- Used in: All dev commands

### Plugin Developer Agent
- Implements plugins
- Creates manifests
- Adds routes/commands
- Tests isolation
- Used in: gometa-dev-plugin

### Test Engineer Agent
- Generates tests
- Validates coverage
- Ensures quality
- Reports results
- Used in: All dev commands

### Doc Specialist Agent
- Creates documentation
- Generates examples
- Documents APIs
- Provides guides
- Used in: All dev commands

### Task Manager Agent
- Orchestrates workflow
- Manages stages
- Monitors progress
- Handles failures
- Used in: All dev commands

### Reporter Agent
- Generates reports
- Creates audio summaries
- Maintains logs
- Tracks metrics
- Used in: All dev commands

## Command Workflow Diagram

```
User Command
     ↓
Task Manager receives command
     ↓
Determines command type
     ↓
Dispatches to appropriate agents per workflow
     ↓
Stage 1: Researcher (if needed)
     ↓
Stage 2: Architecture Designer
     ↓
Stage 3: GoMeta Developer
     ↓
Stage 4: Test Engineer
     ↓
Stage 5: Doc Specialist
     ↓
Stage 6: Integration Validation (if needed)
     ↓
Reporter generates consolidated report
     ↓
Audio summary (if enabled)
     ↓
Complete
```

## Integration Points

### With Agent System
- All commands trigger Task Manager
- Task Manager coordinates agents
- Reporter tracks all stages
- Researcher provides evidence

### With Workflows
- Commands follow workflow patterns
- Feature development → feature-workflow
- Bug fixing → bugfix-workflow
- Module creation → module-workflow
- Plugin development → plugin-workflow
- System development → system-workflow

### With File System
- Reports saved to: `~/reports/gometa/`
- Logs saved to: `~/task_manager/logs/`
- Commands reference: `.claude/commands/`
- State stored in: `~/task_manager/state.json`

## Quick Reference

### Most Used Commands
1. `/gometa-dev-feature` - Develop new GoMeta features
2. `/gometa-dev-bugfix` - Fix GoMeta bugs
3. `/gometa-dev-module` - Create GoMeta modules
4. `/gometa-dev-plugin` - Create GoMeta plugins

### Command Flags
- `--research`: Enable research phase
- `--priority`: Set priority level
- `--duration`: Estimated completion time
- `--deadline`: Target completion date
- `--description`: Feature/bug description
- `--complexity`: simple|moderate|complex
- `--severity`: critical|high|medium|low

## Command Comparison

| Aspect | User Commands | Dev Commands |
|--------|---------------|--------------|
| Purpose | Teach GoMeta usage | Develop GoMeta itself |
| Agents | Reference agents | Full orchestration |
| Duration | Educational | 3-20 hours |
| Output | Learning material | Production code |
| Testing | Examples | >95% coverage |
| Documentation | Guides | Complete API docs |

## Command Selection Guide

### When to Use User Commands
- Learning GoMeta patterns
- Understanding module creation
- Learning test strategies
- Creating templates

### When to Use Dev Commands
- Actually developing GoMeta
- Fixing real bugs
- Creating production modules
- Building system features

## Command Execution Flow

1. **Command Reception**
   - User enters command
   - Task Manager receives

2. **Workflow Selection**
   - Task Manager determines type
   - Loads workflow configuration

3. **Agent Orchestration**
   - Agents dispatched in sequence
   - Dependencies respected
   - Parallel execution where possible

4. **Progress Reporting**
   - Reporter tracks each stage
   - Audio summaries generated
   - Logs maintained

5. **Completion**
   - Final report generated
   - Artifacts delivered
   - Metrics recorded

## Command Metrics

### Success Criteria
- All stages complete
- Tests pass
- Coverage achieved
- Documentation complete
- Integration verified

### Performance Metrics
- Execution time
- Agent utilization
- Resource usage
- Success rate

### Quality Metrics
- Code coverage
- Documentation completeness
- Test quality
- Pattern compliance