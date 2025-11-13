package resolver

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PackageInfo contains information about a resolved package
type PackageInfo struct {
	Name       string // Package name (e.g., "database", "auth/jwt")
	ImportPath string // Full import path
	Source     string // Where it was found: "local", "plugin", "core"
	LocalPath  string // File system path
	Plugin     string // Plugin name if from plugin (empty otherwise)
}

// Resolver handles package import resolution
type Resolver struct {
	projectRoot   string
	projectModule string
	goMetaModule  string
}

// NewResolver creates a new package resolver
func NewResolver(projectRoot, projectModule string) *Resolver {
	return &Resolver{
		projectRoot:   projectRoot,
		projectModule: projectModule,
		goMetaModule:  "github.com/kousha/gometa",
	}
}

// Resolve finds a package using priority resolution:
// 1. app/pkg/<package>/ (local)
// 2. plugins/<plugin>/shared/<package>/ (plugin)
// 3. pkg/shared/<package>/ (core)
func (r *Resolver) Resolve(packageName string) (*PackageInfo, error) {
	// 1. Check local app/pkg/
	localPath := filepath.Join(r.projectRoot, "app", "pkg", packageName)
	if r.packageExists(localPath) {
		return &PackageInfo{
			Name:       packageName,
			ImportPath: r.projectModule + "/app/pkg/" + packageName,
			Source:     "local",
			LocalPath:  localPath,
			Plugin:     "",
		}, nil
	}

	// 2. Check plugin packages (format: plugin/package)
	if strings.Contains(packageName, "/") {
		parts := strings.SplitN(packageName, "/", 2)
		pluginName := parts[0]
		pkgName := parts[1]

		pluginPath := filepath.Join(r.projectRoot, "plugins", pluginName, "shared", pkgName)
		if r.packageExists(pluginPath) {
			return &PackageInfo{
				Name:       packageName,
				ImportPath: r.goMetaModule + "/plugins/" + pluginName + "/shared/" + pkgName,
				Source:     "plugin",
				LocalPath:  pluginPath,
				Plugin:     pluginName,
			}, nil
		}
	}

	// 3. Check core packages
	corePath := filepath.Join(r.projectRoot, "pkg", "shared", packageName)
	if r.packageExists(corePath) {
		return &PackageInfo{
			Name:       packageName,
			ImportPath: r.goMetaModule + "/pkg/shared/" + packageName,
			Source:     "core",
			LocalPath:  corePath,
			Plugin:     "",
		}, nil
	}

	return nil, fmt.Errorf("package %s not found in any location", packageName)
}

// ResolveAll resolves multiple packages
func (r *Resolver) ResolveAll(packageNames []string) ([]*PackageInfo, error) {
	result := make([]*PackageInfo, 0, len(packageNames))

	for _, name := range packageNames {
		info, err := r.Resolve(name)
		if err != nil {
			return nil, err
		}
		result = append(result, info)
	}

	return result, nil
}

// ListAvailable lists all available packages from all sources
func (r *Resolver) ListAvailable() (map[string][]*PackageInfo, error) {
	packages := make(map[string][]*PackageInfo)

	// List core packages
	corePkgs, err := r.listCorePackages()
	if err == nil && len(corePkgs) > 0 {
		packages["core"] = corePkgs
	}

	// List plugin packages
	pluginPkgs, err := r.listPluginPackages()
	if err == nil && len(pluginPkgs) > 0 {
		packages["plugin"] = pluginPkgs
	}

	// List local packages
	localPkgs, err := r.listLocalPackages()
	if err == nil && len(localPkgs) > 0 {
		packages["local"] = localPkgs
	}

	return packages, nil
}

// listCorePackages lists packages in pkg/shared/
func (r *Resolver) listCorePackages() ([]*PackageInfo, error) {
	sharedDir := filepath.Join(r.projectRoot, "pkg", "shared")
	if !r.dirExists(sharedDir) {
		return nil, nil
	}

	entries, err := os.ReadDir(sharedDir)
	if err != nil {
		return nil, err
	}

	var packages []*PackageInfo
	for _, entry := range entries {
		if entry.IsDir() {
			packages = append(packages, &PackageInfo{
				Name:       entry.Name(),
				ImportPath: r.goMetaModule + "/pkg/shared/" + entry.Name(),
				Source:     "core",
				LocalPath:  filepath.Join(sharedDir, entry.Name()),
				Plugin:     "",
			})
		}
	}

	return packages, nil
}

// listPluginPackages lists packages in plugins/*/shared/
func (r *Resolver) listPluginPackages() ([]*PackageInfo, error) {
	pluginsDir := filepath.Join(r.projectRoot, "plugins")
	if !r.dirExists(pluginsDir) {
		return nil, nil
	}

	plugins, err := os.ReadDir(pluginsDir)
	if err != nil {
		return nil, err
	}

	var packages []*PackageInfo
	for _, plugin := range plugins {
		if !plugin.IsDir() {
			continue
		}

		pluginName := plugin.Name()
		sharedDir := filepath.Join(pluginsDir, pluginName, "shared")
		if !r.dirExists(sharedDir) {
			continue
		}

		pkgs, err := os.ReadDir(sharedDir)
		if err != nil {
			continue
		}

		for _, pkg := range pkgs {
			if pkg.IsDir() {
				packageName := pluginName + "/" + pkg.Name()
				packages = append(packages, &PackageInfo{
					Name:       packageName,
					ImportPath: r.goMetaModule + "/plugins/" + pluginName + "/shared/" + pkg.Name(),
					Source:     "plugin",
					LocalPath:  filepath.Join(sharedDir, pkg.Name()),
					Plugin:     pluginName,
				})
			}
		}
	}

	return packages, nil
}

// listLocalPackages lists packages in app/pkg/
func (r *Resolver) listLocalPackages() ([]*PackageInfo, error) {
	pkgDir := filepath.Join(r.projectRoot, "app", "pkg")
	if !r.dirExists(pkgDir) {
		return nil, nil
	}

	entries, err := os.ReadDir(pkgDir)
	if err != nil {
		return nil, err
	}

	var packages []*PackageInfo
	for _, entry := range entries {
		if entry.IsDir() {
			packages = append(packages, &PackageInfo{
				Name:       entry.Name(),
				ImportPath: r.projectModule + "/app/pkg/" + entry.Name(),
				Source:     "local",
				LocalPath:  filepath.Join(pkgDir, entry.Name()),
				Plugin:     "",
			})
		}
	}

	return packages, nil
}

// packageExists checks if a package directory exists
func (r *Resolver) packageExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// dirExists checks if a directory exists
func (r *Resolver) dirExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// GetPackageSource returns source path for a package name
func (r *Resolver) GetPackageSource(packageName string) (string, error) {
	info, err := r.Resolve(packageName)
	if err != nil {
		return "", err
	}
	return info.LocalPath, nil
}

// IsVendored checks if a package is vendored locally
func (r *Resolver) IsVendored(packageName string) bool {
	localPath := filepath.Join(r.projectRoot, "app", "pkg", packageName)
	return r.packageExists(localPath)
}
