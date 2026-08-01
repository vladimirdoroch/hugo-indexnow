// Package indexnow provides IndexNow integration for Hugo websites
package indexnow

import (
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
)

// TestCreateIndexNowData tests the creation of IndexNow data structure
func TestCreateIndexNowData(t *testing.T) {
	cfg := DefaultConfig()
	cfg.APIKey = "test-api-key"
	fs := afero.NewMemMapFs()
	
	indexnow := NewIndexNow(cfg, fs)
	
	// Create mock pages
	pages := []*mockPage{
		{path: "/page1.html", params: map[string]interface{}{}},
		{path: "/page2.html", params: map[string]interface{}{}},
	}
	
	// Mock site with language prefix
	// For testing purposes, we'll just test the data creation logic
	
	data := indexnow.createIndexNowData(nil, pages)
	
	assert.Len(t, data, 2, "Should create data for 2 pages")
	
	assert.Equal(t, cfg.APIKey, data[0]["key"], "API key should match")
	assert.Equal(t, "/page1.html", data[0]["url"], "URL should match")
	assert.Equal(t, "", data[0]["host"], "Host should be empty in mock test")
}

// TestRenderIndexNowTemplate tests template rendering
func TestRenderIndexNowTemplate(t *testing.T) {
	cfg := DefaultConfig()
	cfg.APIKey = "test-api-key"
	fs := afero.NewMemMapFs()
	
	indexnow := NewIndexNow(cfg, fs)
	
	// Create test data
	testData := []map[string]interface{}{
		{Key: cfg.APIKey, URL: "/page1.html", Host: "example.com"},
		{Key: cfg.APIKey, URL: "/page2.html", Host: "example.com"},
	}
	
	content, err := indexnow.renderIndexNowTemplate(testData)
	
	assert.NoError(t, err, "Rendering should not produce an error")
	assert.NotEmpty(t, content, "Rendered content should not be empty")
	
	// Verify that the JSON is properly formatted
	assert.Contains(t, content, "\"key\": \"test-api-key\"", "Content should contain API key")
	assert.Contains(t, content, "\"url\": \"/page1.html\"", "Content should contain first URL")
	assert.Contains(t, content, "\"url\": \"/page2.html\"", "Content should contain second URL")
}

// TestIndexNowFileGeneration tests the complete file generation process
func TestIndexNowFileGeneration(t *testing.T) {
	// This would test the full file generation process
	// In a real implementation, we'd need to mock a Hugo site
	t.Log("TestIndexNowFileGeneration - Placeholder for actual integration testing")
	
	// The actual file generation requires a proper Hugo site context
	// which is difficult to mock without significant complexity
}