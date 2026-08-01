// Package indexnow provides IndexNow integration for Hugo websites
package indexnow

import (
	"github.com/gohugoio/hugo/config"
)

// DefaultConfig returns the default configuration for IndexNow
func DefaultConfig() Config {
	return Config{
		Enabled:         true,
		APIKey:          "",
		OutputDir:       "indexnow",
		ExcludePatterns: []string{},
	}
}

// LoadConfig loads the IndexNow configuration from Hugo's config
func LoadConfig(cfg config.Provider) Config {
	indexnowCfg := DefaultConfig()
	
	// Try to load from config
	if v, err := cfg.Get("indexnow"); err == nil {
		if indexnowMap, ok := v.(map[string]interface{}); ok {
			// This is a simplified approach - in practice you'd use proper struct mapping
			if enabled, ok := indexnowMap["enabled"]; ok {
				if enabledBool, ok := enabled.(bool); ok {
					indexnowCfg.Enabled = enabledBool
				}
			}
			
			if apiKey, ok := indexnowMap["apiKey"]; ok {
				if apiKeyStr, ok := apiKey.(string); ok {
					indexnowCfg.APIKey = apiKeyStr
				}
			}
			
			if outputDir, ok := indexnowMap["outputDir"]; ok {
				if outputDirStr, ok := outputDir.(string); ok {
					indexnowCfg.OutputDir = outputDirStr
				}
			}
			
			if excludePatterns, ok := indexnowMap["excludePatterns"]; ok {
				if excludePatternsSlice, ok := excludePatterns.([]interface{}); ok {
					for _, pattern := range excludePatternsSlice {
						if patternStr, ok := pattern.(string); ok {
							indexnowCfg.ExcludePatterns = append(indexnowCfg.ExcludePatterns, patternStr)
						}
					}
				}
			}
		}
	}
	
	return indexnowCfg
}