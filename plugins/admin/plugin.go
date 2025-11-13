package admin

import (
	"fmt"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/context"
	"github.com/kousha/gometa/internal/logger"
	"github.com/kousha/gometa/pkg/plugin"
	"github.com/spf13/cobra"
)

// AdminPlugin implements administrative panel functionality
type AdminPlugin struct {
	*core.BaseModule
	manifest *plugin.Manifest
	logger   logger.Logger
	config   AdminConfig
}

// AdminConfig represents the admin plugin configuration
type AdminConfig struct {
	AdminPath         string `yaml:"admin_path"`
	Theme             string `yaml:"theme"`
	AllowRegistration bool   `yaml:"allow_registration"`
	SessionTimeout    int    `yaml:"session_timeout"`
	ItemsPerPage      int    `yaml:"items_per_page"`
}

// New creates a new admin plugin instance
func New(logger logger.Logger) plugin.Plugin {
	manifest := &plugin.Manifest{
		Name:        "admin",
		Version:     "1.0.0",
		Description: "Administrative panel and dashboard for GoMeta applications",
		Author:      "GoMeta Team",
		Repository:  "github.com/kousha/gometa/plugins/admin",
		License:     "MIT",
		Type:        plugin.TypeBuiltIn,
		Compatibility: plugin.Compatibility{
			GoMeta: ">=2.0.0 <3.0.0",
			Go:     ">=1.21",
		},
		Provides: plugin.Provides{
			Packages: []plugin.PackageExport{
				{Name: "admin", Path: "pkg/admin"},
				{Name: "dashboard", Path: "pkg/dashboard"},
				{Name: "middleware/admin", Path: "pkg/middleware"},
			},
			Commands: []plugin.CommandExport{
				{Name: "make:admin", Description: "Generate admin panel scaffolding"},
				{Name: "make:dashboard", Description: "Generate dashboard components"},
				{Name: "admin:user", Description: "Manage admin users"},
			},
			Routes: []plugin.RouteExport{
				{Prefix: "/admin", File: "routes/admin.go"},
				{Prefix: "/api/admin", File: "routes/api.go"},
			},
			Templates: []string{"views/*.tmpl", "components/*.tmpl", "dashboard/*.tmpl"},
		},
		Dependencies: []plugin.Dependency{
			{Package: "github.com/gorilla/sessions", Version: "v1.2.2"},
			{Package: "github.com/unrolled/render", Version: "v1.6.0"},
		},
	}

	return &AdminPlugin{
		BaseModule: core.NewBaseModule("admin").
			WithPriority(core.PriorityLow).
			WithDependencies("template", "generator", "auth"),
		manifest: manifest,
		logger:   logger,
		config: AdminConfig{
			AdminPath:      "/admin",
			Theme:          "default",
			ItemsPerPage:   20,
			SessionTimeout: 3600,
		},
	}
}

// Manifest returns the plugin manifest
func (p *AdminPlugin) Manifest() *plugin.Manifest {
	return p.manifest
}

// Type returns the plugin type
func (p *AdminPlugin) Type() plugin.Type {
	return plugin.TypeBuiltIn
}

// Status returns the plugin status
func (p *AdminPlugin) Status() plugin.Status {
	return plugin.StatusInstalled
}

// Install installs the plugin (no-op for built-in plugins)
func (p *AdminPlugin) Install(projectPath string) error {
	// Built-in plugins are pre-installed
	return nil
}

// Uninstall uninstalls the plugin (not allowed for built-in plugins)
func (p *AdminPlugin) Uninstall(projectPath string) error {
	return plugin.NewPluginError(p.Name(), "uninstall", "cannot uninstall built-in plugin", nil)
}

// Update updates the plugin (no-op for built-in plugins)
func (p *AdminPlugin) Update() error {
	// Built-in plugins are updated with GoMeta itself
	return nil
}

// GetCommands returns CLI commands provided by the plugin
func (p *AdminPlugin) GetCommands() []*cobra.Command {
	return []*cobra.Command{
		p.makeMakeAdminCommand(),
		p.makeMakeDashboardCommand(),
		p.makeAdminUserCommand(),
	}
}

// makeMakeAdminCommand creates the make:admin command
func (p *AdminPlugin) makeMakeAdminCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "make:admin",
		Short: "Generate admin panel scaffolding",
		Long: `Generate a complete administrative panel including:
- Admin dashboard with metrics
- CRUD interfaces for all models
- User management interface
- Role and permission management
- Activity logging
- System settings`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Note: In a real implementation, this would integrate with the main runtime
			// For now, we just log the intent
			p.logger.Info("Admin panel generation requested")
			p.logger.Info("This command will be fully implemented when integrated with the runtime")
			p.logger.Info("Admin panel will be accessible at: http://localhost:8080" + p.config.AdminPath)
			return nil
		},
	}
}

// makeMakeDashboardCommand creates the make:dashboard command
func (p *AdminPlugin) makeMakeDashboardCommand() *cobra.Command {
	var name string
	var widgets []string

	cmd := &cobra.Command{
		Use:   "make:dashboard [name]",
		Short: "Generate dashboard components",
		Long:  "Generate customizable dashboard components with widgets for metrics, charts, and data visualization.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				name = args[0]
			} else {
				name = "main"
			}

			// Note: In a real implementation, this would integrate with the main runtime
			// For now, we just log the intent
			p.logger.Info("Dashboard generation requested", "name", name, "widgets", widgets)
			p.logger.Info("This command will be fully implemented when integrated with the runtime")
			return nil
		},
	}

	cmd.Flags().StringSliceVar(&widgets, "widgets", []string{"metrics", "charts", "activity"}, "Dashboard widgets to include")

	return cmd
}

