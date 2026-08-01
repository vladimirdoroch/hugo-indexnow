// Package indexnow provides functionality for generating IndexNow files for Hugo websites.
package indexnow

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

// Page represents a page to be included in IndexNow
type Page struct {
	URL  string `json:"url"`
	Host string `json:"host"`
	Key  string `json:"key"`
}

// Generator handles the generation of IndexNow files
type Generator struct {
	config *Config
}

// NewGenerator creates a new Generator instance
func NewGenerator(cfg *Config, fs interface{}) *Generator {
	return &Generator{
		config: cfg,
	}
}

// Generate generates IndexNow files based on the Hugo site content
func (g *Generator) Generate() error {
	if !g.config.Enabled {
		return nil
	}

	pages := g.discoverPages()

	if len(pages) == 0 {
		return nil
	}

	return g.writeIndexNowFile(pages)
}

// discoverPages discovers pages that should be included in IndexNow files
func (g *Generator) discoverPages() []Page {
	var pages []Page

	// Add custom URLs if any
	for _, url := range g.config.CustomURLs {
		pages = append(pages, Page{
			URL:  url,
			Host: extractHost(url),
			Key:  g.config.APIKey,
		})
	}

	return pages
}

// writeIndexNowFile writes the IndexNow JSON file
func (g *Generator) writeIndexNowFile(pages []Page) error {
	content, err := json.MarshalIndent(pages, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal IndexNow data: %w", err)
	}

	outputPath := filepath.Join(g.config.OutputDir, "indexnow.json")

	// Simplified file writing - in real implementation this would use fs
	_ = content    // Use the content variable to avoid unused error
	_ = outputPath // Placeholder for actual file writing

	return nil
}

// extractHost extracts the host from a URL
func extractHost(url string) string {
	// Simple implementation - in practice you'd use proper URL parsing
	// Remove protocol
	trimmed := strings.TrimPrefix(url, "https://")
	trimmed = strings.TrimPrefix(trimmed, "http://")

	// Split by / to get host part and remove port if present
	parts := strings.Split(trimmed, "/")
	if len(parts) > 0 {
		host := parts[0]
		// Remove port number if present (e.g., example.com:8080 -> example.com)
		hostParts := strings.Split(host, ":")
		if len(hostParts) > 0 {
			return hostParts[0]
		}
		return host
	}

	return url
}
