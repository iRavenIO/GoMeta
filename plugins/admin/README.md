# plugins/admin - Admin Panel Plugin

## Overview

The `admin` plugin generates an admin panel interface for managing generated application data.

## Features

- CRUD interfaces for models
- User management
- Dashboard with statistics
- Audit logging

## Configuration

```yaml
# gometa.yaml
plugins:
  admin:
    enabled: true
    path: "/admin"
    auth: true
```

## Usage

```bash
gometa plugin enable admin
gometa compile
```

Generates admin panel at `/admin` route in application.

## See Also

- [../README.md](../README.md) - Plugin system
- [../../PLUGIN_DEVELOPMENT_GUIDE.md](../../PLUGIN_DEVELOPMENT_GUIDE.md) - Plugin development
