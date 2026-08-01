# Hugo IndexNow Package

A Hugo package that generates IndexNow files for better Bing search engine support.

## Project Structure

```
indexnow/
├── cmd/
│   └── indexnow/
│       └── main.go     # CLI entry point
├── pkg/
│   ├── indexnow.go     # Main package with core functionality
│   ├── config.go       # Configuration handling
│   ├── generator.go    # File generation logic
│   └── tests/          # Unit tests
│       ├── indexnow_test.go
│       └── generator_test.go
├── go.mod              # Go module definition
└── README.md           # This file
```

## Features

- Automatically generates IndexNow JSON files for Hugo site content
- Integrates seamlessly with Hugo's build process
- Supports configuration through Hugo's config file
- Customizable inclusion/exclusion rules
- Support for custom page parameters
- Easy integration into existing Hugo themes

## Installation

```bash
go get github.com/yourname/hugo-indexnow
```

## Usage

### Command Line Interface

```bash
# Generate IndexNow files
indexnow generate

# Show help
indexnow help
```

### In Hugo Themes

```go
import "github.com/yourname/hugo-indexnow/indexnow/pkg"

// Load configuration
indexnowCfg := indexnow.LoadConfig(hugoConfig)
indexnowPkg := indexnow.NewIndexNow(indexnowCfg, fs)

// Initialize and generate files
indexnowPkg.Init()
indexnowPkg.GenerateIndexNowFiles(site)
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

## Page Parameters

You can control IndexNow inclusion on a per-page basis using page parameters:

```yaml
---
title: "My Page"
indexnow: true
---
```

Set `indexnow: false` to exclude a specific page from IndexNow.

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

This package includes a `sonar-project.properties` file that can be used to analyze the code with SonarQube Cloud. The configuration:
- Analyzes source code in `indexnow/cmd` and `indexnow/pkg` directories
- Excludes test files, vendor directories, and node_modules
- Uses standard Go analysis settings
- Is optimized for the project's structure

To use this configuration with SonarQube Cloud:
1. Place the `sonar-project.properties` file in your repository root
2. Run SonarScanner CLI to analyze the code