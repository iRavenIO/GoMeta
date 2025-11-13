package plugin

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/kousha/gometa/internal/logger"
)

// Loader handles plugin downloading, installation, and caching
type Loader struct {
	registry    *Registry
	cachePath   string // .gometa/plugins/
	projectPath string
	logger      logger.Logger
	httpClient  *http.Client
}

// NewLoader creates a new plugin loader
func NewLoader(registry *Registry, projectPath string, logger logger.Logger) *Loader {
	return &Loader{
		registry:    registry,
		cachePath:   filepath.Join(projectPath, ".gometa", "plugins"),
		projectPath: projectPath,
		logger:      logger,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Get downloads and installs a plugin from a repository URL
func (l *Loader) Get(pluginURL string, options GetOptions) error {
	l.logger.Info("Getting plugin", "url", pluginURL, "version", options.Version)

	// Parse the plugin URL
	source, err := parsePluginSource(pluginURL)
	if err != nil {
		return NewPluginError(pluginURL, "get", "invalid plugin URL", err)
	}

	// Create cache directory if it doesn't exist
	if err := os.MkdirAll(l.cachePath, 0755); err != nil {
		return NewPluginError(source.Name, "get", "failed to create cache directory", err)
	}

	// Download the plugin
	pluginPath, err := l.download(source, options.Version)
	if err != nil {
		return NewPluginError(source.Name, "get", "download failed", err)
	}

	// Load the plugin manifest
	manifest, err := l.loadManifest(pluginPath)
	if err != nil {
		return NewPluginError(source.Name, "get", "failed to load manifest", err)
	}

	// Validate compatibility
	if err := l.validateCompatibility(manifest); err != nil {
		return NewPluginError(manifest.Name, "get", "compatibility check failed", err)
	}

	// Create plugin instance
	plugin, err := l.createPlugin(manifest, pluginPath)
	if err != nil {
		return NewPluginError(manifest.Name, "get", "failed to create plugin", err)
	}

	// Run pre-install hooks
	if err := l.runHooks(manifest.Hooks.PreInstall, pluginPath); err != nil {
		return NewPluginError(manifest.Name, "get", "pre-install hooks failed", err)
	}

	// Install the plugin
	if err := plugin.Install(l.projectPath); err != nil {
		return NewPluginError(manifest.Name, "get", "installation failed", err)
	}

	// Register the plugin
	if err := l.registry.RegisterExternal(plugin); err != nil {
		return NewPluginError(manifest.Name, "get", "registration failed", err)
	}

	// Add to manifest
	config := PluginConfig{
		Name:        manifest.Name,
		Version:     manifest.Version,
		Type:        TypeExternal,
		Source:      pluginURL,
		Enabled:     options.Enable,
		InstalledAt: timePtr(time.Now()),
		Config:      options.Config,
	}

	l.registry.configs[manifest.Name] = config
	if err := l.registry.saveManifest(); err != nil {
		return NewPluginError(manifest.Name, "get", "failed to save manifest", err)
	}

	// Run post-install hooks
	if err := l.runHooks(manifest.Hooks.PostInstall, pluginPath); err != nil {
		l.logger.Warn("Post-install hooks failed", "plugin", manifest.Name, "error", err)
	}

	// Install dependencies
	if len(manifest.Dependencies) > 0 {
		if err := l.installDependencies(manifest.Dependencies); err != nil {
			l.logger.Warn("Failed to install dependencies", "plugin", manifest.Name, "error", err)
		}
	}

	l.logger.Info("Successfully installed plugin", "name", manifest.Name, "version", manifest.Version)
	return nil
}

// Update updates an installed plugin to the latest version
func (l *Loader) Update(name string) error {
	// Get plugin configuration
	config, ok := l.registry.GetConfig(name)
	if !ok {
		return NewPluginError(name, "update", "plugin not found", nil)
	}

	if config.Type == TypeBuiltIn {
		return NewPluginError(name, "update", "cannot update built-in plugin", nil)
	}

	if config.Source == "" {
		return NewPluginError(name, "update", "plugin source not found", nil)
	}

	l.logger.Info("Updating plugin", "name", name)

	// Get the latest version
	source, err := parsePluginSource(config.Source)
	if err != nil {
		return NewPluginError(name, "update", "invalid plugin source", err)
	}

	// Download the latest version
	pluginPath, err := l.download(source, "latest")
	if err != nil {
		return NewPluginError(name, "update", "download failed", err)
	}

	// Load new manifest
	newManifest, err := l.loadManifest(pluginPath)
	if err != nil {
		return NewPluginError(name, "update", "failed to load manifest", err)
	}

	// Check if update is needed
	if newManifest.Version == config.Version {
		l.logger.Info("Plugin is already up to date", "name", name, "version", config.Version)
		return nil
	}

	// Get existing plugin
	plugin, ok := l.registry.Get(name)
	if !ok {
		return NewPluginError(name, "update", "plugin not registered", nil)
	}

	// Run pre-update hooks
	if err := l.runHooks(newManifest.Hooks.PreUpdate, pluginPath); err != nil {
		return NewPluginError(name, "update", "pre-update hooks failed", err)
	}

	// Perform update
	if err := plugin.Update(); err != nil {
		return NewPluginError(name, "update", "update failed", err)
	}

	// Update configuration
	config.Version = newManifest.Version
	l.registry.configs[name] = config
	if err := l.registry.saveManifest(); err != nil {
		return NewPluginError(name, "update", "failed to save manifest", err)
	}

	// Run post-update hooks
	if err := l.runHooks(newManifest.Hooks.PostUpdate, pluginPath); err != nil {
		l.logger.Warn("Post-update hooks failed", "plugin", name, "error", err)
	}

	l.logger.Info("Successfully updated plugin", "name", name, "version", newManifest.Version)
	return nil
}

// Sync installs all plugins listed in plugins.yaml
func (l *Loader) Sync() error {
	l.logger.Info("Syncing plugins from manifest")

	// Load manifest
	if err := l.registry.LoadManifest(); err != nil {
		return fmt.Errorf("failed to load manifest: %w", err)
	}

	// Get all configured plugins
	for _, config := range l.registry.manifest.Plugins {
		// Skip built-in plugins
		if config.Type == TypeBuiltIn {
			continue
		}

		// Check if plugin is already installed
		if _, ok := l.registry.Get(config.Name); ok {
			l.logger.Debug("Plugin already installed", "name", config.Name)
			continue
		}

		// Install the plugin
		options := GetOptions{
			Version: config.Version,
			Enable:  config.Enabled,
			Config:  config.Config,
		}

		if err := l.Get(config.Source, options); err != nil {
			l.logger.Error("Failed to sync plugin", "name", config.Name, "error", err)
			// Continue with other plugins
		}
	}

	l.logger.Info("Plugin sync completed")
	return nil
}

// download downloads a plugin from its source
func (l *Loader) download(source *PluginSource, version string) (string, error) {
	pluginPath := filepath.Join(l.cachePath, source.Name)

	switch source.Type {
	case SourceTypeGitHub, SourceTypeGit:
		return l.downloadGit(source.URL, pluginPath, version)
	case SourceTypeLocal:
		return source.URL, nil // Local path, no download needed
	case SourceTypeHTTP:
		return l.downloadHTTP(source.URL, pluginPath)
	default:
		return "", fmt.Errorf("unsupported source type: %s", source.Type)
	}
}

// downloadGit clones or updates a git repository
func (l *Loader) downloadGit(repoURL, targetPath, version string) (string, error) {
	// Check if already cloned
	if _, err := os.Stat(filepath.Join(targetPath, ".git")); err == nil {
		// Update existing repository
		repo, err := git.PlainOpen(targetPath)
		if err != nil {
			return "", fmt.Errorf("failed to open repository: %w", err)
		}

		// Fetch latest changes
		err = repo.Fetch(&git.FetchOptions{
			RemoteName: "origin",
			Force:      true,
		})
		if err != nil && err != git.NoErrAlreadyUpToDate {
			return "", fmt.Errorf("failed to fetch: %w", err)
		}

		// Checkout specific version if provided
		if version != "" && version != "latest" {
			w, err := repo.Worktree()
			if err != nil {
				return "", fmt.Errorf("failed to get worktree: %w", err)
			}

			err = w.Checkout(&git.CheckoutOptions{
				Branch: plumbing.ReferenceName("refs/tags/" + version),
			})
			if err != nil {
				// Try as branch
				err = w.Checkout(&git.CheckoutOptions{
					Branch: plumbing.ReferenceName("refs/heads/" + version),
				})
				if err != nil {
					return "", fmt.Errorf("failed to checkout version %s: %w", version, err)
				}
			}
		}
	} else {
		// Clone new repository
		cloneOptions := &git.CloneOptions{
			URL:      repoURL,
			Progress: os.Stdout,
		}

		// Clone specific version if provided
		if version != "" && version != "latest" {
			cloneOptions.ReferenceName = plumbing.ReferenceName("refs/tags/" + version)
			cloneOptions.SingleBranch = true
		}

		_, err := git.PlainClone(targetPath, false, cloneOptions)
		if err != nil {
			return "", fmt.Errorf("failed to clone repository: %w", err)
		}
	}

	return targetPath, nil
}

// downloadHTTP downloads a plugin from an HTTP URL
func (l *Loader) downloadHTTP(pluginURL, targetPath string) (string, error) {
	resp, err := l.httpClient.Get(pluginURL)
	if err != nil {
		return "", fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed with status: %s", resp.Status)
	}

	// Create target directory
	if err := os.MkdirAll(targetPath, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	// Save to temporary file
	tmpFile := filepath.Join(targetPath, "plugin.tar.gz")
	out, err := os.Create(tmpFile)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, resp.Body); err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	// Extract archive
	if err := l.extractArchive(tmpFile, targetPath); err != nil {
		return "", fmt.Errorf("failed to extract archive: %w", err)
	}

	// Remove temporary file
	os.Remove(tmpFile)

	return targetPath, nil
}

// extractArchive extracts a tar.gz archive
func (l *Loader) extractArchive(archivePath, targetPath string) error {
	cmd := exec.Command("tar", "-xzf", archivePath, "-C", targetPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to extract archive: %w", err)
	}
	return nil
}

// loadManifest loads a plugin manifest from a plugin directory
func (l *Loader) loadManifest(pluginPath string) (*Manifest, error) {
	manifestPath := filepath.Join(pluginPath, "gometa.plugin.yaml")
	return LoadManifest(manifestPath)
}

// validateCompatibility checks if the plugin is compatible with the current GoMeta version
func (l *Loader) validateCompatibility(manifest *Manifest) error {
	// TODO: Implement version compatibility checking
	// For now, just log a warning
	if manifest.Compatibility.GoMeta != "" {
		l.logger.Debug("Plugin requires GoMeta version", "version", manifest.Compatibility.GoMeta)
	}
	if manifest.Compatibility.Go != "" {
		l.logger.Debug("Plugin requires Go version", "version", manifest.Compatibility.Go)
	}
	return nil
}

// createPlugin creates a plugin instance from a manifest and path
func (l *Loader) createPlugin(manifest *Manifest, pluginPath string) (Plugin, error) {
	// Create a new external plugin instance
	return NewExternalPlugin(manifest, pluginPath, l.logger)
}

// installDependencies installs plugin dependencies
func (l *Loader) installDependencies(deps []Dependency) error {
	for _, dep := range deps {
		cmd := exec.Command("go", "get", dep.Package+"@"+dep.Version)
		cmd.Dir = l.projectPath
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to install dependency %s: %w", dep.Package, err)
		}
	}

	// Run go mod tidy
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = l.projectPath
	return cmd.Run()
}

// runHooks executes lifecycle hooks
func (l *Loader) runHooks(hooks []Hook, workDir string) error {
	for _, hook := range hooks {
		if hook.Message != "" {
			l.logger.Info(hook.Message)
		}

		if hook.Run != "" {
			parts := strings.Fields(hook.Run)
			if len(parts) == 0 {
				continue
			}

			cmd := exec.CommandContext(context.Background(), parts[0], parts[1:]...)
			cmd.Dir = workDir
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				return fmt.Errorf("hook command failed: %s: %w", hook.Run, err)
			}
		}
	}
	return nil
}

