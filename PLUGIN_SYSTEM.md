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
