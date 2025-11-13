package auth

import (
	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/context"
	"github.com/kousha/gometa/internal/logger"
	"github.com/kousha/gometa/pkg/plugin"
	"github.com/spf13/cobra"
)

// AuthPlugin implements authentication functionality
type AuthPlugin struct {
	*core.BaseModule
	manifest *plugin.Manifest
	logger   logger.Logger
}

// New creates a new auth plugin instance
func New(logger logger.Logger) plugin.Plugin {
	manifest := &plugin.Manifest{
		Name:        "auth",
		Version:     "1.0.0",
		Description: "Complete authentication system for GoMeta applications",
		Author:      "GoMeta Team",
		Repository:  "github.com/kousha/gometa/plugins/auth",
		License:     "MIT",
		Type:        plugin.TypeBuiltIn,
		Compatibility: plugin.Compatibility{
			GoMeta: ">=2.0.0 <3.0.0",
			Go:     ">=1.21",
		},
		Provides: plugin.Provides{
			Packages: []plugin.PackageExport{
				{Name: "auth", Path: "pkg/auth"},
				{Name: "middleware/auth", Path: "pkg/middleware"},
			},
			Commands: []plugin.CommandExport{
				{Name: "make:auth", Description: "Generate authentication scaffolding"},
				{Name: "make:user", Description: "Generate user model with authentication fields"},
			},
			Routes: []plugin.RouteExport{
				{Prefix: "/auth", File: "routes/auth.go"},
			},
			Templates:  []string{"*.tmpl", "models/*.tmpl", "handlers/*.tmpl"},
			Migrations: []string{"*.sql"},
			Config: plugin.ConfigProvision{
				File:     "config/default.yaml",
				Required: []string{"jwt_secret"},
				Optional: []string{"algorithm", "token_expiration", "refresh_token_expiration"},
			},
		},
		Dependencies: []plugin.Dependency{
			{Package: "github.com/golang-jwt/jwt/v5", Version: "v5.0.0"},
			{Package: "golang.org/x/crypto", Version: "latest"},
		},
	}

	return &AuthPlugin{
		BaseModule: core.NewBaseModule("auth").
			WithPriority(core.PriorityNormal).
			WithDependencies("template", "generator"),
		manifest: manifest,
		logger:   logger,
	}
}

// Manifest returns the plugin manifest
func (p *AuthPlugin) Manifest() *plugin.Manifest {
	return p.manifest
}

// Type returns the plugin type
func (p *AuthPlugin) Type() plugin.Type {
	return plugin.TypeBuiltIn
}

// Status returns the plugin status
func (p *AuthPlugin) Status() plugin.Status {
	return plugin.StatusInstalled
}

// Install installs the plugin (no-op for built-in plugins)
func (p *AuthPlugin) Install(projectPath string) error {
	// Built-in plugins are pre-installed
	return nil
}

// Uninstall uninstalls the plugin (not allowed for built-in plugins)
func (p *AuthPlugin) Uninstall(projectPath string) error {
	return plugin.NewPluginError(p.Name(), "uninstall", "cannot uninstall built-in plugin", nil)
}

// Update updates the plugin (no-op for built-in plugins)
func (p *AuthPlugin) Update() error {
	// Built-in plugins are updated with GoMeta itself
	return nil
}

// GetCommands returns CLI commands provided by the plugin
func (p *AuthPlugin) GetCommands() []*cobra.Command {
	return []*cobra.Command{
		p.makeMakeAuthCommand(),
		p.makeMakeUserCommand(),
	}
}

// makeMakeAuthCommand creates the make:auth command
func (p *AuthPlugin) makeMakeAuthCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "make:auth",
		Short: "Generate authentication scaffolding",
		Long: `Generate complete authentication scaffolding including:
- User model with authentication fields
- Authentication handlers (login, register, logout, refresh)
- JWT middleware
- Password hashing utilities
- Database migrations`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Note: In a real implementation, this would integrate with the main runtime
			// For now, we just log the intent
			p.logger.Info("Authentication scaffolding generation requested")
			p.logger.Info("This command will be fully implemented when integrated with the runtime")
			return nil
		},
	}
}

