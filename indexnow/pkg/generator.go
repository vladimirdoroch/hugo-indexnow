// Package indexnow provides IndexNow integration for Hugo websites
package indexnow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"text/template"

	"github.com/gohugoio/hugo/hugolib"
)

// TemplateData holds the data structure for IndexNow template
type TemplateData struct {
	Pages []PageData `json:"pages"`
}

// PageData represents a single page in IndexNow format
type PageData struct {
	Key  string `json:"key"`
	URL  string `json:"url"`
	Host string `json:"host"`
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

// generateIndexNowFile creates the IndexNow JSON file(s) using templates
func (i *IndexNow) generateIndexNowFile(site *hugolib.Site, pages []*hugolib.Page) error {
	if len(pages) == 0 {
		i.logger.Println("No pages to include in IndexNow")
		return nil
	}
	
	// Create output directory if it doesn't exist
	outputDir := site.WorkingDir()
	if i.cfg.OutputDir != "" {
		outputDir = fmt.Sprintf("%s/%s", outputDir, i.cfg.OutputDir)
	}
	
	if err := i.fs.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}
	
	// Generate IndexNow data
	indexNowData := i.createIndexNowData(site, pages)
	
	// Write the file using template system
	filename := fmt.Sprintf("%s/indexnow.json", outputDir)
	
	content, err := i.renderIndexNowTemplate(indexNowData)
	if err != nil {
		return fmt.Errorf("failed to render IndexNow template: %w", err)
	}
	
	if err := afero.WriteFile(i.fs, filename, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write IndexNow file: %w", err)
	}
	
	i.logger.Printf("Generated IndexNow file with %d pages at %s", len(pages), filename)
	return nil
}

// createIndexNowData creates the data structure for IndexNow JSON
func (i *IndexNow) createIndexNowData(site *hugolib.Site, pages []*hugolib.Page) []PageData {
	var data []PageData
	
	for _, page := range pages {
		pageData := PageData{
			Key:  i.cfg.APIKey,
			URL:  site.Language().Prefix() + page.RelPermalink(),
			Host: site.Language().Prefix(),
		}
		
		data = append(data, pageData)
	}
	
	return data
}

// renderIndexNowTemplate renders the IndexNow template with data
func (i *IndexNow) renderIndexNowTemplate(data []PageData) (string, error) {
	// Create a simple JSON template for now
	var buf bytes.Buffer
	
	// Start with opening array bracket
	buf.WriteString("[\n")
	
	for i, page := range data {
		if i > 0 {
			buf.WriteString(",\n")
		}
		
		// Create JSON object for each page
		pageJSON, err := json.MarshalIndent(page, "", "  ")
		if err != nil {
			return "", fmt.Errorf("failed to marshal page data: %w", err)
		}
		
		buf.Write(pageJSON)
		buf.WriteString("\n")
	}
	
	// Close array bracket
	buf.WriteString("]\n")
	
	return buf.String(), nil
}

// GetIndexNowData returns the IndexNow data for use in templates or other integrations
func (i *IndexNow) GetIndexNowData(site *hugolib.Site) ([]PageData, error) {
	pages := i.getPagesToInclude(site)
	return i.createIndexNowData(site, pages), nil
}