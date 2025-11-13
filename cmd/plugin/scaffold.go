package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/kousha/gometa/internal/logger"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// newScaffoldCommand creates the plugin scaffold command
func newScaffoldCommand() *cobra.Command {
	var (
		author      string
		description string
		license     string
		repository  string
		packages    []string
		commands    []string
		withExample bool
	)

	cmd := &cobra.Command{
		Use:   "scaffold <plugin-name>",
		Short: "Create a new plugin with boilerplate code",
		Long: `Create a new GoMeta plugin with the standard directory structure,
manifest file, and boilerplate code to get started quickly.

Example:
  gometa plugin scaffold my-plugin
  gometa plugin scaffold payment --author="John Doe" --packages="payment,checkout"
  gometa plugin scaffold cache --with-example`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pluginName := args[0]

			// Validate plugin name
			if err := validatePluginName(pluginName); err != nil {
				return err
			}

			logger := logger.New(logger.Config{Level: viper.GetString("log.level")})

			// Create scaffold options
			opts := ScaffoldOptions{
				Name:        pluginName,
				Author:      author,
				Description: description,
				License:     license,
				Repository:  repository,
				Packages:    packages,
				Commands:    commands,
				WithExample: withExample,
			}

			// Create the plugin scaffold
			scaffolder := NewPluginScaffolder(logger)
			if err := scaffolder.Scaffold(opts); err != nil {
				return fmt.Errorf("failed to scaffold plugin: %w", err)
			}

			// Display success message and next steps
			fmt.Printf("\n✅ Plugin '%s' scaffolded successfully!\n\n", pluginName)
			fmt.Println("Directory structure created:")
			fmt.Printf("  %s/\n", pluginName)
			fmt.Printf("  ├── gometa.plugin.yaml\n")
			fmt.Printf("  ├── plugin.go\n")
			fmt.Printf("  ├── config/\n")
			fmt.Printf("  │   └── default.yaml\n")
			fmt.Printf("  ├── pkg/\n")
			for _, pkg := range packages {
				fmt.Printf("  │   └── %s/\n", pkg)
			}
			fmt.Printf("  ├── templates/\n")
			fmt.Printf("  ├── commands/\n")
			fmt.Printf("  ├── routes/\n")
			fmt.Printf("  └── README.md\n")

			fmt.Println("\nNext steps:")
			fmt.Printf("1. cd %s\n", pluginName)
			fmt.Println("2. Implement your plugin logic in plugin.go")
			fmt.Println("3. Add any templates to templates/")
			fmt.Println("4. Test locally: gometa get file://$(pwd)")
			fmt.Println("5. Push to repository and share!")

			return nil
		},
	}

	// Flags
	cmd.Flags().StringVar(&author, "author", "", "Plugin author name")
	cmd.Flags().StringVar(&description, "description", "", "Plugin description")
	cmd.Flags().StringVar(&license, "license", "MIT", "Plugin license")
	cmd.Flags().StringVar(&repository, "repository", "", "Plugin repository URL")
	cmd.Flags().StringSliceVar(&packages, "packages", []string{}, "Package names to export")
	cmd.Flags().StringSliceVar(&commands, "commands", []string{}, "Command names to provide")
	cmd.Flags().BoolVar(&withExample, "with-example", false, "Include example code")

	return cmd
}

// ScaffoldOptions contains options for scaffolding a plugin
type ScaffoldOptions struct {
	Name        string
	Author      string
	Description string
	License     string
	Repository  string
	Packages    []string
	Commands    []string
	WithExample bool
}

// PluginScaffolder creates plugin scaffolds
type PluginScaffolder struct {
	logger logger.Logger
}

// NewPluginScaffolder creates a new plugin scaffolder
func NewPluginScaffolder(logger logger.Logger) *PluginScaffolder {
	return &PluginScaffolder{logger: logger}
}

