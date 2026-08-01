// Package indexnow provides functionality for generating IndexNow files for Hugo websites.
package indexnow

import (
	"testing"
)

func TestGenerator_WriteIndexNowFile(t *testing.T) {
	// Test file writing logic
	t.Parallel()

	// Create a mock config
	cfg := &Config{
		Enabled:   true,
		OutputDir: "test-output",
	}

	// Create generator
	generator := NewGenerator(cfg, nil)

	// Test with empty pages - should not error
	err := generator.writeIndexNowFile([]Page{})
	if err != nil {
		t.Errorf("writeIndexNowFile() failed for empty pages: %v", err)
	}
}

func TestGenerator_ExtractHost(t *testing.T) {
	// Test host extraction logic
	t.Parallel()

	testCases := []struct {
		url      string
		expected string
	}{
		{"https://example.com/page", "example.com"},
		{"http://example.com/page", "example.com"},
		{"https://example.com:8080/page", "example.com"},
		{"example.com", "example.com"},
	}

	for _, tc := range testCases {
		result := extractHost(tc.url)
		if result != tc.expected {
			t.Errorf("extractHost(%s) = %s, expected %s", tc.url, result, tc.expected)
		}
	}
}
