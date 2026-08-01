// Package indexnow provides IndexNow integration for Hugo websites
package indexnow

import (
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
)

// TestDefaultConfig tests the default configuration
func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	
	assert.True(t, cfg.Enabled, "Default config should have Enabled=true")
	assert.Equal(t, "", cfg.APIKey, "Default API key should be empty")
	assert.Equal(t, "indexnow", cfg.OutputDir, "Default output directory should be 'indexnow'")
	assert.Empty(t, cfg.ExcludePatterns, "Default exclude patterns should be empty")
}

// TestLoadConfig tests configuration loading from a mock config
func TestLoadConfig(t *testing.T) {
	// Create a mock config provider (simplified)
	// In a real test, we'd use Hugo's actual config system
	
	// Test default loading
	cfg := LoadConfig(nil)
	assert.True(t, cfg.Enabled, "Default config should have Enabled=true")
	assert.Equal(t, "", cfg.APIKey, "Default API key should be empty")
	assert.Equal(t, "indexnow", cfg.OutputDir, "Default output directory should be 'indexnow'")
}

// TestIndexNowStructCreation tests IndexNow struct creation
func TestIndexNowStructCreation(t *testing.T) {
	cfg := DefaultConfig()
	fs := afero.NewMemMapFs()
	
	indexnow := NewIndexNow(cfg, fs)
	
	assert.NotNil(t, indexnow, "IndexNow instance should not be nil")
	assert.Equal(t, cfg, indexnow.cfg, "Configuration should match")
	assert.NotNil(t, indexnow.fs, "File system should not be nil")
}

// TestShouldExcludePage tests page exclusion logic
func TestShouldExcludePage(t *testing.T) {
	cfg := DefaultConfig()
	fs := afero.NewMemMapFs()
	
	indexnow := NewIndexNow(cfg, fs)
	
	// Test with no exclude patterns - should not exclude anything
	assert.False(t, indexnow.shouldExcludePage(nil), "Page should not be excluded when no patterns exist")
	
	// Add some exclude patterns
	cfg.ExcludePatterns = []string{"/drafts/", "/private/"}
	indexnow = NewIndexNow(cfg, fs)
	
	// Test with matching pattern
	assert.True(t, indexnow.shouldExcludePage(&mockPage{path: "/drafts/test.html"}), "Page should be excluded with matching pattern")
	
	// Test with non-matching pattern
	assert.False(t, indexnow.shouldExcludePage(&mockPage{path: "/posts/test.html"}), "Page should not be excluded with non-matching pattern")
}

// TestIsIndexNowIncluded tests page inclusion logic
func TestIsIndexNowIncluded(t *testing.T) {
	cfg := DefaultConfig()
	fs := afero.NewMemMapFs()
	
	indexnow := NewIndexNow(cfg, fs)
	
	// Test default inclusion (should include all pages unless explicitly excluded)
	assert.True(t, indexnow.isIndexNowIncluded(&mockPage{}), "Page should be included by default")
	
	// Test with explicit exclusion
	page := &mockPage{params: map[string]interface{}{"indexnow": false}}
	assert.False(t, indexnow.isIndexNowIncluded(page), "Page should not be included when explicitly excluded")
	
	// Test with explicit inclusion
	page = &mockPage{params: map[string]interface{}{"indexnow": true}}
	assert.True(t, indexnow.isIndexNowIncluded(page), "Page should be included when explicitly included")
}

// Mock page for testing purposes
type mockPage struct {
	path   string
	params map[string]interface{}
}

func (m *mockPage) RelPermalink() string {
	return m.path
}

func (m *mockPage) Params() map[string]interface{} {
	return m.params
}

func (m *mockPage) IsDraft() bool {
	return false
}

func (m *mockPage) IsFuture() bool {
	return false
}