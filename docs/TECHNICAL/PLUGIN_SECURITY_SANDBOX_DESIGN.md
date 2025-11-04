---
title: "Plugin Security Sandbox Design"
type: "Reference"
description: "This document outlines the comprehensive security sandbox implementation for the GoMeta plugin system. The sandbox ensures plugins cannot harm the hos"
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

# Plugin Security Sandbox Design

## Overview

This document outlines the comprehensive security sandbox implementation for the GoMeta plugin system. The sandbox ensures plugins cannot harm the host system or other plugins through multiple layers of isolation and resource control.

## Architecture

### Security Layers

```
┌─────────────────────────────────────────┐
│         Host GoMeta Process             │
├─────────────────────────────────────────┤
│       Security Sandbox Manager          │
├─────────────────────────────────────────┤
│   Process Isolation | Resource Limits   │
│   Syscall Filter   | Network Isolation  │
├─────────────────────────────────────────┤
│         Plugin Process Space            │
│  ┌────────────┐  ┌────────────┐       │
│  │  Plugin A  │  │  Plugin B  │  ...   │
│  └────────────┘  └────────────┘       │
└─────────────────────────────────────────┘
```

## Implementation Components

### 1. Process Isolation

**Goal**: Run each plugin in an isolated process with restricted privileges.

**Implementation**:
```go
type ProcessIsolator struct {
    // Use OS-specific isolation mechanisms
    useSandbox    bool              // Enable OS sandboxing
    useNamespaces bool              // Linux namespaces
    uid           int               // Run as specific user
    gid           int               // Run as specific group
    chrootDir     string           // Chroot jail directory
    capabilities  []string         // Linux capabilities
}
```

**Platform-specific approaches**:
- **Linux**: Use namespaces (PID, NET, MNT, UTS, IPC), seccomp, capabilities
- **macOS**: Use sandbox_init() with custom profiles
- **Windows**: Use job objects and restricted tokens

### 2. Syscall Filtering

**Goal**: Restrict system calls available to plugins.

**Implementation**:
```go
type SyscallFilter struct {
    mode      FilterMode          // ALLOW or DENY list
    allowed   []string           // Allowed syscalls
    denied    []string           // Denied syscalls
    action    ViolationAction    // KILL, TRAP, or LOG
    audit     bool              // Enable audit mode
}
```

**Default Denied Syscalls**:
- Process management: fork, exec, clone
- Network: socket, connect, bind (unless allowed)
- Filesystem: mount, umount, chroot
- Kernel: kexec_load, reboot, syslog
- Module loading: init_module, delete_module

### 3. Resource Limits

**Goal**: Enforce hard limits on CPU, memory, and I/O resources.

**Implementation**:
```go
type ResourceLimiter struct {
    // CPU Limits
    cpuQuota      int64           // CPU time in microseconds per period
    cpuPeriod     int64           // CPU period in microseconds
    cpuShares     int             // CPU shares (relative weight)

    // Memory Limits
    memoryLimit   int64           // Maximum memory in bytes
    memorySwap    int64           // Maximum swap in bytes
    oomKillDisable bool           // Disable OOM killer

    // I/O Limits
    diskReadBPS   int64           // Disk read bytes per second
    diskWriteBPS  int64           // Disk write bytes per second
    diskReadIOPS  int64           // Disk read I/O per second
    diskWriteIOPS int64           // Disk write I/O per second

    // Process Limits
    maxProcesses  int             // Maximum number of processes
    maxOpenFiles  int             // Maximum open file descriptors
    maxThreads    int             // Maximum threads

    // Network Limits
    netInBPS      int64           // Network ingress bytes per second
    netOutBPS     int64           // Network egress bytes per second
}
```

**Enforcement Methods**:
- **Linux**: cgroups v2 preferred, fallback to rlimits
- **macOS**: setrlimit, sandbox profiles
- **Windows**: Job objects with limits

### 4. Network Isolation

**Goal**: Control and monitor network access.

**Implementation**:
```go
type NetworkIsolator struct {
    enabled       bool            // Allow network access
    mode          NetworkMode     // NONE, RESTRICTED, FULL
    namespace     string          // Network namespace (Linux)

    // Firewall rules
    ingressRules  []FirewallRule
    egressRules   []FirewallRule

    // DNS control
    dnsServers    []string        // Allowed DNS servers
    dnsFiltering  bool            // Enable DNS filtering

    // Traffic monitoring
    monitor       *TrafficMonitor
    rateLimit     *RateLimiter
}
```

### 5. Filesystem Sandbox

**Goal**: Restrict filesystem access with fine-grained permissions.

