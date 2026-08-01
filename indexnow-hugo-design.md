# IndexNow Package for Hugo Websites - Solution Design

## Overview
This document outlines the design for an IndexNow package that can be integrated into Hugo themes to generate IndexNow files for better Bing search engine support. IndexNow is a service that allows website owners to submit URLs to search engines quickly and easily.

## Problem Statement
Hugo websites currently lack native support for IndexNow integration, which limits their ability to quickly notify search engines about new or updated content. This package will provide Hugo themes with the capability to generate IndexNow files that can be submitted to Bing's IndexNow service.

## Solution Architecture

### 1. Package Structure
```
indexnow/
├── indexnow.go              # Main package with core functionality
├── config.go                # Configuration handling
├── generator.go             # File generation logic
├── submitter.go             # URL submission logic (optional)
├── templates/               # Template files for IndexNow output
│   └── indexnow.json.tmpl   # IndexNow JSON template
└── README.md                # Documentation
```

### 2. Core Components

#### A. Configuration Management
- Load configuration from Hugo's config file (`config.toml`, `config.yaml`, or `config.json`)
- Support for custom IndexNow settings:
  - API key (optional, for submission)
  - Custom URLs to include
  - Exclusion patterns
  - Output directory

#### B. Content Discovery
- Integrate with Hugo's site data structures
- Identify pages that should be included in IndexNow files
- Handle different content types and sections
- Support for custom page parameters for IndexNow inclusion

#### C. File Generation
- Generate IndexNow JSON files following the IndexNow specification
- Support for multiple files (if needed)
- Proper formatting and structure according to IndexNow standards
- Integration with Hugo's build process

#### D. Template System
- Use Hugo's templating engine for generating IndexNow files
- Support for custom templates
- Default template that follows IndexNow specifications

### 3. Integration Points

#### A. Hugo Theme Integration
```go
// Example usage in Hugo theme
func (h *HugoIndexNow) GenerateIndexNowFiles() error {
    // Generate IndexNow files based on site content
    return nil
}
```

#### B. Build Process Integration
- Hook into Hugo's build lifecycle
- Automatically generate files during `hugo` command execution
- Support for both development and production builds

### 4. IndexNow File Format
The generated files will follow the IndexNow specification:
```json
{
  "key": "YOUR_API_KEY",
  "url": "https://example.com/page",
  "host": "example.com"
}
```

### 5. Features

#### A. Core Features
1. Automatic generation of IndexNow files for Hugo site content
2. Integration with Hugo's existing configuration system
3. Support for multiple output formats (JSON, etc.)
4. Customizable inclusion/exclusion rules

#### B. Advanced Features
1. URL submission to Bing's IndexNow service (optional)
2. Support for custom page parameters
3. Batch processing of URLs
4. Error handling and logging
5. Configuration validation

### 6. Implementation Approach

#### A. Package Design
- Create a Go package that can be imported into Hugo themes
- Follow Go module conventions
- Provide clear API documentation
- Include examples for theme developers

#### B. Hugo Integration
- Use Hugo's `hugolib` package for site data access
- Implement hooks in the build process
- Support for both single and multi-site configurations

#### C. Configuration Options
```toml
# config.toml example
[indexnow]
  enabled = true
  apiKey = "your-indexnow-api-key"
  outputDir = "indexnow"
  excludePatterns = ["/drafts/", "/private/"]
```

### 7. Usage Examples

#### A. Theme Integration
```go
// In Hugo theme's main.go or similar
import "github.com/yourname/hugo-indexnow"

func init() {
    // Initialize IndexNow package
    indexnow.Init()
}
```

#### B. Template Usage
```html
<!-- In Hugo template -->
{{ $indexnow := indexnow.Generate }}
{{ range $indexnow.Pages }}
  <link rel="alternate" href="{{ .URL }}" hreflang="x-default">
{{ end }}
```

### 8. Testing Strategy

#### A. Unit Tests
- Test configuration loading and validation
- Test file generation logic
- Test edge cases (empty sites, invalid URLs)

#### B. Integration Tests
- Test integration with Hugo's build process
- Test with different Hugo site configurations
- Test with various content types

### 9. Documentation Plan

#### A. User Guide
- Installation instructions
- Configuration examples
- Usage patterns for themes

#### B. Developer Guide
- API documentation
- Contribution guidelines
- Architecture overview

## Technical Considerations

### 1. Compatibility
- Support for Hugo versions 0.80+
- Cross-platform compatibility (Windows, macOS, Linux)
- Integration with Hugo's existing ecosystem

### 2. Performance
- Efficient file generation
- Minimal impact on build times
- Memory usage optimization

### 3. Security
- Secure handling of API keys
- Validation of URLs and content
- Protection against malicious input

## Future Enhancements

1. Support for other search engines (Google, Yahoo)
2. Integration with Hugo's sitemap generation
3. Webhook support for automatic submission
4. Dashboard for monitoring IndexNow submissions
5. Analytics integration to track submission success rates

## Conclusion
This IndexNow package will provide Hugo theme developers with a simple way to generate IndexNow files that can be submitted to Bing search engine, improving SEO and search visibility for Hugo-generated websites.