// Package indexnow provides functionality for generating IndexNow files for Hugo websites.
package indexnow

// Config represents the configuration for the IndexNow package
type Config struct {
	// Enabled determines if IndexNow is enabled
	Enabled bool `mapstructure:"enabled"`

	// APIKey is the IndexNow API key for submission (optional)
	APIKey string `mapstructure:"apiKey"`

	// OutputDir is the directory where IndexNow files will be generated
	OutputDir string `mapstructure:"outputDir"`

	// ExcludePatterns are URL patterns to exclude from IndexNow files
	ExcludePatterns []string `mapstructure:"excludePatterns"`

	// CustomURLs are additional URLs to include in IndexNow files
	CustomURLs []string `mapstructure:"customURLs"`
}

// LoadConfig loads the IndexNow configuration from Hugo's config
func LoadConfig(cfg interface{}) *Config {
	indexnowCfg := &Config{
		Enabled:         true,
		OutputDir:       "indexnow",
		ExcludePatterns: []string{},
		CustomURLs:      []string{},
	}

	// Load configuration from Hugo config - simplified version for testing
	if indexnowMap, ok := cfg.(map[string]interface{}); ok {
		// This is a simplified approach - in practice you'd use proper config mapping
		// For now, we'll just set the basic values
		if enabled, ok := indexnowMap["enabled"]; ok {
			if b, ok := enabled.(bool); ok {
				indexnowCfg.Enabled = b
			}
		}
		if apiKey, ok := indexnowMap["apiKey"]; ok {
			if s, ok := apiKey.(string); ok {
				indexnowCfg.APIKey = s
			}
		}
		if outputDir, ok := indexnowMap["outputDir"]; ok {
			if s, ok := outputDir.(string); ok {
				indexnowCfg.OutputDir = s
			}
		}
		if excludePatterns, ok := indexnowMap["excludePatterns"]; ok {
			if arr, ok := excludePatterns.([]interface{}); ok {
				for _, p := range arr {
					if s, ok := p.(string); ok {
						indexnowCfg.ExcludePatterns = append(indexnowCfg.ExcludePatterns, s)
					}
				}
			}
		}
		if customURLs, ok := indexnowMap["customURLs"]; ok {
			if arr, ok := customURLs.([]interface{}); ok {
				for _, u := range arr {
					if s, ok := u.(string); ok {
						indexnowCfg.CustomURLs = append(indexnowCfg.CustomURLs, s)
					}
				}
			}
		}
	}

	return indexnowCfg
}

// Validate validates the IndexNow configuration
func (c *Config) Validate() error {
	// Add validation logic here
	return nil
}
