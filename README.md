# Sploitus Skills

[![Go Version](https://img.shields.io/badge/Go-1.23-blue)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/Goultarde/sploitus-cli)](https://goreportcard.com/report/github.com/Goultarde/sploitus-cli)

A command-line tool and Go library for searching, exporting, and downloading exploit data from the [Sploitus](https://sploitus.com) exploit database. Supports HTTP proxies, browser automation for CloudFlare bypass, pagination, and automatic payload saving with language-aware file extensions.

## Features

- 🔍 Search exploits by keyword, CVE ID, or title
- 📄 Export results to JSON files
- 📑 Auto-paginated listing with `list` command
- 💾 Download exploit source code with `payload` command (auto-detects language extensions)
- 🌐 Browser automation mode to bypass CloudFlare protection
- 🔌 HTTP/HTTPS proxy support (optional)
- 📚 Pagination helper
- 📦 Usable as a Go library or CLI tool

## Installation

### With go install

```bash
go install github.com/Goultarde/sploitus-cli/cmd/sploitus@latest
```

The `sploitus` binary is installed in `$(go env GOPATH)/bin`, which must be in your `PATH`.

### From Source

```bash
git clone https://github.com/Goultarde/sploitus-cli.git
cd sploitus-cli
go build -o sploitus ./cmd/sploitus
```

## Quick Start

```bash
# Search for exploits
./sploitus search "CVE-2023-1234"

# Get all results (auto-paginated)
./sploitus list "wordpress" --max 50 --output results.json

# Download exploit source code
./sploitus payload "log4j" --output=./exploits

# Use browser automation for CloudFlare bypass
./sploitus search "CVE-2023-1234" --browser

# Use a proxy
./sploitus search "CVE-2023-1234" --proxy http://localhost:8080
```

## Commands

### `search` — Search exploits with pagination

```bash
./sploitus search [query] [flags]
```

| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--type` | `-t` | Search type (`cve`, `title`, `tag`) | |
| `--sort` | `-s` | Sort order (`score`, `date`) | `score` |
| `--page` | `-g` | Page number | `1` |
| `--size` | `-n` | Results per page | `10` |
| `--output` | `-o` | Output file path | |
| `--format` | `-F` | Output format (`default`, `json`, `jq`) | `default` |
| `--pretty` | | Pretty-print JSON | |
| `--proxy` | `-p` | HTTP proxy URL | |
| `--browser` | `-b` | Use browser automation | |
| `--debug-browser` | `-d` | Show browser window for debugging | |
| `--cookies` | | Authentication cookies | |

### `list` — Auto-paginated listing of all results

```bash
./sploitus list [query] [flags]
```

| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--type` | `-t` | Search type | |
| `--sort` | `-s` | Sort order | `score` |
| `--output` | `-o` | Output file path | |
| `--max` | `-m` | Maximum results (0 = unlimited) | `0` |
| `--browser` | `-b` | Use browser automation | |
| `--proxy` | `-p` | HTTP proxy URL | |

### `payload` — Search and download exploit source code

```bash
./sploitus payload [query] [flags]
```

| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--type` | `-t` | Search type | |
| `--sort` | `-s` | Sort order | `score` |
| `--max` | `-m` | Maximum results | `0` |
| `--output` | `-o` | Output directory | `./payloads/<query>` |
| `--naming` | `-n` | File naming (`id`, `title`, `both`) | `id` |
| `--browser` | `-b` | Use browser automation | |
| `--proxy` | `-p` | HTTP proxy URL | |

**Payload Features:**
- Automatically selects file extensions based on exploit language (`.py`, `.js`, `.java`, `.go`, `.rb`, `.sh`, `.php`, `.rs`, `.ts`, etc.)
- Falls back to `.txt` for unknown languages
- Adds exploit metadata (title, ID, score, URL) as file header comments
- Uses language-appropriate comment syntax (`#` for Python, `//` for Go/JS, `<!--` for HTML)
- Includes exploit source code when available

### `version` — Display version information

```bash
./sploitus version
```

## Go Library Usage

```go
package main

import (
	"fmt"
	"log"

	"github.com/Goultarde/sploitus-cli/pkg/sploitus"
)

func main() {
	// Create a new client (no proxy by default)
	client := sploitus.NewClient()

	// Perform a search
	response, err := client.Search("CVE-2023-1234", "exploits", "default", 0)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	fmt.Printf("Found %d results\n", response.ExploitsTotal)
	for i, exploit := range response.Exploits {
		fmt.Printf("%d. %s (Score: %.1f)\n", i+1, exploit.Title, exploit.Score)
	}

	// Export to JSON
	outputPath := "results.json"
	if err := sploitus.ExportJSON(response, outputPath); err != nil {
		log.Fatalf("Failed to save results: %v", err)
	}
	fmt.Printf("Results saved to %s\n", outputPath)
}
```

### Pagination

```go
client := sploitus.NewClient()

// Pagination helper
paginator := client.NewPaginationHelper("CVE-2023", "exploits", "default")
paginator.SetPageSize(10)

// Get first page
firstPage, err := paginator.GetFirstPage()
if err != nil {
	log.Fatalf("GetFirstPage failed: %v", err)
}

// Iterate pages
for paginator.HasMore() {
	nextPage, err := paginator.GetNextPage()
	// Process results...
}

// Get all results at once
allResults, err := paginator.GetAllResults()
```

### HTTP Proxy

```go
// Method 1: Create client with proxy
client, err := sploitus.NewClientWithProxy("http://localhost:8080")

// Method 2: Set proxy on existing client
client := sploitus.NewClient()
err := client.SetProxy("http://localhost:8080")
```

### Browser Automation

```go
browser, err := sploitus.NewBrowserSearcher(false) // false = headless mode
defer browser.Close()
results, err := browser.Search("CVE-2023-1234", "exploits", "default", 0)
```

### Get Exploit Detail

```go
detail, err := client.GetExploitDetail("0147E6AA-6963-51CE-90F9-420346FA917B")
if err != nil {
	log.Fatalf("Failed to get exploit detail: %v", err)
}
fmt.Printf("Title: %s, Score: %.1f\n", detail.Title, detail.Score)
```

## Examples

Complete runnable examples are available in the [examples](examples/) directory:

- [Simple Search](examples/simple_search.go) — Basic search and JSON export
- [Proxy Usage](examples/proxy/proxy_example.go) — HTTP proxy examples
- [Pagination](examples/pagination/pagination_example.go) — Full pagination workflows

## Test Coverage

The project aims for **100% test coverage** of non-browser code. Browser automation tests require a real browser environment and are excluded from automatic coverage runs.

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## License

[MIT License](LICENSE)