// makeAdminUserCommand creates the admin:user command
func (p *AdminPlugin) makeAdminUserCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "admin:user",
		Short: "Manage admin users",
		Long:  "Create, update, and manage administrative users.",
	}

	// Add subcommands
	cmd.AddCommand(
		p.makeCreateAdminCommand(),
		p.makeListAdminsCommand(),
		p.makePromoteUserCommand(),
	)

	return cmd
}

func (p *AdminPlugin) makeCreateAdminCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "create <email>",
		Short: "Create a new admin user",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			email := args[0]
			p.logger.Info("Creating admin user", "email", email)
			p.logger.Info("This command will be fully implemented when integrated with the runtime")
			return nil
		},
	}
}

func (p *AdminPlugin) makeListAdminsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all admin users",
		RunE: func(cmd *cobra.Command, args []string) error {
			p.logger.Info("Listing admin users")
			p.logger.Info("This command will be fully implemented when integrated with the runtime")
			return nil
		},
	}
}

func (p *AdminPlugin) makePromoteUserCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "promote <user-id>",
		Short: "Promote a user to admin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			userID := args[0]
			p.logger.Info("Promoting user to admin", "user_id", userID)
			p.logger.Info("This command will be fully implemented when integrated with the runtime")
			return nil
		},
	}
}

// GetRoutes returns route registrars provided by the plugin
func (p *AdminPlugin) GetRoutes() []plugin.RouteRegistrar {
	return []plugin.RouteRegistrar{
		p.registerAdminRoutes,
		p.registerAPIRoutes,
	}
}

// registerAdminRoutes registers admin panel routes
func (p *AdminPlugin) registerAdminRoutes(e interface{}) error {
	// This would register routes with the Echo server
	// Routes like:
	// - GET /admin -> Dashboard
	// - GET /admin/users -> User management
	// - GET /admin/models/:model -> CRUD interface
	return nil
}

// registerAPIRoutes registers admin API routes
func (p *AdminPlugin) registerAPIRoutes(e interface{}) error {
	// This would register API routes with the Echo server
	// Routes like:
	// - GET /api/admin/stats -> Dashboard statistics
	// - GET /api/admin/users -> User list API
	// - POST /api/admin/users -> Create user API
	return nil
}

// GetPackages returns packages exported by the plugin
func (p *AdminPlugin) GetPackages() []plugin.PackageExport {
	return p.manifest.Provides.Packages
}

// GetTemplates returns template paths provided by the plugin
func (p *AdminPlugin) GetTemplates() []string {
	return p.manifest.Provides.Templates
}

// GetMigrations returns migration paths provided by the plugin
func (p *AdminPlugin) GetMigrations() []string {
	return []string{} // Admin plugin doesn't provide migrations
}

// Validate validates the plugin configuration
func (p *AdminPlugin) Validate() error {
	if p.config.AdminPath == "" {
		return fmt.Errorf("admin_path is required")
	}
	if p.config.ItemsPerPage <= 0 {
		p.config.ItemsPerPage = 20
	}
	return nil
}

// Process executes the plugin's processing logic
func (p *AdminPlugin) Process(ctx *context.Context) error {
	// Check if admin generation was requested
	if generateAdmin, ok := ctx.Get("generate_admin"); ok && generateAdmin.(bool) {
		return p.generateAdminPanel(ctx)
	}

	// Check if dashboard generation was requested
	if dashboardName, ok := ctx.Get("dashboard_name"); ok {
		ctx.Set("dashboard_name", dashboardName)
		return p.generateDashboard(ctx)
	}

	return nil
}

// generateAdminPanel generates the complete admin panel
func (p *AdminPlugin) generateAdminPanel(ctx *context.Context) error {
	p.logger.Debug("Generating admin panel")

	// Get models from context (set by parser)
	models, ok := ctx.Get("parsed_models")
	if !ok {
		p.logger.Warn("No models found for admin panel generation")
		return nil
	}

	// Set template data
	ctx.Set("admin_templates", []string{
		"plugins/admin/views/layout.tmpl",
		"plugins/admin/views/dashboard.tmpl",
		"plugins/admin/views/crud_list.tmpl",
		"plugins/admin/views/crud_form.tmpl",
		"plugins/admin/views/user_management.tmpl",
	})

	ctx.Set("admin_models", models)
	ctx.Set("admin_config", p.config)

	// The actual generation would be handled by the generator module
	return nil
}

// generateDashboard generates dashboard components
func (p *AdminPlugin) generateDashboard(ctx *context.Context) error {
	name, _ := ctx.Get("dashboard_name")
	widgets, _ := ctx.Get("dashboard_widgets")

	p.logger.Debug("Generating dashboard", "name", name, "widgets", widgets)

	// Set template data
	ctx.Set("dashboard_template", "plugins/admin/dashboard/dashboard.tmpl")
	ctx.Set("dashboard_data", map[string]interface{}{
		"name":    name,
		"widgets": widgets,
		"config":  p.config,
	})

	// The actual generation would be handled by the generator module
	return nil
}

// Init initializes the admin plugin
func (p *AdminPlugin) Init(ctx *context.Context) error {
	p.logger.Debug("Initializing admin plugin")

	// Load configuration if available
	if config, ok := ctx.Get("admin_config"); ok {
		if cfg, ok := config.(AdminConfig); ok {
			p.config = cfg
		}
	}

	return p.Validate()
}

// Shutdown performs cleanup for the admin plugin
func (p *AdminPlugin) Shutdown(ctx *context.Context) error {
	p.logger.Debug("Shutting down admin plugin")
	return nil
}
