# plugins/migration - Migration Plugin

## Overview

The `migration` plugin extends database migration capabilities with advanced features like rollbacks, seeds, and migration validation.

## Features

- Migration rollback support
- Database seeding
- Migration validation
- Multi-database support
- Migration history tracking

## Configuration

```yaml
# gometa.yaml
plugins:
  migration:
    enabled: true
    auto_migrate: false
    seed_data: true
```

## Usage

```bash
gometa plugin enable migration
gometa compile

# Generated migration commands
./bin/myapp migrate up
./bin/myapp migrate down
./bin/myapp migrate seed
```

## See Also

- [../../modules/migration/](../../modules/migration/) - Core migration module
- [../README.md](../README.md) - Plugin system
