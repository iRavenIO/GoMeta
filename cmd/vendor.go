package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/spf13/cobra"
)

var (
	vendorForce   bool
	vendorVerbose bool
)

// vendorCmd represents the vendor command
var vendorCmd = &cobra.Command{
	Use:   "vendor",
	Short: "Copy shared GoMeta packages to your project",
	Long: `Copy shared GoMeta runtime packages (database, logger, provider) to your project's app/pkg directory.

By default, projects use shared packages from the GoMeta module: github.com/kousha/gometa/pkg/shared
This reduces duplication and keeps projects smaller.

Use this command if you need to customize these packages for your specific project.

Examples:
  # Copy shared packages to current project
  GoMeta vendor

  # Force overwrite existing packages
  GoMeta vendor --force

  # Show verbose output
  GoMeta vendor --verbose`,
	RunE: runVendor,
}

func init() {
	rootCmd.AddCommand(vendorCmd)

	// Flags
	vendorCmd.Flags().BoolVarP(&vendorForce, "force", "f", false, "Overwrite existing packages")
	vendorCmd.Flags().BoolVarP(&vendorVerbose, "verbose", "v", false, "Show verbose output")
}

func runVendor(cmd *cobra.Command, args []string) error {
	// Initialize CLI output
	cfg := config.DefaultConfig()
	if vendorVerbose {
		stdout := "stdout"
		cfg.Logging.Output = &stdout
		cfg.Logging.Format = "text"
	} else {
		cfg.Logging.Output = nil
	}

	logger := core.NewLogger(cfg.Logging)
	cli := core.NewCLIOutput(logger)

	// Check if gometa.yaml exists
	if _, err := os.Stat("gometa.yaml"); os.IsNotExist(err) {
		cli.Error("Not a GoMeta project. Run 'GoMeta init' first.")
		return fmt.Errorf("gometa.yaml not found")
	}

	cli.Blank()
	cli.Header("📦 Vendoring Shared Packages")
	cli.Blank()

	// Get GoMeta root path (where GoMeta binary is installed)
	goMeta, err := os.Executable()
	if err != nil {
		cli.Error("Failed to locate GoMeta installation: %s", err.Error())
		return err
	}
	goMetaRoot := filepath.Dir(filepath.Dir(goMeta)) // Go up from bin/gometa to root

	// Source and destination paths
	sourcePath := filepath.Join(goMetaRoot, "pkg", "shared")
	destPath := filepath.Join(".", "app", "pkg")

	// Check if source exists
	if _, err := os.Stat(sourcePath); os.IsNotExist(err) {
		cli.Warning("Shared packages not found in GoMeta installation.")
		cli.Info("Copying from: %s", sourcePath)
		cli.Info("This might be a development installation.")
		cli.Blank()

		// Try alternative path (for development)
		altSourcePath := filepath.Join(".", "pkg", "shared")
		if _, err := os.Stat(altSourcePath); os.IsNotExist(err) {
			cli.Error("Cannot find shared packages. Please ensure GoMeta is properly installed.")
			return fmt.Errorf("shared packages not found")
		}
		sourcePath = altSourcePath
	}

	// Packages to copy
	packages := []string{"database", "logger", "provider"}

	cli.Info("Copying packages from GoMeta installation...")
	cli.Info("Source: %s", sourcePath)
	cli.Info("Destination: %s", destPath)
	cli.Blank()

	// Create destination directory
	if err := os.MkdirAll(destPath, 0755); err != nil {
		cli.Error("Failed to create destination directory: %s", err.Error())
		return err
	}

	// Copy each package
	copied := 0
	skipped := 0

	for _, pkg := range packages {
		srcDir := filepath.Join(sourcePath, pkg)
		destDir := filepath.Join(destPath, pkg)

		// Check if destination exists
		if _, err := os.Stat(destDir); !os.IsNotExist(err) {
			if !vendorForce {
				cli.Warning("⊘ Skipped %s (already exists, use --force to overwrite)", pkg)
				skipped++
				continue
			}
			cli.Info("Overwriting %s...", pkg)
		}

		// Copy directory
		if err := copyDir(srcDir, destDir); err != nil {
			cli.Error("Failed to copy %s: %s", pkg, err.Error())
			return err
		}

		cli.Success("✓ Copied %s", pkg)
		copied++
	}

	cli.Blank()
	cli.Header("📊 Summary")
	cli.Info("Packages copied: %d", copied)
	if skipped > 0 {
		cli.Info("Packages skipped: %d (use --force to overwrite)", skipped)
	}
	cli.Blank()

	cli.Success("✅ Vendoring complete!")
	cli.Blank()
	cli.Info("💡 Next steps:")
	cli.Info("  • Your project now uses local copies of shared packages")
	cli.Info("  • Edit files in app/pkg/ to customize them")
	cli.Info("  • Run 'GoMeta compile' to regenerate with your changes")
	cli.Blank()

	return nil
}

// copyDir recursively copies a directory
func copyDir(src, dst string) error {
	// Get source directory info
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	// Create destination directory
	if err := os.MkdirAll(dst, srcInfo.Mode()); err != nil {
		return err
	}

	// Read directory contents
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	// Copy each entry
	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			// Recursively copy subdirectory
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			// Copy file
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}

// copyFile copies a single file
func copyFile(src, dst string) error {
	// Open source file
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	// Get source file info
	srcInfo, err := srcFile.Stat()
	if err != nil {
		return err
	}

	// Create destination file
	dstFile, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, srcInfo.Mode())
	if err != nil {
		return err
	}
	defer dstFile.Close()

	// Copy contents
	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return err
	}

	return nil
}
