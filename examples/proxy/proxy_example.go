package main

import (
	"fmt"
	"log"

	"github.com/scagogogo/sploitus-skills/pkg/sploitus"
)

func main() {
	// Option 1: create a client with a proxy
	proxyURL := "http://localhost:8080" // Change to your proxy server address
	client, err := sploitus.NewClientWithProxy(proxyURL)
	if err != nil {
		log.Fatalf("Failed to create client with proxy: %v", err)
	}

	// Search through the proxy
	results, err := client.Search("CVE-2023-12345", "exploits", "default", 0)
	if err != nil {
		log.Fatalf("Search failed: %v", err)
	}
	fmt.Printf("Found %d exploits using proxy\n", results.ExploitsTotal)

	// Option 2: create a plain client, then set the proxy
	regularClient := sploitus.NewClient()

	// The proxy can be set or changed at any time
	err = regularClient.SetProxy(proxyURL)
	if err != nil {
		log.Fatalf("Failed to set proxy: %v", err)
	}

	// A different proxy can also be used
	// err = regularClient.SetProxy("http://other-proxy:8080")

	// Search with the proxied client
	results, err = regularClient.Search("CVE-2023-67890", "exploits", "default", 0)
	if err != nil {
		log.Fatalf("Search failed: %v", err)
	}
	fmt.Printf("Found %d exploits after setting proxy\n", results.ExploitsTotal)
}