**Enhanced Implementation**:
```go
type FilesystemSandbox struct {
    // Mount isolation
    privateMount  bool            // Private mount namespace
    readOnlyRoot  bool            // Mount root as read-only

    // Path permissions with bind mounts
    mounts        []MountPoint    // Bind mount configurations

    // Temporary directories
    tempDir       string          // Private temp directory
    workDir       string          // Plugin working directory

    // File operations audit
    auditWrites   bool            // Audit all write operations
    auditReads    bool            // Audit sensitive reads

    // Quota enforcement
    maxFileSize   int64           // Maximum file size
    maxDiskUsage  int64           // Maximum disk usage
}
```

### 6. Secure Plugin Wrapper

**Goal**: Wrap plugin execution with security controls.

**Implementation**:
```go
type SecurePluginWrapper struct {
    plugin        *Plugin
    sandbox       *SecuritySandbox
    isolator      *ProcessIsolator
    limiter       *ResourceLimiter
    filter        *SyscallFilter
    network       *NetworkIsolator
    filesystem    *FilesystemSandbox

    // Execution control
    timeout       time.Duration
    killOnViolation bool

    // Monitoring
    monitor       *SecurityMonitor
    metrics       *SecurityMetrics
}

func (w *SecurePluginWrapper) Execute(ctx context.Context) error {
    // 1. Setup isolation
    if err := w.setupIsolation(); err != nil {
        return fmt.Errorf("isolation setup failed: %w", err)
    }

    // 2. Apply resource limits
    if err := w.applyResourceLimits(); err != nil {
        return fmt.Errorf("resource limits failed: %w", err)
    }

    // 3. Configure syscall filter
    if err := w.applySyscallFilter(); err != nil {
        return fmt.Errorf("syscall filter failed: %w", err)
    }

    // 4. Setup network isolation
    if err := w.setupNetworkIsolation(); err != nil {
        return fmt.Errorf("network isolation failed: %w", err)
    }

    // 5. Prepare filesystem sandbox
    if err := w.prepareFilesystem(); err != nil {
        return fmt.Errorf("filesystem sandbox failed: %w", err)
    }

    // 6. Start monitoring
    w.monitor.Start()
    defer w.monitor.Stop()

    // 7. Execute plugin with timeout
    execCtx, cancel := context.WithTimeout(ctx, w.timeout)
    defer cancel()

    return w.plugin.Run(execCtx)
}
```

## Security Policies

### Default Policy (Restrictive)

```yaml
security:
  process_isolation:
    enabled: true
    use_namespaces: true
    drop_privileges: true

  resource_limits:
    cpu_percent: 25        # 25% of one CPU core
    memory_mb: 128         # 128MB RAM
    disk_io_mbps: 10      # 10MB/s disk I/O
    max_processes: 10      # 10 processes max
    max_open_files: 100    # 100 file descriptors

  syscall_filter:
    mode: deny
    denied:
      - fork
      - exec
      - mount
      - socket

  network:
    enabled: false

  filesystem:
    read_only_root: true
    allowed_paths:
      - path: /tmp/plugin-XXX
        writable: true
      - path: ./plugins/XXX/data
        writable: true
```

### Capability Levels

1. **Minimal** - Read-only access, no network, basic computation
2. **Standard** - Limited write access, restricted network, standard resources
3. **Extended** - Broader access, full network, increased resources
4. **Trusted** - Near-full access with audit logging

## Monitoring & Enforcement

### Violation Handling

```go
type ViolationHandler struct {
    action        ViolationAction
    threshold     int              // Number of violations before action
    window        time.Duration    // Time window for threshold

    handlers      map[ViolationType]func(*Violation) error
}

type ViolationAction int

const (
    ActionLog ViolationAction = iota
    ActionBlock              // Block the operation
    ActionKill              // Kill the plugin
    ActionQuarantine        // Quarantine the plugin
)
```

### Security Metrics

```go
type SecurityMetrics struct {
    // Resource usage
    CPUUsage      float64
    MemoryUsage   int64
    DiskIOBytes   int64
    NetworkBytes  int64

    // Violations
    TotalViolations   int
    ViolationsByType  map[string]int

    // Audit events
    AuditEvents       int
    SyscallsDenied    int
    NetworkBlocked    int
    FilesystemDenied  int
}
```

## Platform-Specific Implementation

### Linux Implementation

