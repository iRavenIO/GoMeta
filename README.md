# GoMeta — A Modular, Extensible Codegen Framework for Go

GoMeta is a **self-generating Golang framework** designed to build complete, production-ready applications from simple model definitions.  
It allows both humans and AI systems to create, extend, and maintain Go-based projects without deep knowledge of the internal framework.

The framework automatically generates:
- Database migrations
- RESTful APIs (with routing, request/response structs, and validation)
- CLI commands
- Admin dashboards
- Policy & authorization layers
- Documentation and metadata

Everything starts from a **simple model struct** — GoMeta parses the model, extracts metadata, and generates all necessary components automatically.

---

## 🧩 Key Concepts

- **Declarative Models** — define your data, rules, and behavior in one struct.
- **Automatic Code Generation** — GoMeta creates CRUD, policies, and admin panels.
- **Modular Architecture** — every feature (parser, generator, builder, etc.) is a separate module.
- **Plugin System** — add new behavior without touching the core.
- **AI-Friendly** — all metadata and project structures are readable and editable by AI systems.
- **Extensible Templates** — inject or override templates dynamically based on metadata or tags.

---

## ⚙️ Quick Example

```go
// app/user/model.go
package user

// @model: User
// @table: users
// @http: base=/api/users
type User struct {
    ID    uint   `db:"id" gorm:"primaryKey" myfw:"label=ID"`
    Name  string `db:"name" myfw:"label=Full Name" validate:"required"`
    Email string `db:"email" myfw:"unique;label=Email" validate:"required,email"`
}
````

Running:

```bash
gmeta generate
```

Produces:

* `/generated/http/controller_user.go`
* `/generated/http/routes.go`
* `/database/migrations/20251028_create_users_table.sql`
* `/generated/admin/user_admin.json`

---

## 🏗️ Project Goals

* Build a **self-contained meta-framework** for Go code generation.
* Support **HTTP, CLI, AI**, and future runtime environments.
* Keep generated code human-readable and editable.
* Provide a **clear internal API** for AI-based extensions and plugins.

---

## 📚 Documentation

* [ARCHITECTURE.md](./ARCHITECTURE.md)
* [MODULES.md](./MODULES.md)
* [MODEL_SPEC.md](./MODEL_SPEC.md)
* [PLUGIN_SYSTEM.md](./PLUGIN_SYSTEM.md)
* [ROADMAP.md](./ROADMAP.md)

---

## 🔖 License

MIT © 2025 Kousha Ghodsizad


---

## 🏗️ `ARCHITECTURE.md`

```markdown
# Architecture Overview

GoMeta follows a **modular, layered architecture** built around the concept of **data-driven code generation**.

## 🔲 Layers


User (Model Definition)
↓
Parser → Metadata → Generator → Builder → Runner
↑               ↓
Plugins ← Template Engine ← Rules

````

---

## 🧱 Core Components

### 1. **Core Runtime**
The runtime controls the full lifecycle:
- Module registration and initialization
- Context propagation
- Build pipeline (parse → generate → build → run)
- Error handling and logging

```go
type Module interface {
    Name() string
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}
````

---

### 2. **Context**

Shared data layer between all modules.

```go
type Context struct {
    Data   map[string]interface{}
    Config Config
    Logger *log.Logger
}
```

Every module reads/writes shared data through this context:

```go
ctx.Set("models", models)
ctx.Get("templates")
```

---

### 3. **Modules**

Each part of the build process is a module:

| Module    | Responsibility                               |
| --------- | -------------------------------------------- |
| parser    | Reads models, comments, tags                 |
| generator | Builds files using templates                 |
| builder   | Compiles final project                       |
| runner    | Runs generated project                       |
| policy    | Handles authorization rules                  |
| admin     | Generates admin dashboard                    |
| cli       | Handles command registration                 |
| template  | Provides template engine and injection rules |

---

### 4. **Plugins**

Modules are static; plugins are dynamic extensions.
Plugins can:

* Register new templates
* Modify metadata
* Add build stages
* Extend CLI or admin behavior

---

## 🧩 Data Flow

1. **Parser** reads models and builds metadata (JSON).
2. **Template Engine** processes metadata and applies rules.
3. **Generator** creates files based on templates.
4. **Builder** compiles the generated Go code.
5. **Runner** executes or serves the final app.

---

## 🧠 AI Integration

* All metadata is stored in JSON/YAML under `/generated/meta/`
* Each stage can serialize its internal state
* AI systems can modify, extend, or regenerate modules without touching source

---

## 🧰 Example Directory Structure

```
gometa/
├── core/
│   ├── context.go
│   ├── registry.go
│   ├── runtime.go
│   └── config.go
├── modules/
│   ├── parser/
│   ├── generator/
│   ├── builder/
│   ├── admin/
│   └── cli/
├── plugins/
│   ├── search/
│   └── analytics/
└── templates/
    ├── http/
    ├── cli/
    └── admin/
```


