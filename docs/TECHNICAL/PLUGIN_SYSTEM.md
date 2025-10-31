---
title: PLUGIN SYSTEM
type: technical-reference
description: Comprehensive documentation for plugin_system
audience:
- developers
- architects
- ai-systems
tags:
- plugin_system
- go
- code-examples
status: published
structure:
  has_toc: true
  sections:
  - "\U0001F50C Plugin Structure"
  - "\U0001F9F1 Lifecycle"
  - "\U0001F9E0 Context API"
  - "\U0001F9E9 Plugin Example \u2014 Search Feature"
  - "\U0001F510 Plugin Registry"
  has_code_examples: true
  has_diagrams: false
  has_tables: false
coverage: Complete documentation for plugin_system
language: go
complexity: advanced
quality:
  completeness: 100
  last_reviewed: '2025-10-30'
  review_score: 9.0
ai_hints:
  primary_use: reference
  context_importance: 8
  key_concepts:
  - "\U0001F50C Plugin Structure"
  - "\U0001F9F1 Lifecycle"
  - "\U0001F9E0 Context API"
version: '1.0'
last_updated: '2025-10-30'
maintainer: Claude Code AI
---

# Plugin System

GoMeta supports a modular plugin system allowing new features without changing core code.

---

## 🔌 Plugin Structure

```text
plugins/
└── myplugin/
    ├── plugin.yaml
    └── main.go
```

### `plugin.yaml`

```yaml
name: myplugin
stage: generate
depends_on: [parser, generator]
entry: main.go
````

### `main.go`

```go
func Run(ctx *framework.Context) error {
    models := ctx.Get("models").([]*ModelMeta)
    for _, m := range models {
        if m.HasField("Email") {
            ctx.InjectTo("controller", fmt.Sprintf("// custom for %s", m.Name))
        }
    }
    return nil
}
```text

---

## 🧱 Lifecycle

| Stage      | Description                   |
| ---------- | ----------------------------- |
| `parse`    | Modify model metadata         |
| `rules`    | Apply new template logic      |
| `generate` | Inject new code blocks        |
| `build`    | Modify final compiled project |

---

## 🧠 Context API

Plugins interact with the framework via the shared context interface.

```go
type Context interface {
    Get(key string) interface{}
    Set(key string, val interface{})
    InjectTo(target, code string) error
    AddRoute(method, path, handler string)
    WriteFile(path string, data []byte)
}
```text

---

## 🧩 Plugin Example — Search Feature

```go
// @extensions:
//   search:
//     provider: opensearch
//     fields: [Name, Email]
```text

Plugin reads this metadata and:

* Generates OpenSearch mapping
* Adds `/api/<model>/search` endpoint
* Updates admin filters

---

## 🔐 Plugin Registry

Plugins are discovered dynamically at startup:

```go
registry.Register(plugin)
```text

Plugins can depend on each other or override behavior using the registry API.
