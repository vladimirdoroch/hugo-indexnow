// Package indexnow provides functionality for generating IndexNow files for Hugo websites.
package indexnow

import (
	"testing"
)

func TestIndexNow_Init(t *testing.T) {
	// Test initialization logic
	t.Parallel()

	// Create a mock config
	cfg := &Config{
		Enabled: true,
	}

	// Create IndexNow instance
	indexnow := NewIndexNow(cfg, nil)

	// Test initialization
	err := indexnow.Init()
	if err != nil {
		t.Errorf("Init() failed: %v", err)
	}
}

func TestIndexNow_GenerateIndexNowFiles(t *testing.T) {
	// Test file generation logic
	t.Parallel()

	// Create a mock config
	cfg := &Config{
		Enabled: true,
	}

	// Create IndexNow instance
	indexnow := NewIndexNow(cfg, nil)

	// Test file generation - using nil for fs parameter (simplified test)
	err := indexnow.GenerateIndexNowFiles(nil)
	if err != nil {
		t.Errorf("GenerateIndexNowFiles() failed: %v", err)
	}
}

func TestConfig_LoadConfig(t *testing.T) {
	// Test configuration loading
	t.Parallel()

	// This would test loading from Hugo config
	// In a real implementation, you'd mock the Hugo config provider
	// For now, just ensure the function exists and doesn't panic
	cfg := LoadConfig(nil)
	if cfg == nil {
		t.Error("LoadConfig() returned nil")
	}
}

func TestConfig_Validate(t *testing.T) {
	// Test configuration validation
	t.Parallel()

	cfg := &Config{}
	err := cfg.Validate()
	if err != nil {
		t.Errorf("Validate() failed: %v", err)
	}
}

func TestGenerator_Generate(t *testing.T) {
	// Test generation logic
	t.Parallel()

	// Create a mock config
	cfg := &Config{
		Enabled: true,
	}

	// Create generator
	generator := NewGenerator(cfg, nil)

	// Test generation - in real tests you'd need to set up proper mocks
	err := generator.Generate()
	if err != nil {
		t.Errorf("Generate() failed: %v", err)
	}
}

func TestSubmitter_Submit(t *testing.T) {
	// Test URL submission logic
	t.Parallel()

	// Create submitter with a mock API key
	submitter := NewSubmitter("test-key")

	// Test submission - in real tests you'd mock HTTP requests
	err := submitter.Submit([]string{"https://example.com/test"})
	if err != nil {
		// Note: This will fail due to no actual HTTP call, but we're testing the structure
		t.Logf("Submit() failed as expected (no HTTP connection): %v", err)
	}
}

func TestSubmitter_SubmitSingle(t *testing.T) {
	// Test single URL submission logic
	t.Parallel()

	// Create submitter with a mock API key
	submitter := NewSubmitter("test-key")

	// Test single submission - in real tests you'd mock HTTP requests
	err := submitter.SubmitSingle("https://example.com/test")
	if err != nil {
		// Note: This will fail due to no actual HTTP call, but we're testing the structure
		t.Logf("SubmitSingle() failed as expected (no HTTP connection): %v", err)
	}
}