// Scaffold creates a new plugin scaffold
func (s *PluginScaffolder) Scaffold(opts ScaffoldOptions) error {
	// Set defaults
	if opts.Author == "" {
		opts.Author = "Your Name"
	}
	if opts.Description == "" {
		opts.Description = fmt.Sprintf("%s plugin for GoMeta", strings.Title(opts.Name))
	}
	if opts.License == "" {
		opts.License = "MIT"
	}
	if opts.Repository == "" {
		opts.Repository = fmt.Sprintf("github.com/yourusername/%s", opts.Name)
	}
	if len(opts.Packages) == 0 {
		opts.Packages = []string{opts.Name}
	}

	// Create plugin directory
	if err := os.MkdirAll(opts.Name, 0755); err != nil {
		return fmt.Errorf("failed to create plugin directory: %w", err)
	}

	// Create subdirectories
	dirs := []string{"config", "pkg", "templates", "commands", "routes", "migrations"}
	for _, dir := range dirs {
		path := filepath.Join(opts.Name, dir)
		if err := os.MkdirAll(path, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Create package directories
	for _, pkg := range opts.Packages {
		path := filepath.Join(opts.Name, "pkg", pkg)
		if err := os.MkdirAll(path, 0755); err != nil {
			return fmt.Errorf("failed to create package directory %s: %w", pkg, err)
		}
	}

	// Generate files
	if err := s.generateManifest(opts); err != nil {
		return err
	}
	if err := s.generatePluginGo(opts); err != nil {
		return err
	}
	if err := s.generateConfig(opts); err != nil {
		return err
	}
	if err := s.generateReadme(opts); err != nil {
		return err
	}

	if opts.WithExample {
		if err := s.generateExampleCode(opts); err != nil {
			return err
		}
	}

	return nil
}

// generateManifest creates the gometa.plugin.yaml file
func (s *PluginScaffolder) generateManifest(opts ScaffoldOptions) error {
	manifest := map[string]interface{}{
		"name":        opts.Name,
		"version":     "1.0.0",
		"description": opts.Description,
		"author":      opts.Author,
		"repository":  opts.Repository,
		"license":     opts.License,
		"compatibility": map[string]string{
			"gometa": ">=2.0.0 <3.0.0",
			"go":     ">=1.21",
		},
		"provides": map[string]interface{}{
			"packages": s.buildPackageExports(opts),
			"commands": s.buildCommandExports(opts),
			"templates": []string{"*.tmpl"},
		},
		"config": map[string]interface{}{
			"file":     "config/default.yaml",
			"required": []string{},
			"optional": []string{"enabled"},
		},
		"hooks": map[string]interface{}{
			"post_install": []map[string]string{
				{"message": fmt.Sprintf("%s plugin installed!", strings.Title(opts.Name))},
				{"run": "go mod tidy"},
			},
		},
	}

	data, err := yaml.Marshal(manifest)
	if err != nil {
		return fmt.Errorf("failed to marshal manifest: %w", err)
	}

	path := filepath.Join(opts.Name, "gometa.plugin.yaml")
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write manifest: %w", err)
	}

	return nil
}

// generatePluginGo creates the plugin.go file
func (s *PluginScaffolder) generatePluginGo(opts ScaffoldOptions) error {
	tmpl := `package {{ .Name }}

import (
	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/context"
	"github.com/kousha/gometa/internal/logging"
	"github.com/kousha/gometa/pkg/plugin"
	"github.com/spf13/cobra"
)

// {{ .StructName }}Plugin implements the {{ .Name }} plugin
type {{ .StructName }}Plugin struct {
	*core.BaseModule
	manifest *plugin.Manifest
	logger   logger.Logger
}

// New creates a new {{ .Name }} plugin instance
func New(logger logger.Logger) plugin.Plugin {
	manifest := &plugin.Manifest{
		Name:        "{{ .Name }}",
		Version:     "1.0.0",
		Description: "{{ .Description }}",
		Author:      "{{ .Author }}",
		Repository:  "{{ .Repository }}",
		License:     "{{ .License }}",
		Type:        plugin.TypeExternal,
	}

	return &{{ .StructName }}Plugin{
		BaseModule: core.NewBaseModule("{{ .Name }}").
			WithPriority(core.PriorityNormal),
		manifest: manifest,
		logger:   logger,
	}
}

// Plugin interface implementation

func (p *{{ .StructName }}Plugin) Manifest() *plugin.Manifest {
	return p.manifest
}

func (p *{{ .StructName }}Plugin) Type() plugin.Type {
	return plugin.TypeExternal
}

func (p *{{ .StructName }}Plugin) Status() plugin.Status {
	return plugin.StatusInstalled
}

func (p *{{ .StructName }}Plugin) Install(projectPath string) error {
	p.logger.Info("Installing {{ .Name }} plugin")
	// Add installation logic here
	return nil
}

func (p *{{ .StructName }}Plugin) Uninstall(projectPath string) error {
	p.logger.Info("Uninstalling {{ .Name }} plugin")
	// Add uninstallation logic here
	return nil
}

func (p *{{ .StructName }}Plugin) Update() error {
	p.logger.Info("Updating {{ .Name }} plugin")
	// Add update logic here
	return nil
}

func (p *{{ .StructName }}Plugin) GetCommands() []*cobra.Command {
	{{- if .Commands }}
	return []*cobra.Command{
		{{- range .Commands }}
		// p.make{{ . }}Command(),
		{{- end }}
	}
	{{- else }}
	return []*cobra.Command{}
	{{- end }}
}

func (p *{{ .StructName }}Plugin) GetRoutes() []plugin.RouteRegistrar {
	return []plugin.RouteRegistrar{}
}

func (p *{{ .StructName }}Plugin) GetPackages() []plugin.PackageExport {
	return p.manifest.Provides.Packages
}

func (p *{{ .StructName }}Plugin) GetTemplates() []string {
	return p.manifest.Provides.Templates
}

func (p *{{ .StructName }}Plugin) GetMigrations() []string {
	return []string{}
}

func (p *{{ .StructName }}Plugin) Validate() error {
	// Add validation logic here
	return nil
}

func (p *{{ .StructName }}Plugin) Process(ctx *context.Context) error {
	p.logger.Debug("Processing {{ .Name }} plugin")
	// Add processing logic here
	return nil
}
`

	t, err := template.New("plugin").Parse(tmpl)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	file, err := os.Create(filepath.Join(opts.Name, "plugin.go"))
	if err != nil {
		return fmt.Errorf("failed to create plugin.go: %w", err)
	}
	defer file.Close()

	data := map[string]interface{}{
		"Name":        opts.Name,
		"StructName":  strings.Title(strings.ReplaceAll(opts.Name, "-", "")),
		"Description": opts.Description,
		"Author":      opts.Author,
		"Repository":  opts.Repository,
		"License":     opts.License,
		"Commands":    opts.Commands,
	}

	if err := t.Execute(file, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

// generateConfig creates the default configuration file
func (s *PluginScaffolder) generateConfig(opts ScaffoldOptions) error {
	config := fmt.Sprintf(`# %s Plugin Configuration

# Enable or disable the plugin
enabled: true

# Add your plugin-specific configuration here
# example_setting: "value"
`, strings.Title(opts.Name))

	path := filepath.Join(opts.Name, "config", "default.yaml")
	if err := os.WriteFile(path, []byte(config), 0644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// generateReadme creates the README.md file
func (s *PluginScaffolder) generateReadme(opts ScaffoldOptions) error {
	readme := fmt.Sprintf(`# %s Plugin

%s

## Installation

### Install from repository
~~~bash
gometa get %s
~~~

### Install from local directory
~~~bash
gometa get file://$(pwd)
~~~

## Features

- Feature 1
- Feature 2
- Feature 3

## Configuration

The plugin can be configured in ` + "`app/config/%s.yaml`" + `:

~~~yaml
enabled: true
# Add configuration options here
~~~

## Usage

### Commands

%s

### Packages

%s

## Development

### Building

~~~bash
go build -o bin/%s
~~~

### Testing

~~~bash
go test ./...
~~~

## License

%s

## Author

%s
`,
		strings.Title(opts.Name),
		opts.Description,
		opts.Repository,
		opts.Name,
		s.formatCommands(opts),
		s.formatPackages(opts),
		opts.Name,
		opts.License,
		opts.Author,
	)

	path := filepath.Join(opts.Name, "README.md")
	if err := os.WriteFile(path, []byte(readme), 0644); err != nil {
		return fmt.Errorf("failed to write README: %w", err)
	}

	return nil
}

// generateExampleCode creates example code if requested
func (s *PluginScaffolder) generateExampleCode(opts ScaffoldOptions) error {
	// Create example package code
	for _, pkg := range opts.Packages {
		code := fmt.Sprintf(`package %s

// Example function
func Hello() string {
	return "Hello from %s plugin!"
}
`, pkg, opts.Name)

		path := filepath.Join(opts.Name, "pkg", pkg, pkg+".go")
		if err := os.WriteFile(path, []byte(code), 0644); err != nil {
			return fmt.Errorf("failed to write example code: %w", err)
		}
	}

	// Create example template
	tmpl := `{{/* Generated by {{ .Plugin }} plugin */}}
package {{ .Package }}

// Example template content
type {{ .Name }}Example struct {
	// Add fields here
}
`

	path := filepath.Join(opts.Name, "templates", "example.tmpl")
	if err := os.WriteFile(path, []byte(tmpl), 0644); err != nil {
		return fmt.Errorf("failed to write example template: %w", err)
	}

	return nil
}

// Helper functions

func validatePluginName(name string) error {
	if name == "" {
		return fmt.Errorf("plugin name cannot be empty")
	}
	if strings.Contains(name, " ") {
		return fmt.Errorf("plugin name cannot contain spaces")
	}
	if strings.Contains(name, "/") {
		return fmt.Errorf("plugin name cannot contain slashes")
	}
	return nil
}

func (s *PluginScaffolder) buildPackageExports(opts ScaffoldOptions) []map[string]string {
	exports := make([]map[string]string, 0, len(opts.Packages))
	for _, pkg := range opts.Packages {
		exports = append(exports, map[string]string{
			"name": pkg,
			"path": "pkg/" + pkg,
		})
	}
	return exports
}

func (s *PluginScaffolder) buildCommandExports(opts ScaffoldOptions) []map[string]string {
	exports := make([]map[string]string, 0, len(opts.Commands))
	for _, cmd := range opts.Commands {
		exports = append(exports, map[string]string{
			"name":        cmd,
			"description": fmt.Sprintf("%s command", cmd),
		})
	}
	return exports
}

func (s *PluginScaffolder) formatCommands(opts ScaffoldOptions) string {
	if len(opts.Commands) == 0 {
		return "No commands provided by this plugin."
	}

	var lines []string
	for _, cmd := range opts.Commands {
		lines = append(lines, fmt.Sprintf("- `gometa %s` - %s command", cmd, cmd))
	}
	return strings.Join(lines, "\n")
}

func (s *PluginScaffolder) formatPackages(opts ScaffoldOptions) string {
	if len(opts.Packages) == 0 {
		return "No packages exported by this plugin."
	}

	var lines []string
	for _, pkg := range opts.Packages {
		lines = append(lines, fmt.Sprintf("- `%s` - %s package", pkg, pkg))
	}
	return strings.Join(lines, "\n")
}