# Hugo IndexNow Package

A Hugo package that generates IndexNow files for better Bing search engine support.

## Overview

This package provides Hugo themes with the capability to generate IndexNow files that can be submitted to Bing's IndexNow service. IndexNow is a service that allows website owners to submit URLs to search engines quickly and easily, improving SEO and search visibility.

## Features

- Automatically generates IndexNow JSON files for Hugo site content
- Integrates seamlessly with Hugo's build process
- Supports configuration through Hugo's config file
- Customizable inclusion/exclusion rules
- Support for custom page parameters
- Easy integration into existing Hugo themes

## Installation

### For Hugo Themes

Add this package to your Hugo theme by including it as a dependency:

```bash
go get github.com/yourname/hugo-indexnow
```

Or if using Go modules, add to your `go.mod` file:
```
require github.com/yourname/hugo-indexnow v0.1.0
```

## Configuration

Add the following configuration to your Hugo site's config file:

### TOML format (`config.toml`)
```toml
[indexnow]
  enabled = true
  apiKey = "your-indexnow-api-key"
  outputDir = "indexnow"
  excludePatterns = ["/drafts/", "/private/"]
```

### YAML format (`config.yaml`)
```yaml
indexnow:
  enabled: true
  apiKey: "your-indexnow-api-key"
  outputDir: "indexnow"
  excludePatterns:
    - "/drafts/"
    - "/private/"
```

## Usage in Themes

In your Hugo theme's Go code:

```go
import "github.com/yourname/hugo-indexnow/indexnow/pkg"

// Initialize IndexNow package
indexnowCfg := indexnow.LoadConfig(hugoConfig)
indexnowPkg := indexnow.NewIndexNow(indexnowCfg, fs)

// Initialize the package
indexnowPkg.Init()

// Generate IndexNow files during site build
indexnowPkg.GenerateIndexNowFiles(site)
```

## Page Parameters

You can control IndexNow inclusion on a per-page basis using page parameters:

```yaml
---
title: "My Page"
indexnow: true
---
```

Set `indexnow: false` to exclude a specific page from IndexNow.

## Output Format

The package generates an `indexnow.json` file with the following structure:

```json
[
  {
    "key": "YOUR_API_KEY",
    "url": "https://example.com/page",
    "host": "example.com"
  },
  {
    "key": "YOUR_API_KEY", 
    "url": "https://example.com/another-page",
    "host": "example.com"
  }
]
```

## Integration with Hugo Build Process

The package integrates with Hugo's build lifecycle and automatically generates IndexNow files when you run:

```bash
hugo
```

## Testing

This project includes unit tests that can be run using:

```bash
cd indexnow
go test ./...
```

A GitHub Actions workflow is included to automatically run tests on every push and pull request.

## Contributing

Contributions are welcome! Please submit issues and pull requests to the GitHub repository.

## License

MIT License - see the LICENSE file for details.

## SonarQube Configuration

This project includes a `sonar-project.properties` file that can be used to analyze the code with SonarQube Cloud. The configuration:
- Analyzes source code in `indexnow/cmd` and `indexnow/pkg` directories
- Excludes test files, vendor directories, and node_modules
- Uses standard Go analysis settings
- Is optimized for the project's structure

To use this configuration with SonarQube Cloud:
1. Place the `sonar-project.properties` file in your repository root
2. Run SonarScanner CLI to analyze the code