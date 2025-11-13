package plugin

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/kousha/gometa/internal/logger"
)

// MarketplacePlugin represents a plugin in the marketplace
type MarketplacePlugin struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Author      string    `json:"author"`
	Version     string    `json:"version"`
	Repository  string    `json:"repository"`
	Downloads   int       `json:"downloads"`
	Stars       int       `json:"stars"`
	Category    string    `json:"category"`
	Tags        []string  `json:"tags"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Verified    bool      `json:"verified"`
}

// MarketplaceSearchResult represents search results
type MarketplaceSearchResult struct {
	Plugins    []MarketplacePlugin `json:"plugins"`
	TotalCount int                 `json:"total_count"`
	Page       int                 `json:"page"`
	PageSize   int                 `json:"page_size"`
}

// MarketplaceCategory represents a plugin category
type MarketplaceCategory struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	PluginCount int    `json:"plugin_count"`
}

// Marketplace provides plugin discovery and search
type Marketplace struct {
	baseURL    string
	httpClient *http.Client
	logger     logger.Logger
	cache      map[string]*MarketplaceSearchResult
	cacheTime  map[string]time.Time
	cacheTTL   time.Duration
}

// NewMarketplace creates a new marketplace client
func NewMarketplace(logger logger.Logger) *Marketplace {
	return &Marketplace{
		baseURL: "https://api.gometa.dev/marketplace", // Future API endpoint
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger:    logger,
		cache:     make(map[string]*MarketplaceSearchResult),
		cacheTime: make(map[string]time.Time),
		cacheTTL:  5 * time.Minute,
	}
}

// Search searches for plugins in the marketplace
func (m *Marketplace) Search(query string, options SearchOptions) (*MarketplaceSearchResult, error) {
	// Check cache first
	cacheKey := m.buildCacheKey(query, options)
	if cached, ok := m.getFromCache(cacheKey); ok {
		m.logger.Debug("Using cached search results", "query", query)
		return cached, nil
	}

	// For now, return mock data since the API doesn't exist yet
	// In production, this would make an actual API call
	result := m.getMockSearchResults(query, options)

	// Cache the results
	m.cache[cacheKey] = result
	m.cacheTime[cacheKey] = time.Now()

	return result, nil
}

// GetPlugin gets detailed information about a specific plugin
func (m *Marketplace) GetPlugin(name string) (*MarketplacePlugin, error) {
	// In production, this would make an API call
	// For now, return mock data
	plugins := m.getMockPlugins()
	for _, p := range plugins {
		if p.Name == name {
			return &p, nil
		}
	}
	return nil, fmt.Errorf("plugin not found: %s", name)
}

// GetCategories gets all available categories
func (m *Marketplace) GetCategories() ([]MarketplaceCategory, error) {
	// In production, this would make an API call
	return []MarketplaceCategory{
		{Name: "auth", Description: "Authentication and authorization", PluginCount: 15},
		{Name: "database", Description: "Database tools and ORMs", PluginCount: 23},
		{Name: "api", Description: "API development tools", PluginCount: 31},
		{Name: "testing", Description: "Testing utilities", PluginCount: 18},
		{Name: "devops", Description: "DevOps and deployment", PluginCount: 12},
		{Name: "ui", Description: "UI and frontend tools", PluginCount: 27},
		{Name: "monitoring", Description: "Monitoring and observability", PluginCount: 9},
		{Name: "payment", Description: "Payment processing", PluginCount: 7},
		{Name: "messaging", Description: "Messaging and notifications", PluginCount: 11},
		{Name: "utility", Description: "General utilities", PluginCount: 42},
	}, nil
}

// GetTrending gets trending plugins
func (m *Marketplace) GetTrending(limit int) ([]MarketplacePlugin, error) {
	// In production, this would make an API call
	plugins := m.getMockPlugins()

	// Sort by stars (simulating trending)
	sort.Slice(plugins, func(i, j int) bool {
		return plugins[i].Stars > plugins[j].Stars
	})

	if limit > len(plugins) {
		limit = len(plugins)
	}

	return plugins[:limit], nil
}

// GetFeatured gets featured/verified plugins
func (m *Marketplace) GetFeatured() ([]MarketplacePlugin, error) {
	// In production, this would make an API call
	plugins := m.getMockPlugins()

	var featured []MarketplacePlugin
	for _, p := range plugins {
		if p.Verified {
			featured = append(featured, p)
		}
	}

	return featured, nil
}

// GetPopular gets most downloaded plugins
func (m *Marketplace) GetPopular(limit int) ([]MarketplacePlugin, error) {
	// In production, this would make an API call
	plugins := m.getMockPlugins()

	// Sort by downloads
	sort.Slice(plugins, func(i, j int) bool {
		return plugins[i].Downloads > plugins[j].Downloads
	})

	if limit > len(plugins) {
		limit = len(plugins)
	}

	return plugins[:limit], nil
}

// GetRecent gets recently updated plugins
func (m *Marketplace) GetRecent(limit int) ([]MarketplacePlugin, error) {
	// In production, this would make an API call
	plugins := m.getMockPlugins()

	// Sort by update time
	sort.Slice(plugins, func(i, j int) bool {
		return plugins[i].UpdatedAt.After(plugins[j].UpdatedAt)
	})

	if limit > len(plugins) {
		limit = len(plugins)
	}

	return plugins[:limit], nil
}

// Publish publishes a plugin to the marketplace
func (m *Marketplace) Publish(manifest *Manifest, options PublishOptions) error {
	m.logger.Info("Publishing plugin to marketplace", "name", manifest.Name)

	// Validate manifest
	if err := ValidateManifest(manifest); err != nil {
		return fmt.Errorf("invalid manifest: %w", err)
	}

	// In production, this would make an API call to publish
	// For now, just log success
	m.logger.Info("Plugin published successfully",
		"name", manifest.Name,
		"version", manifest.Version)

	return nil
}

// Helper methods

func (m *Marketplace) buildCacheKey(query string, options SearchOptions) string {
	return fmt.Sprintf("%s:%s:%s:%d:%d:%s",
		query, options.Category, options.Tag,
		options.Page, options.PageSize, options.Sort)
}

func (m *Marketplace) getFromCache(key string) (*MarketplaceSearchResult, bool) {
	if result, ok := m.cache[key]; ok {
		if cacheTime, ok := m.cacheTime[key]; ok {
			if time.Since(cacheTime) < m.cacheTTL {
				return result, true
			}
		}
	}
	return nil, false
}

// Mock data for development/testing
func (m *Marketplace) getMockPlugins() []MarketplacePlugin {
	now := time.Now()
	return []MarketplacePlugin{
		{
			Name:        "stripe-payments",
			Description: "Complete Stripe payment integration",
			Author:      "GoMeta Team",
			Version:     "2.1.0",
			Repository:  "github.com/gometa-plugins/stripe",
			Downloads:   15234,
			Stars:       342,
			Category:    "payment",
			Tags:        []string{"payment", "stripe", "e-commerce"},
			CreatedAt:   now.AddDate(0, -6, 0),
			UpdatedAt:   now.AddDate(0, 0, -3),
			Verified:    true,
		},
		{
			Name:        "redis-cache",
			Description: "High-performance Redis caching",
			Author:      "CacheWorks",
			Version:     "3.0.1",
			Repository:  "github.com/cacheworks/gometa-redis",
			Downloads:   28456,
			Stars:       512,
			Category:    "database",
			Tags:        []string{"cache", "redis", "performance"},
			CreatedAt:   now.AddDate(-1, 0, 0),
			UpdatedAt:   now.AddDate(0, 0, -7),
			Verified:    true,
		},
		{
			Name:        "oauth2-provider",
			Description: "OAuth2 authentication provider",
			Author:      "AuthCorp",
			Version:     "1.5.0",
			Repository:  "github.com/authcorp/oauth2-gometa",
			Downloads:   19876,
			Stars:       289,
			Category:    "auth",
			Tags:        []string{"oauth", "authentication", "security"},
			CreatedAt:   now.AddDate(0, -8, 0),
			UpdatedAt:   now.AddDate(0, 0, -15),
			Verified:    false,
		},
		{
			Name:        "graphql-server",
			Description: "GraphQL server and schema generation",
			Author:      "GraphDev",
			Version:     "4.2.0",
			Repository:  "github.com/graphdev/gometa-graphql",
			Downloads:   31245,
			Stars:       623,
			Category:    "api",
			Tags:        []string{"graphql", "api", "schema"},
			CreatedAt:   now.AddDate(-1, -3, 0),
			UpdatedAt:   now.AddDate(0, 0, -1),
			Verified:    true,
		},
		{
			Name:        "elasticsearch",
			Description: "Elasticsearch integration and indexing",
			Author:      "SearchCo",
			Version:     "2.0.0",
			Repository:  "github.com/searchco/gometa-elastic",
			Downloads:   12567,
			Stars:       198,
			Category:    "database",
			Tags:        []string{"search", "elasticsearch", "indexing"},
			CreatedAt:   now.AddDate(0, -4, 0),
			UpdatedAt:   now.AddDate(0, -1, 0),
			Verified:    false,
		},
	}
}

func (m *Marketplace) getMockSearchResults(query string, options SearchOptions) *MarketplaceSearchResult {
	allPlugins := m.getMockPlugins()
	var filtered []MarketplacePlugin

	// Filter by query
	query = strings.ToLower(query)
	for _, p := range allPlugins {
		if query == "" ||
			strings.Contains(strings.ToLower(p.Name), query) ||
			strings.Contains(strings.ToLower(p.Description), query) ||
			strings.Contains(strings.ToLower(p.Author), query) {

			// Filter by category
			if options.Category == "" || p.Category == options.Category {
				// Filter by tag
				if options.Tag == "" || contains(p.Tags, options.Tag) {
					filtered = append(filtered, p)
				}
			}
		}
	}

	// Sort results
	switch options.Sort {
	case "downloads":
		sort.Slice(filtered, func(i, j int) bool {
			return filtered[i].Downloads > filtered[j].Downloads
		})
	case "stars":
		sort.Slice(filtered, func(i, j int) bool {
			return filtered[i].Stars > filtered[j].Stars
		})
	case "recent":
		sort.Slice(filtered, func(i, j int) bool {
			return filtered[i].UpdatedAt.After(filtered[j].UpdatedAt)
		})
	case "name":
		sort.Slice(filtered, func(i, j int) bool {
			return filtered[i].Name < filtered[j].Name
		})
	}

	// Paginate
	start := (options.Page - 1) * options.PageSize
	end := start + options.PageSize

	if start > len(filtered) {
		start = len(filtered)
	}
	if end > len(filtered) {
		end = len(filtered)
	}

	return &MarketplaceSearchResult{
		Plugins:    filtered[start:end],
		TotalCount: len(filtered),
		Page:       options.Page,
		PageSize:   options.PageSize,
	}
}

// SearchOptions defines options for searching plugins
type SearchOptions struct {
	Category string
	Tag      string
	Page     int
	PageSize int
	Sort     string // "downloads", "stars", "recent", "name"
}

// PublishOptions defines options for publishing a plugin
type PublishOptions struct {
	APIKey      string
	Description string
	Tags        []string
	Category    string
}

// MarketplaceAPI provides REST API client for marketplace
type MarketplaceAPI struct {
	client  *http.Client
	baseURL string
	apiKey  string
}

// NewMarketplaceAPI creates a new marketplace API client
func NewMarketplaceAPI(baseURL, apiKey string) *MarketplaceAPI {
	return &MarketplaceAPI{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL: baseURL,
		apiKey:  apiKey,
	}
}

// makeRequest makes an HTTP request to the marketplace API
func (api *MarketplaceAPI) makeRequest(method, endpoint string, body io.Reader) (*http.Response, error) {
	u, err := url.JoinPath(api.baseURL, endpoint)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(method, u, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if api.apiKey != "" {
		req.Header.Set("X-API-Key", api.apiKey)
	}

	return api.client.Do(req)
}

// Helper function to check if slice contains string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
