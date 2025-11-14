# Custom Templates

This directory is for user-provided custom templates that override the built-in templates.

Built-in templates are embedded in the GoMeta binary. Place your custom templates here to override them.

## Template Types

- **Handler Templates**: Override handler generation
- **Service Templates**: Override service generation
- **Repository Templates**: Override repository generation
- **Test Templates**: Override test generation
- **Migration Templates**: Override migration generation

## Usage

Templates should follow Go's text/template syntax and use the .tmpl extension.

Examples:
- handler.go.tmpl
- service.go.tmpl
- repository.go.tmpl
- test.go.tmpl
- migration.go.tmpl

## Template Variables

Templates have access to various data structures provided by the parser module:

- {{ .Name }} - Entity name
- {{ .Fields }} - Entity fields
- {{ .Package }} - Package name
- {{ .Imports }} - Required imports

See documentation for complete template variable reference.
