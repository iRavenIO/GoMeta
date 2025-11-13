package plugin

import (
	"fmt"
	"strings"

	"github.com/kousha/gometa/internal/logger"
	"github.com/kousha/gometa/pkg/plugin"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// newSearchCommand creates the plugin search command
func newSearchCommand() *cobra.Command {
	var (
		category string
		tag      string
		sort     string
		limit    int
	)

	cmd := &cobra.Command{
		Use:   "search [query]",
		Short: "Search for plugins in the marketplace",
		Long: `Search the GoMeta plugin marketplace for plugins.

Examples:
  gometa plugin search payment
  gometa plugin search --category=auth
  gometa plugin search redis --sort=downloads
  gometa plugin search --tag=database`,
		RunE: func(cmd *cobra.Command, args []string) error {
			query := ""
			if len(args) > 0 {
				query = strings.Join(args, " ")
			}

			logger := logger.New(logger.Config{Level: viper.GetString("log.level")})
			marketplace := plugin.NewMarketplace(logger)

			options := plugin.SearchOptions{
				Category: category,
				Tag:      tag,
				Sort:     sort,
				Page:     1,
				PageSize: limit,
			}

			results, err := marketplace.Search(query, options)
			if err != nil {
				return fmt.Errorf("search failed: %w", err)
			}

			if len(results.Plugins) == 0 {
				fmt.Println("No plugins found matching your criteria.")
				return nil
			}

			fmt.Printf("Found %d plugins:\n\n", results.TotalCount)
			displayPluginList(results.Plugins, true)

			if results.TotalCount > len(results.Plugins) {
				fmt.Printf("\nShowing %d of %d results. Use --limit to see more.\n",
					len(results.Plugins), results.TotalCount)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&category, "category", "", "Filter by category")
	cmd.Flags().StringVar(&tag, "tag", "", "Filter by tag")
	cmd.Flags().StringVar(&sort, "sort", "downloads", "Sort results (downloads, stars, recent, name)")
	cmd.Flags().IntVar(&limit, "limit", 10, "Number of results to show")

	return cmd
}

// newDiscoverCommand creates the plugin discover command
func newDiscoverCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "discover",
		Short: "Discover popular and featured plugins",
		Long:  "Browse popular, trending, and featured plugins from the GoMeta marketplace.",
		RunE: func(cmd *cobra.Command, args []string) error {
			logger := logger.New(logger.Config{Level: viper.GetString("log.level")})
			marketplace := plugin.NewMarketplace(logger)

			fmt.Println("🌟 Featured Plugins")
			fmt.Println("==================")
			featured, err := marketplace.GetFeatured()
			if err != nil {
				logger.Warn("Failed to get featured plugins", "error", err)
			} else {
				displayPluginList(featured, false)
			}

			fmt.Println("\n📈 Trending Plugins")
			fmt.Println("==================")
			trending, err := marketplace.GetTrending(5)
			if err != nil {
				logger.Warn("Failed to get trending plugins", "error", err)
			} else {
				displayPluginList(trending, false)
			}

			fmt.Println("\n🔥 Most Downloaded")
			fmt.Println("==================")
			popular, err := marketplace.GetPopular(5)
			if err != nil {
				logger.Warn("Failed to get popular plugins", "error", err)
			} else {
				displayPluginList(popular, false)
			}

			fmt.Println("\n🆕 Recently Updated")
			fmt.Println("==================")
			recent, err := marketplace.GetRecent(5)
			if err != nil {
				logger.Warn("Failed to get recent plugins", "error", err)
			} else {
				displayPluginList(recent, false)
			}

			fmt.Println("\nTo install a plugin, use:")
			fmt.Println("  gometa get <repository-url>")

			return nil
		},
	}

	return cmd
}

// newCategoriesCommand creates the plugin categories command
func newCategoriesCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "categories",
		Short: "List all plugin categories",
		Long:  "Display all available plugin categories in the marketplace.",
		RunE: func(cmd *cobra.Command, args []string) error {
			logger := logger.New(logger.Config{Level: viper.GetString("log.level")})
			marketplace := plugin.NewMarketplace(logger)

			categories, err := marketplace.GetCategories()
			if err != nil {
				return fmt.Errorf("failed to get categories: %w", err)
			}

			fmt.Println("Plugin Categories")
			fmt.Println("=================")
			fmt.Println()

			for _, cat := range categories {
				fmt.Printf("📁 %s (%d plugins)\n", strings.Title(cat.Name), cat.PluginCount)
				fmt.Printf("   %s\n\n", cat.Description)
			}

			fmt.Println("To browse plugins in a category, use:")
			fmt.Println("  gometa plugin search --category=<category-name>")

			return nil
		},
	}

	return cmd
}