// makeMakeUserCommand creates the make:user command
func (p *AuthPlugin) makeMakeUserCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "make:user [name]",
		Short: "Generate user model with authentication fields",
		Long:  "Generate a user model with built-in authentication fields like email, password, and tokens.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			modelName := "User"
			if len(args) > 0 {
				modelName = args[0]
			}

			// Note: In a real implementation, this would integrate with the main runtime
			// For now, we just log the intent
			p.logger.Info("User model generation requested", "name", modelName)
			p.logger.Info("This command will be fully implemented when integrated with the runtime")
			return nil
		},
	}
}

// GetRoutes returns route registrars provided by the plugin
func (p *AuthPlugin) GetRoutes() []plugin.RouteRegistrar {
	return []plugin.RouteRegistrar{
		p.registerAuthRoutes,
	}
}

// registerAuthRoutes registers authentication routes
func (p *AuthPlugin) registerAuthRoutes(e interface{}) error {
	// This would register routes with the Echo server
	// The actual implementation would depend on the Echo integration
	return nil
}

// GetPackages returns packages exported by the plugin
func (p *AuthPlugin) GetPackages() []plugin.PackageExport {
	return p.manifest.Provides.Packages
}

// GetTemplates returns template paths provided by the plugin
func (p *AuthPlugin) GetTemplates() []string {
	return p.manifest.Provides.Templates
}

// GetMigrations returns migration paths provided by the plugin
func (p *AuthPlugin) GetMigrations() []string {
	return p.manifest.Provides.Migrations
}

// Validate validates the plugin configuration
func (p *AuthPlugin) Validate() error {
	// Validate configuration requirements
	return nil
}

// Process executes the plugin's processing logic
func (p *AuthPlugin) Process(ctx *context.Context) error {
	// Check if auth scaffolding was requested
	if scaffold, ok := ctx.Get("auth_scaffold"); ok && scaffold.(bool) {
		return p.generateAuthScaffold(ctx)
	}

	// Check if user model was requested
	if authModel, ok := ctx.Get("auth_model"); ok && authModel.(bool) {
		return p.generateUserModel(ctx)
	}

	return nil
}

// generateAuthScaffold generates complete authentication scaffolding
func (p *AuthPlugin) generateAuthScaffold(ctx *context.Context) error {
	p.logger.Debug("Generating authentication scaffolding")

	// Set template data
	ctx.Set("templates", []string{
		"plugins/auth/user_model.tmpl",
		"plugins/auth/auth_handler.tmpl",
		"plugins/auth/jwt_middleware.tmpl",
		"plugins/auth/password_utils.tmpl",
	})

	// The actual generation would be handled by the generator module
	return nil
}

// generateUserModel generates a user model with auth fields
func (p *AuthPlugin) generateUserModel(ctx *context.Context) error {
	modelName, _ := ctx.Get("model_name")
	p.logger.Debug("Generating user model", "name", modelName)

	// Set template data
	ctx.Set("template", "plugins/auth/user_model.tmpl")
	ctx.Set("model_fields", []map[string]string{
		{"Name": "Email", "Type": "string", "Tag": `json:"email" validate:"required,email"`},
		{"Name": "Password", "Type": "string", "Tag": `json:"password,omitempty"`},
		{"Name": "PasswordHash", "Type": "string", "Tag": `json:"-"`},
		{"Name": "RefreshToken", "Type": "string", "Tag": `json:"-"`},
		{"Name": "LastLogin", "Type": "time.Time", "Tag": `json:"last_login"`},
		{"Name": "IsActive", "Type": "bool", "Tag": `json:"is_active"`},
	})

	// The actual generation would be handled by the generator module
	return nil
}
