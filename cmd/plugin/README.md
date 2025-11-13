# cmd/plugin - Plugin Management Commands

## Overview

The `plugin` subdirectory implements the `gometa plugin` command and its subcommands for managing GoMeta plugins.

## Commands

### gometa plugin list
List all installed plugins with version and status

```bash
gometa plugin list
```

### gometa plugin install
Install plugin from URL or local path

```bash
gometa plugin install github.com/user/plugin
gometa plugin install ./local-plugin
```

### gometa plugin enable
Enable a disabled plugin

```bash
gometa plugin enable plugin-name
```

### gometa plugin disable
Disable an active plugin

```bash
gometa plugin disable plugin-name
```

## Implementation

See `plugin.go` for command implementations using the `pkg/plugin` package.

## See Also

- [../../pkg/plugin/](../../pkg/plugin/) - Plugin system
- [../../plugins/](../../plugins/) - Example plugins
