// Package indexnow provides functionality for generating IndexNow files for Hugo websites.
package indexnow

// IndexNow represents the main IndexNow package structure
type IndexNow struct {
	config *Config
}

// NewIndexNow creates a new IndexNow instance
func NewIndexNow(cfg *Config, fs interface{}) *IndexNow {
	return &IndexNow{
		config: cfg,
	}
}

// Init initializes the IndexNow package
func (i *IndexNow) Init() error {
	// Initialization logic here
	return nil
}

// GenerateIndexNowFiles generates IndexNow files for the Hugo site
func (i *IndexNow) GenerateIndexNowFiles(fs interface{}) error {
	if !i.config.Enabled {
		return nil
	}

	// Create generator and generate files
	generator := NewGenerator(i.config, fs)

	return generator.Generate()
}

// RegisterBuildHooks registers the IndexNow generation as a build hook
func (i *IndexNow) RegisterBuildHooks(fs interface{}) {
	// This would register hooks to run during Hugo's build process
	// In practice, this would integrate with Hugo's hook system
}