// newPublishCommand creates the plugin publish command
func newPublishCommand() *cobra.Command {
	var (
		apiKey   string
		category string
		tags     []string
		dryRun   bool
	)

	cmd := &cobra.Command{
		Use:   "publish [path]",
		Short: "Publish a plugin to the marketplace",
		Long: `Publish your plugin to the GoMeta marketplace for others to discover and use.

Requirements:
  - Valid gometa.plugin.yaml manifest
  - Git repository with tagged version
  - Marketplace API key (get one at https://marketplace.gometa.dev)

Example:
  gometa plugin publish
  gometa plugin publish ./my-plugin --api-key=YOUR_KEY`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pluginPath := "."
			if len(args) > 0 {
				pluginPath = args[0]
			}

			logger := logger.New(logger.Config{Level: viper.GetString("log.level")})

			// Load plugin manifest
			manifestPath := pluginPath + "/gometa.plugin.yaml"
			manifest, err := plugin.LoadManifest(manifestPath)
			if err != nil {
				return fmt.Errorf("failed to load manifest: %w", err)
			}

			// Validate manifest
			if err := plugin.ValidateManifest(manifest); err != nil {
				return fmt.Errorf("invalid manifest: %w", err)
			}

			fmt.Printf("Publishing plugin: %s v%s\n", manifest.Name, manifest.Version)
			fmt.Printf("Author: %s\n", manifest.Author)
			fmt.Printf("Repository: %s\n", manifest.Repository)

			if dryRun {
				fmt.Println("\n✅ Dry run successful! Plugin is ready to publish.")
				fmt.Println("Remove --dry-run flag to publish for real.")
				return nil
			}

			if apiKey == "" {
				fmt.Println("\n❌ API key required for publishing")
				fmt.Println("Get your API key at: https://marketplace.gometa.dev/account")
				fmt.Println("Then use: gometa plugin publish --api-key=YOUR_KEY")
				return nil
			}

			marketplace := plugin.NewMarketplace(logger)
			options := plugin.PublishOptions{
				APIKey:      apiKey,
				Description: manifest.Description,
				Tags:        tags,
				Category:    category,
			}

			if err := marketplace.Publish(manifest, options); err != nil {
				return fmt.Errorf("failed to publish: %w", err)
			}

			fmt.Printf("\n✅ Plugin published successfully!\n")
			fmt.Printf("View at: https://marketplace.gometa.dev/plugins/%s\n", manifest.Name)
			fmt.Printf("\nOthers can now install with:\n")
			fmt.Printf("  gometa get %s\n", manifest.Repository)

			return nil
		},
	}

	cmd.Flags().StringVar(&apiKey, "api-key", "", "Marketplace API key")
	cmd.Flags().StringVar(&category, "category", "", "Plugin category")
	cmd.Flags().StringSliceVar(&tags, "tags", []string{}, "Plugin tags")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Validate without publishing")

	return cmd
}

// Helper function to display plugin list
func displayPluginList(plugins []plugin.MarketplacePlugin, verbose bool) {
	for i, p := range plugins {
		// Show verified badge
		verified := ""
		if p.Verified {
			verified = " ✅"
		}

		fmt.Printf("%d. %s%s (v%s)\n", i+1, p.Name, verified, p.Version)
		fmt.Printf("   %s\n", p.Description)
		fmt.Printf("   by %s", p.Author)

		if verbose {
			fmt.Printf(" | ⬇ %d downloads | ⭐ %d stars", p.Downloads, p.Stars)
		}
		fmt.Println()

		if verbose {
			fmt.Printf("   📦 %s\n", p.Repository)
			if len(p.Tags) > 0 {
				fmt.Printf("   🏷️  %s\n", strings.Join(p.Tags, ", "))
			}
		}
		fmt.Println()
	}
}

// Add marketplace commands to the main plugin command
func addMarketplaceCommands(cmd *cobra.Command) {
	marketplaceCmd := &cobra.Command{
		Use:     "marketplace",
		Short:   "Plugin marketplace operations",
		Long:    "Search, discover, and publish plugins in the GoMeta marketplace.",
		Aliases: []string{"market", "mp"},
	}

	marketplaceCmd.AddCommand(
		newSearchCommand(),
		newDiscoverCommand(),
		newCategoriesCommand(),
		newPublishCommand(),
	)

	cmd.AddCommand(marketplaceCmd)

	// Also add top-level shortcuts
	cmd.AddCommand(
		newSearchCommand(),
		newDiscoverCommand(),
		newPublishCommand(),
	)
}
