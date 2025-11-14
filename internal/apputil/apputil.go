package apputil

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/kousha/gometa/core"
	"gopkg.in/yaml.v3"
)

// CreateApplication creates a new application (shared by init and make commands)
func CreateApplication(config *core.Config, appName string, showMessages bool, appDescription string) error {
	// Check if app already exists
	for _, app := range config.Apps {
		if app.Name == appName {
			return fmt.Errorf("application '%s' already exists", appName)
		}
	}

	// Create app/pkg/provider if it doesn't exist (shared library)
	pkgProviderPath := filepath.Join("app", "pkg", "provider")
	if _, err := os.Stat(pkgProviderPath); os.IsNotExist(err) {
		if err := os.MkdirAll(pkgProviderPath, 0755); err != nil {
			return fmt.Errorf("failed to create pkg/provider directory: %w", err)
		}
		if err := generatePkgProvider(config); err != nil {
			return fmt.Errorf("failed to generate pkg/provider: %w", err)
		}
		if showMessages {
			fmt.Println("✓ Created shared provider library: app/pkg/provider/")
		}
	}

	// Create app directories
	appPath := filepath.Join("cmd", appName)
	providerPath := filepath.Join(appPath, "provider")
	configPath := filepath.Join(appPath, "config")

	if err := os.MkdirAll(providerPath, 0755); err != nil {
		return fmt.Errorf("failed to create app directories: %w", err)
	}
	if err := os.MkdirAll(configPath, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Generate main.go
	if err := generateAppMain(config, appName, appPath); err != nil {
		return fmt.Errorf("failed to generate main.go: %w", err)
	}

	// Generate provider files
	if err := generateAppProvider(config, appName, providerPath); err != nil {
		return fmt.Errorf("failed to generate provider: %w", err)
	}

	// Generate provider.yaml
	if err := generateProviderYAML(config, appName, configPath); err != nil {
		return fmt.Errorf("failed to generate provider.yaml: %w", err)
	}

	// Update gometa.yaml
	if err := registerAppInConfig(appName, appPath, appDescription); err != nil {
		return fmt.Errorf("failed to register app in config: %w", err)
	}

	if showMessages {
		fmt.Printf("\n✓ Application '%s' created successfully!\n\n", appName)
		fmt.Println("Application structure:")
		fmt.Printf("  %s/main.go\n", appPath)
		fmt.Printf("  %s/provider/\n", appPath)
		fmt.Println("\nNext steps:")
		fmt.Printf("  1. Run 'gometa make model <ModelName>' to create models for this app\n")
		fmt.Println("  2. Run 'gometa build' to generate RESTful API code")
		fmt.Printf("  3. Run './build/artifacts/%s' to start the application\n", appName)
	}

	return nil
}

// getTemplatePath returns the absolute path to a template file
func getTemplatePath(filename string) string {
	_, currentFile, _, _ := runtime.Caller(0)
	internalDir := filepath.Dir(currentFile)
	appUtilDir := filepath.Dir(internalDir)
	goMetaRoot := filepath.Dir(appUtilDir)
	return filepath.Join(goMetaRoot, "modules", "scaffold", "templates", filename)
}

func generatePkgProvider(config *core.Config) error {
	templates := []string{
		"lib_provider_bootstrap.go.tmpl",
		"lib_provider_config.go.tmpl",
		"lib_provider_middleware_registry.go.tmpl",
		"lib_provider_service_provider.go.tmpl",
		"lib_provider_provider.go.tmpl",
	}

	outputNames := []string{
		"bootstrap.go",
		"config.go",
		"middleware_registry.go",
		"service_provider.go",
		"provider.go",
	}

	pkgProviderPath := filepath.Join("app", "pkg", "provider")
	for i, tmpl := range templates {
		templatePath := getTemplatePath(tmpl)
		content, err := os.ReadFile(templatePath)
		if err != nil {
			return fmt.Errorf("failed to read template %s: %w", tmpl, err)
		}

		outputPath := filepath.Join(pkgProviderPath, outputNames[i])
		if err := os.WriteFile(outputPath, content, 0644); err != nil {
			return fmt.Errorf("failed to write %s: %w", outputNames[i], err)
		}
	}

	return nil
}

func generateAppMain(config *core.Config, appName, appPath string) error {
	content := fmt.Sprintf(`package main

import (
	"log"

	"%s/cmd/%s/provider"
)

func main() {
	if err := provider.Run(); err != nil {
		log.Fatalf("Application error: %%v", err)
	}
}
`, config.Project.Module, appName)

	mainPath := filepath.Join(appPath, "main.go")
	return os.WriteFile(mainPath, []byte(content), 0644)
}

func generateAppProvider(config *core.Config, appName, providerPath string) error {
	// Generate bootstrap.go
	templatePath := getTemplatePath("provider_bootstrap.go.tmpl")
	content, err := os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("failed to read bootstrap template: %w", err)
	}

	result := strings.ReplaceAll(string(content), "{{.ModuleName}}", config.Project.Module)
	result = strings.ReplaceAll(result, "{{.AppName}}", appName)
	outputPath := filepath.Join(providerPath, "bootstrap.go")
	if err := os.WriteFile(outputPath, []byte(result), 0644); err != nil {
		return fmt.Errorf("failed to write bootstrap.go: %w", err)
	}

	// Generate provider.go (domain loader)
	templatePath = getTemplatePath("provider_provider.go.tmpl")
	content, err = os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("failed to read provider template: %w", err)
	}

	result = strings.ReplaceAll(string(content), "{{.ModuleName}}", config.Project.Module)
	// Remove domain template sections since no domains exist yet
	// The template has two {{range .Domains}} blocks (one for imports, one for cases)
	// We need to remove both including their contents
	for strings.Contains(result, "{{range .Domains}}") {
		rangeStart := strings.Index(result, "{{range .Domains}}")
		if rangeStart == -1 {
			break
		}
		// Find the matching {{end}}
		rangeEnd := strings.Index(result[rangeStart:], "{{end}}")
		if rangeEnd == -1 {
			break
		}
		// Remove from rangeStart to the end of {{end}}
		endPos := rangeStart + rangeEnd + len("{{end}}")
		result = result[:rangeStart] + result[endPos:]
	}

	outputPath = filepath.Join(providerPath, "provider.go")
	return os.WriteFile(outputPath, []byte(result), 0644)
}

