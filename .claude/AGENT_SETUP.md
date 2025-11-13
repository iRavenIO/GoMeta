# GoMeta Agent System Setup

## Installation Steps

### 1. Create Directory Structure
```bash
# Create core directories
mkdir -p .claude/agents
mkdir -p .claude/workflows
mkdir -p .claude/templates
mkdir -p ~/reports/gometa/tasks
mkdir -p ~/reports/gometa/daily
mkdir -p ~/reports/gometa/agents
mkdir -p ~/task_manager/logs
mkdir -p ~/task_manager/dashboard
```

### 2. Copy Agent Files
Place each agent configuration in `.claude/agents/`:

• `researcher.md` - Research and analysis agent
• `reporter.md` - Serial report processing agent
• `task-manager.md` - Central orchestration agent
• `architecture-designer.md` - System design agent
• `plugin-developer.md` - Plugin implementation agent
• `test-engineer.md` - Testing and quality agent
• `doc-specialist.md` - Documentation generation agent

### 3. Initialize Task Manager
```bash
# Create initial state file
cat > ~/task_manager/state.json << 'EOF'
{
  "version": "1.0.0",
  "active_tasks": [],
  "completed_tasks": [],
  "agent_registry": {
    "Researcher": {"status": "ready", "last_active": null},
    "Reporter": {"status": "ready", "last_active": null},
    "Task Manager": {"status": "ready", "last_active": null},
    "Architecture Designer": {"status": "ready", "last_active": null},
    "Plugin Developer": {"status": "ready", "last_active": null},
    "Test Engineer": {"status": "ready", "last_active": null},
    "Documentation Specialist": {"status": "ready", "last_active": null}
  },
  "configuration": {
    "default_timeout": "30m",
    "max_parallel_agents": 5,
    "audio_enabled": true,
    "reporting_level": "detailed"
  },
  "performance_metrics": {}
}
EOF

echo "Task Manager state initialized"
```

### 4. Configure Audio (macOS)
```bash
# Test audio output
say "GoMeta Agent System initialized"

# Create audio test script
cat > ~/task_manager/test_audio.sh << 'EOF'
#!/bin/bash
say "Testing GoMeta audio notifications"
echo "Audio test complete"
EOF

chmod +x ~/task_manager/test_audio.sh

# Run test
~/task_manager/test_audio.sh
```

### 5. Create Agent Aliases (Optional)
Add to your shell configuration (`~/.bashrc` or `~/.zshrc`):

```bash
# GoMeta Agent System Aliases
alias gm-research="/researcher"
alias gm-report="/reporter"
alias gm-task="/task-manager"
alias gm-design="/architecture-designer"
alias gm-develop="/plugin-developer"
alias gm-test="/test-engineer"
alias gm-docs="/doc-specialist"

# Quick commands
alias gm-status="/task-manager status"
alias gm-new-feature="/task-manager create feature"
alias gm-fix-bug="/task-manager fix bug"
alias gm-create-plugin="/task-manager create plugin"
```

### 6. Verify Installation
```bash
# Test Researcher
/researcher analyze "How to implement plugin hot reload in GoMeta?"

# Test Reporter
/reporter test "Agent system operational"

# Test Task Manager
/task-manager status

# Check directories
ls -la .claude/agents/
ls -la .claude/workflows/
ls -la ~/task_manager/
```

## Usage Examples

### Creating a New Plugin
```bash
/task-manager create plugin "authentication" --type jwt --priority high

# Or with more details
/task-manager create plugin "payment-processing" \
  --description "Stripe payment integration" \
  --priority medium \
  --deadline "2024-01-25"
```

### Fixing a Bug
```bash
/task-manager fix issue "Module registry circular dependency" --issue-id 123

# Critical bug with immediate attention
/task-manager fix bug \
  --description "Memory leak in plugin loader" \
  --priority critical \
  --assign-immediately
```

### Generating Documentation
```bash
/doc-specialist generate --target plugins/auth --format markdown

# Comprehensive documentation
/task-manager generate documentation \
  --scope all-plugins \
  --include-examples \
  --include-diagrams
```

### Performance Optimization
```bash
/task-manager optimize performance \
  --target "plugin-registry" \
  --metric "load-time" \
  --goal "50% reduction"
```

## Configuration

### Global Configuration
Edit `~/task_manager/config.yaml`:

```yaml
# Agent System Configuration
agents:
  default_timeout: 30m
  max_parallel: 5
  retry_policy:
    max_attempts: 2
    backoff: exponential

reporting:
  level: detailed  # minimal|standard|detailed
  audio_enabled: true
  audio_voice: "Samantha"  # macOS voice
  save_reports: true
  report_format: markdown

research:
  search_depth: comprehensive  # quick|standard|comprehensive
  confidence_threshold: 0.7
  max_search_time: 15m

testing:
  min_coverage: 90
  run_benchmarks: true
  parallel_tests: true

documentation:
  include_examples: true
  generate_diagrams: true
  frontmatter_lines: 64
```

### Project-Specific Configuration
Create `.claude/config.yaml` in your project:

```yaml
# Project-specific agent configuration
project:
  name: "GoMeta"
  type: "framework"
  language: "go"

agents:
  enabled:
    - Researcher
    - Reporter
    - Task Manager
    - Architecture Designer
    - Plugin Developer
    - Test Engineer
    - Documentation Specialist

workflows:
  default: "new_feature"
  auto_research: true
  auto_test: true
  auto_document: true

reporting:
  destination: "./reports"
  frequency: "per_stage"
```

## Troubleshooting

### Agent Not Responding
```bash
# Check agent status
/task-manager agent-status <agent-name>

# Restart agent
/task-manager restart-agent <agent-name>

# Check logs
tail -f ~/task_manager/logs/agent-system.log
```