```go
// Use cgroups v2 for resource control
func applyLinuxResourceLimits(pid int, limits *ResourceLimiter) error {
    // Create cgroup
    cgroupPath := fmt.Sprintf("/sys/fs/cgroup/gometa/plugin-%d", pid)

    // Set CPU limits
    writeCgroupFile(cgroupPath, "cpu.max", fmt.Sprintf("%d %d",
        limits.cpuQuota, limits.cpuPeriod))

    // Set memory limits
    writeCgroupFile(cgroupPath, "memory.max", fmt.Sprintf("%d",
        limits.memoryLimit))

    // Add process to cgroup
    writeCgroupFile(cgroupPath, "cgroup.procs", fmt.Sprintf("%d", pid))

    return nil
}

// Use seccomp for syscall filtering
func applyLinuxSyscallFilter(filter *SyscallFilter) error {
    // Build seccomp filter
    prog := seccomp.NewFilter(seccomp.ActAllow)

    for _, syscall := range filter.denied {
        prog.AddRule(syscall, seccomp.ActKill)
    }

    return prog.Load()
}
```

### macOS Implementation

```go
// Use sandbox_init for process isolation
func applyMacOSSandbox(profile string) error {
    cProfile := C.CString(profile)
    defer C.free(unsafe.Pointer(cProfile))

    ret := C.sandbox_init(cProfile, 0, nil)
    if ret != 0 {
        return fmt.Errorf("sandbox_init failed: %d", ret)
    }

    return nil
}

// Use setrlimit for resource limits
func applyMacOSResourceLimits(limits *ResourceLimiter) error {
    // Set memory limit
    rlim := syscall.Rlimit{
        Cur: uint64(limits.memoryLimit),
        Max: uint64(limits.memoryLimit),
    }
    syscall.Setrlimit(syscall.RLIMIT_AS, &rlim)

    // Set file descriptor limit
    rlim = syscall.Rlimit{
        Cur: uint64(limits.maxOpenFiles),
        Max: uint64(limits.maxOpenFiles),
    }
    syscall.Setrlimit(syscall.RLIMIT_NOFILE, &rlim)

    return nil
}
```

## Testing Strategy

### Security Test Suite

```go
func TestSecuritySandbox(t *testing.T) {
    tests := []struct {
        name     string
        action   func() error
        shouldFail bool
    }{
        {
            name: "excessive_memory_allocation",
            action: func() error {
                // Try to allocate 1GB
                _ = make([]byte, 1<<30)
                return nil
            },
            shouldFail: true,
        },
        {
            name: "forbidden_syscall",
            action: func() error {
                // Try to fork
                syscall.Fork()
                return nil
            },
            shouldFail: true,
        },
        {
            name: "network_access_denied",
            action: func() error {
                // Try to connect
                _, err := net.Dial("tcp", "example.com:80")
                return err
            },
            shouldFail: true,
        },
        {
            name: "filesystem_escape_attempt",
            action: func() error {
                // Try to access /etc/passwd
                _, err := os.Open("/etc/passwd")
                return err
            },
            shouldFail: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            sandbox := NewSecuritySandbox(DefaultSecurityPolicy())
            wrapper := NewSecurePluginWrapper(testPlugin, sandbox)

            err := wrapper.TestAction(tt.action)

            if tt.shouldFail && err == nil {
                t.Errorf("expected security violation, got none")
            }
            if !tt.shouldFail && err != nil {
                t.Errorf("unexpected error: %v", err)
            }
        })
    }
}
```

## Security Audit Log Format

```json
{
  "timestamp": "2025-11-01T00:00:00Z",
  "plugin_id": "example-plugin",
  "event_type": "syscall_denied",
  "details": {
    "syscall": "fork",
    "pid": 12345,
    "action": "kill"
  },
  "stack_trace": "...",
  "context": {
    "cpu_usage": 15.2,
    "memory_mb": 45,
    "uptime_seconds": 120
  }
}
```

## Performance Considerations

1. **Monitoring Overhead**: Keep monitoring lightweight (~1-2% CPU)
2. **Cgroup Operations**: Cache cgroup handles to avoid syscall overhead
3. **Audit Logging**: Use ring buffer for high-frequency events
4. **Resource Checks**: Sample-based checking for non-critical metrics

## Migration Plan

1. **Phase 1**: Add process isolation wrapper (backward compatible)
2. **Phase 2**: Implement resource limits with cgroups/rlimits
3. **Phase 3**: Add syscall filtering (opt-in initially)
4. **Phase 4**: Full network isolation support
5. **Phase 5**: Make strict sandbox default for new plugins

## Security Recommendations

1. Always run plugins with minimal required permissions
2. Use capability-based access control
3. Regular security audits of plugin permissions
4. Monitor for unusual resource usage patterns
5. Implement rate limiting for all plugin operations
6. Use separate user accounts for plugin execution
7. Enable audit logging for production deployments

## Compliance & Standards

- Follow OWASP Plugin Security Guidelines
- Implement CIS Docker Benchmark where applicable
- Support SELinux/AppArmor policies on Linux
- Compatible with PCI DSS requirements for isolation

---

Generated with Claude Code
Co-Authored-By: Claude <noreply@anthropic.com>
