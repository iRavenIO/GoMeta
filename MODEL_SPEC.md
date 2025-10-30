
# Model Specification

A model is a Go struct annotated with directives and tags.  
It defines **data**, **behavior**, and **metadata** for the system.

---

## 🧠 Model Components

1. **Directives** — metadata for the entire model
2. **Fields** — database and validation info
3. **Actions** — custom routes or CLI commands
4. **Extensions** — additional behaviors (plugins)

---

### Example

```go
// @model: User
// @table: users
// @policy: default=owner
// @http: base=/api/users
type User struct {
    ID    uint   `db:"id" gorm:"primaryKey" myfw:"label=ID"`
    Name  string `db:"name" validate:"required"`
    Email string `db:"email" validate:"required,email"`
}

// @action Promote
// @route POST /api/users/:id/promote
// @input role:string:required
````

---

## 🧾 Supported Directives

| Directive     | Purpose                  |
| ------------- | ------------------------ |
| `@model`      | Model name               |
| `@table`      | Database table name      |
| `@policy`     | Default access rule      |
| `@http`       | REST base path           |
| `@admin`      | Admin panel label/group  |
| `@extensions` | Plugin-specific metadata |

---

## 🏷️ Field Tags

| Tag        | Description                                               |
| ---------- | --------------------------------------------------------- |
| `db`       | DB column name                                            |
| `myfw`     | Framework-specific metadata (label, relation, type, etc.) |
| `validate` | Validation rules                                          |
| `gorm`     | ORM hints                                                 |

Example:

```go
Name string `db:"name" myfw:"label=Full Name;searchable" validate:"required"`
```text

---

## ⚙️ Generated Outputs

| Type      | Description                             |
| --------- | --------------------------------------- |
| Migration | SQL create table                        |
| HTTP      | Controller, routes, requests, responses |
| Admin     | UI metadata JSON                        |
| CLI       | Commands and handlers                   |

---

## 🧩 Extensions

Example extension block:

```go
// @extensions:
//   search:
//     provider: opensearch
//     fields: [Name, Email]
```text

This tells the plugin system to activate the `search` plugin for this model.