// GetOptions defines options for getting a plugin
type GetOptions struct {
	Version string                 // Version to install (default: latest)
	Enable  bool                   // Enable immediately after installation
	Config  map[string]interface{} // Initial configuration
	Force   bool                   // Force reinstall even if already installed
}

// PluginSource represents a parsed plugin source
type PluginSource struct {
	Type SourceType
	Name string
	URL  string
}

// SourceType represents the type of plugin source
type SourceType string

const (
	SourceTypeGitHub SourceType = "github"
	SourceTypeGit    SourceType = "git"
	SourceTypeLocal  SourceType = "local"
	SourceTypeHTTP   SourceType = "http"
)

// parsePluginSource parses a plugin URL into a PluginSource
func parsePluginSource(pluginURL string) (*PluginSource, error) {
	// Check for local file path
	if strings.HasPrefix(pluginURL, "file://") {
		path := strings.TrimPrefix(pluginURL, "file://")
		name := filepath.Base(path)
		return &PluginSource{
			Type: SourceTypeLocal,
			Name: name,
			URL:  path,
		}, nil
	}

	// Check for GitHub shorthand (e.g., gometa-plugins/stripe)
	if strings.Count(pluginURL, "/") == 1 && !strings.Contains(pluginURL, "://") {
		parts := strings.Split(pluginURL, "/")
		return &PluginSource{
			Type: SourceTypeGitHub,
			Name: parts[1],
			URL:  "https://github.com/" + pluginURL + ".git",
		}, nil
	}

	// Parse as URL
	u, err := url.Parse(pluginURL)
	if err != nil {
		return nil, fmt.Errorf("invalid plugin URL: %w", err)
	}

	// Determine source type
	var sourceType SourceType
	switch u.Scheme {
	case "http", "https":
		if strings.Contains(u.Host, "github.com") {
			sourceType = SourceTypeGitHub
		} else if strings.HasSuffix(pluginURL, ".git") {
			sourceType = SourceTypeGit
		} else {
			sourceType = SourceTypeHTTP
		}
	case "git":
		sourceType = SourceTypeGit
	default:
		return nil, fmt.Errorf("unsupported URL scheme: %s", u.Scheme)
	}

	// Extract name from path
	name := filepath.Base(u.Path)
	name = strings.TrimSuffix(name, ".git")

	return &PluginSource{
		Type: sourceType,
		Name: name,
		URL:  pluginURL,
	}, nil
}

// Helper function to create a time pointer
func timePtr(t time.Time) *time.Time {
	return &t
}
