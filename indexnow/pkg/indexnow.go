// Package indexnow provides IndexNow integration for Hugo websites
package indexnow

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gohugoio/hugo/config"
	"github.com/gohugoio/hugo/deps"
	"github.com/gohugoio/hugo/hugofs"
	"github.com/gohugoio/hugo/hugolib"
	"github.com/gohugoio/hugo/langs"
	"github.com/spf13/afero"
)

// IndexNow represents the main IndexNow struct
type IndexNow struct {
	cfg    Config
	fs     afero.Fs
	logger *log.Logger
}

// Config holds the configuration for IndexNow
type Config struct {
	Enabled         bool     `mapstructure:"enabled"`
	APIKey          string   `mapstructure:"apiKey"`
	OutputDir       string   `mapstructure:"outputDir"`
	ExcludePatterns []string `mapstructure:"excludePatterns"`
}

// NewIndexNow creates a new IndexNow instance
func NewIndexNow(cfg Config, fs afero.Fs) *IndexNow {
	return &IndexNow{
		cfg:    cfg,
		fs:     fs,
		logger: log.New(os.Stdout, "[indexnow] ", log.LstdFlags),
	}
}

// Init initializes the IndexNow package
func (i *IndexNow) Init() error {
	if !i.cfg.Enabled {
		return nil
	}
	
	i.logger.Println("Initializing IndexNow package")
	return nil
}

// GenerateIndexNowFiles generates IndexNow files for Hugo site content
func (i *IndexNow) GenerateIndexNowFiles(site *hugolib.Site) error {
	if !i.cfg.Enabled {
		return nil
	}
	
	i.logger.Println("Generating IndexNow files")
	
	// Get all pages that should be included
	pages := i.getPagesToInclude(site)
	
	// Generate the IndexNow file(s)
	return i.generateIndexNowFile(site, pages)
}

// getPagesToInclude filters pages based on configuration
func (i *IndexNow) getPagesToInclude(site *hugolib.Site) []*hugolib.Page {
	var pages []*hugolib.Page
	
	for _, page := range site.AllPages() {
		// Skip draft and future dated pages
		if page.IsDraft() || page.IsFuture() {
			continue
		}
		
		// Check if page should be excluded based on patterns
		if i.shouldExcludePage(page) {
			continue
		}
		
		// Check for custom IndexNow inclusion parameter
		if !i.isIndexNowIncluded(page) {
			continue
		}
		
		pages = append(pages, page)
	}
	
	return pages
}

// shouldExcludePage checks if a page should be excluded from IndexNow
func (i *IndexNow) shouldExcludePage(page *hugolib.Page) bool {
	if len(i.cfg.ExcludePatterns) == 0 {
		return false
	}
	
	pagePath := page.RelPermalink()
	
	for _, pattern := range i.cfg.ExcludePatterns {
		if strings.Contains(pagePath, pattern) {
			return true
		}
	}
	
	return false
}

// isIndexNowIncluded checks if a page should be included in IndexNow based on page parameters
func (i *IndexNow) isIndexNowIncluded(page *hugolib.Page) bool {
	// Check for custom page parameter
	if include, ok := page.Params()["indexnow"]; ok {
		if includeBool, ok := include.(bool); ok {
			return includeBool
		}
	}
	
	// Default to including all pages (unless explicitly excluded)
	return true
}

// generateIndexNowFile creates the IndexNow JSON file(s)
func (i *IndexNow) generateIndexNowFile(site *hugolib.Site, pages []*hugolib.Page) error {
	if len(pages) == 0 {
		i.logger.Println("No pages to include in IndexNow")
		return nil
	}
	
	// Create output directory if it doesn't exist
	outputDir := filepath.Join(site.WorkingDir(), i.cfg.OutputDir)
	if err := i.fs.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}
	
	// Generate IndexNow data
	indexNowData := i.createIndexNowData(site, pages)
	
	// Write the file
	filename := filepath.Join(outputDir, "indexnow.json")
	
	content := i.renderIndexNowTemplate(indexNowData)
	
	if err := afero.WriteFile(i.fs, filename, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write IndexNow file: %w", err)
	}
	
	i.logger.Printf("Generated IndexNow file with %d pages at %s", len(pages), filename)
	return nil
}

// createIndexNowData creates the data structure for IndexNow JSON
func (i *IndexNow) createIndexNowData(site *hugolib.Site, pages []*hugolib.Page) []map[string]interface{} {
	var data []map[string]interface{}
	
	for _, page := range pages {
		pageData := map[string]interface{}{
			"key":  i.cfg.APIKey,
			"url":  site.Language().Prefix() + page.RelPermalink(),
			"host": site.Language().Prefix(),
		}
		
		data = append(data, pageData)
	}
	
	return data
}

// renderIndexNowTemplate renders the IndexNow template with data
func (i *IndexNow) renderIndexNowTemplate(data []map[string]interface{}) string {
	// Simple JSON rendering for now - in a real implementation this would use templates
	var sb strings.Builder
	
	sb.WriteString("[\n")
	for i, item := range data {
		if i > 0 {
			sb.WriteString(",\n")
		}
		
		sb.WriteString("  {\n")
		sb.WriteString(fmt.Sprintf("    \"key\": \"%s\",\n", item["key"]))
		sb.WriteString(fmt.Sprintf("    \"url\": \"%s\",\n", item["url"]))
		sb.WriteString(fmt.Sprintf("    \"host\": \"%s\"\n", item["host"]))
		sb.WriteString("  }")
	}
	sb.WriteString("\n]")
	
	return sb.String()
}