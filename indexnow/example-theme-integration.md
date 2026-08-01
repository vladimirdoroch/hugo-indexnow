# Example Hugo Theme Integration

This document shows how to integrate the IndexNow package into a Hugo theme.

## Basic Integration

In your Hugo theme's Go code:

```go
package main

import (
    "github.com/gohugoio/hugo/config"
    "github.com/gohugoio/hugo/deps"
    "github.com/gohugoio/hugo/hugolib"
    "github.com/yourname/hugo-indexnow/indexnow/pkg"
)

// Theme struct that includes IndexNow functionality
type MyTheme struct {
    indexnow *indexnow.IndexNow
}

// Initialize the theme with IndexNow support
func (t *MyTheme) Init(cfg config.Provider, fs deps.Fs) error {
    // Load IndexNow configuration from Hugo config
    indexnowCfg := indexnow.LoadConfig(cfg)
    
    // Create IndexNow instance
    t.indexnow = indexnow.NewIndexNow(indexnowCfg, fs.WorkingDir())
    
    // Initialize IndexNow package
    if err := t.indexnow.Init(); err != nil {
        return err
    }
    
    return nil
}

// Generate IndexNow files during site build
func (t *MyTheme) GenerateIndexNowFiles(site *hugolib.Site) error {
    if t.indexnow == nil {
        return fmt.Errorf("IndexNow not initialized")
    }
    
    return t.indexnow.GenerateIndexNowFiles(site)
}
```

## Usage in Hugo Build Process

To integrate with Hugo's build process, you would typically:

1. Hook into Hugo's `hugolib` package
2. Call the IndexNow generation during site building
3. Ensure it runs after content is processed but before final output

```go
// In your theme's main.go or similar build hook
func (t *MyTheme) BuildSite(site *hugolib.Site) error {
    // Generate IndexNow files
    if err := t.GenerateIndexNowFiles(site); err != nil {
        return fmt.Errorf("failed to generate IndexNow files: %w", err)
    }
    
    // Continue with normal site building
    return nil
}
```

## Configuration in Hugo Site

In your Hugo site's `config.toml`:

```toml
[indexnow]
  enabled = true
  apiKey = "your-indexnow-api-key"
  outputDir = "indexnow"
  excludePatterns = ["/drafts/", "/private/"]
```

## Page-Level Control

You can control IndexNow inclusion on a per-page basis:

```yaml
---
title: "My Blog Post"
indexnow: true
---

Content of the blog post.
```

Set `indexnow: false` to exclude specific pages from IndexNow.