func generateProviderYAML(config *core.Config, appName, configPath string) error {
	templatePath := getTemplatePath("provider_yaml.tmpl")
	content, err := os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("failed to read YAML template: %w", err)
	}

	result := string(content)
	result = replaceTemplateVar(result, "AppName", appName)
	result = replaceTemplateVar(result, "Port", "8080")
	result = replaceTemplateVar(result, "Host", "0.0.0.0")

	dbDialect := config.Database.Dialect
	if dbDialect == "" {
		dbDialect = "sqlite3"
	}
	result = replaceTemplateVar(result, "DBDialect", dbDialect)

	defaultDSN := "./database/sqlite.db"
	if dbDialect == "postgres" {
		defaultDSN = "postgres://user:pass@localhost:5432/dbname?sslmode=disable"
	} else if dbDialect == "mysql" {
		defaultDSN = "user:pass@tcp(localhost:3306)/dbname"
	}
	result = replaceTemplateVar(result, "DefaultDSN", defaultDSN)

	outputPath := filepath.Join(configPath, "provider.yaml")
	return os.WriteFile(outputPath, []byte(result), 0644)
}

func replaceTemplateVar(template, varName, value string) string {
	placeholder := fmt.Sprintf("{{.%s}}", varName)
	return strings.ReplaceAll(template, placeholder, value)
}

func registerAppInConfig(appName, appPath, appDescription string) error {
	data, err := os.ReadFile("gometa.yaml")
	if err != nil {
		return fmt.Errorf("failed to read gometa.yaml: %w", err)
	}

	var config map[string]interface{}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse gometa.yaml: %w", err)
	}

	apps, ok := config["apps"].([]interface{})
	if !ok {
		apps = []interface{}{}
	}

	newApp := map[string]interface{}{
		"name":        appName,
		"path":        appPath,
		"description": appDescription,
		"domains":     []string{},
	}
	apps = append(apps, newApp)
	config["apps"] = apps

	output, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	return os.WriteFile("gometa.yaml", output, 0644)
}