### Reporter Audio Not Working
```bash
# Check audio system
which say  # Should show /usr/bin/say on macOS

# Test audio
say "Test message"

# Disable audio if needed
echo '{"audio_enabled": false}' > ~/task_manager/audio_config.json
```

### Research Timeouts
```bash
# Check internet connectivity
ping -c 3 google.com

# Increase timeout
/task-manager config set research.timeout 30m

# Use quick research mode
/researcher quick-analyze "topic"
```

### Task Manager State Issues
```bash
# Backup current state
cp ~/task_manager/state.json ~/task_manager/state.backup.json

# Reset state
/task-manager reset --confirm

# Restore from backup
cp ~/task_manager/state.backup.json ~/task_manager/state.json
```

## Advanced Features

### Custom Workflows
Create custom workflow in `.claude/workflows/custom.yaml`:

```yaml
name: custom_workflow
description: "Custom workflow for specific needs"
stages:
  - name: custom_stage
    agent: Researcher
    duration: 1h
    custom_params:
      depth: comprehensive
      focus: security
```

### Agent Extensions
Extend agents with custom behaviors in `.claude/agents/extensions/`:

```markdown
# Extension: Security Researcher

Extends: Researcher
Additional Capabilities:
- Security vulnerability analysis
- OWASP compliance checking
- Dependency vulnerability scanning
```

### Monitoring Dashboard
Access the monitoring dashboard:

```bash
# Start dashboard server (if implemented)
/task-manager dashboard --port 8080

# View in browser
open http://localhost:8080
```

### Batch Processing
Process multiple tasks:

```bash
# Create batch file
cat > tasks.batch << 'EOF'
create plugin "auth" --type jwt
create plugin "cache" --type redis
fix bug "memory leak" --issue-id 124
generate docs --target all
EOF

# Execute batch
/task-manager batch < tasks.batch
```

## Best Practices

1. **Regular State Backups**
   ```bash
   # Add to crontab
   0 */6 * * * cp ~/task_manager/state.json ~/task_manager/backups/state-$(date +%Y%m%d-%H%M%S).json
   ```

2. **Log Rotation**
   ```bash
   # Configure logrotate
   ~/task_manager/logs/*.log {
       daily
       rotate 7
       compress
       delaycompress
       notifempty
   }
   ```

3. **Performance Monitoring**
   ```bash
   # Check agent performance
   /task-manager metrics --period 7d
   ```

4. **Error Recovery**
   ```bash
   # Auto-recovery script
   /task-manager health-check --auto-recover
   ```

## Security Notes

1. **Sensitive Data**: Never include passwords or API keys in agent configurations
2. **File Permissions**: Ensure proper permissions on configuration files
3. **Audit Logging**: All agent actions are logged for audit purposes
4. **Sandboxing**: Agents operate in restricted contexts

## Support

For issues or questions:
1. Check the troubleshooting section
2. Review agent logs in `~/task_manager/logs/`
3. Consult the validation checklist
4. Report issues to the GoMeta team
## Command Integration with Agents

### How to Use Commands with Agent System

All new commands integrate with the agent system automatically.
When you run a command, the Task Manager orchestrates agents to complete the task.

### Command Usage Examples

#### Example 1: Develop JWT Plugin
```bash
/gometa-dev-plugin create jwt-auth \
  --description "JWT authentication plugin" \
  --with-routes \
  --with-commands \
  --priority high
```

**What happens:**
1. Task Manager receives command
2. Researcher analyzes plugin requirements
3. Architecture Designer designs plugin structure
4. Plugin Developer implements
5. Test Engineer adds tests
6. Doc Specialist documents
7. Reporter summarizes progress

#### Example 2: Fix Plugin Loader Bug
```bash
/gometa-dev-bugfix "Plugin loader fails on hot reload" \
  --severity critical \
  --affected-modules plugin
```

**What happens:**
1. Analyzer investigates bug
2. GoMeta Developer implements fix
3. Test Engineer adds regression tests
4. Validation confirms fix
5. Doc Specialist documents fix
6. Reporter provides summary

#### Example 3: Create New Module
```bash
/gometa-dev-module create observability \
  --description "Observability and metrics system" \
  --dependencies config,logger \
  --priority high
```

**What happens:**
1. Architecture Designer plans module
2. GoMeta Developer implements
3. Test Engineer adds tests (>95% coverage)
4. Doc Specialist documents
5. GoMeta Developer registers in runtime
6. Reporter provides summary

### Available Commands

#### For Teaching Users (Updated with Agent Integration)
- `/gometa-module` - Create modules
- `/gometa-test` - Generate tests
- `/gometa-refactor` - Refactor code
- `/gometa-template` - Create templates

#### For GoMeta Development (New)
- `/gometa-dev-feature` - Develop features
- `/gometa-dev-bugfix` - Fix bugs
- `/gometa-dev-module` - Create modules
- `/gometa-dev-plugin` - Create plugins
- `/gometa-dev-system` - System features

### Command Output

Each command produces:
1. **Progress Reports** at each stage
2. **Audio Summary** (if enabled)
3. **Log Files** in `~/reports/gometa/`
4. **Metrics** on code and test coverage
5. **Final Report** with complete summary

### Monitoring Command Progress

View command status:
```bash
/task-manager status
/task-manager list active
/reporter queue status
```

View reports:
```bash
ls ~/reports/gometa/tasks/
ls ~/task_manager/logs/
```

### Troubleshooting Commands

If command fails:
1. Check task status: `/task-manager status`
2. Review logs: `cat ~/task_manager/logs/current.log`
3. Check reports: `ls ~/reports/gometa/`
4. See AGENT_COMMAND_INTEGRATION.md for details
