# Using SonarQube with Hugo IndexNow

## Overview

This project includes a `sonar-project.properties` file that enables SonarQube analysis for the Hugo IndexNow package. This configuration is optimized for Go projects and excludes test files and dependencies.

## How to Use

### 1. Prerequisites
- Install [SonarScanner CLI](https://docs.sonarqube.org/latest/analysis/scan/sonarscanner/)
- Have a SonarQube Cloud account or local SonarQube instance

### 2. Running Analysis
From your repository root, run:
```bash
sonar-scanner
```

### 3. Configuration Details
The `sonar-project.properties` file configures:
- **Project Key**: `hugo-indexnow`
- **Project Name**: `Hugo IndexNow Package`
- **Source Directories**: `indexnow/cmd`, `indexnow/pkg`
- **Test Directories**: `indexnow/pkg/tests`
- **Exclusions**: Test files, vendor directories, node_modules
- **Language**: Go (version 1.21)

## Integration with CI/CD

The project already includes a GitHub Actions workflow for testing (`go-test.yml`). You can integrate SonarQube analysis by:
1. Adding SonarScanner installation to your workflow
2. Running `sonar-scanner` after tests complete
3. Setting appropriate SonarQube server and token environment variables

## Customization

You can modify the `sonar-project.properties` file to:
- Change project key or name
- Add additional source directories
- Modify exclusions
- Adjust Go version settings