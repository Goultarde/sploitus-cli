package main

import (
	"fmt"
	"os"

	"github.com/scagogogo/sploitus-skills/pkg/sploitus"
	"github.com/spf13/cobra"
)

var (
	// Global flags
	proxyURL     string
	outputFormat string
	prettyPrint  bool
	cookiesStr   string // Authentication cookies
	useBrowser   bool   // Use browser automation
	debugBrowser bool   // Enable browser debug mode
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "sploitus",
	Short: "Sploitus Crawler - search and export the Sploitus exploit database",
	Long: `Sploitus Crawler is a command-line tool to search and export exploit data from the Sploitus database.
It provides a command-line interface and can also be used as a Go library.

Available commands:
  search      Search exploits (with pagination)
  list        List search results (fetches all pages automatically)
  payload     Search and save exploits to a local folder
  version     Show version information`,
	Run: func(cmd *cobra.Command, args []string) {
		// Show help when no subcommand is given
		cmd.Help()
	},
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&proxyURL, "proxy", "p", "", "HTTP proxy URL (e.g. http://localhost:8080)")
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "format", "F", "default", "Output format (default, json, jq)")
	rootCmd.PersistentFlags().BoolVar(&prettyPrint, "pretty", false, "Pretty-print JSON output")
	rootCmd.PersistentFlags().StringVar(&cookiesStr, "cookies", "", "Authentication cookie string (copied from your browser)")
	rootCmd.PersistentFlags().BoolVar(&useBrowser, "browser", false, "Use an automated browser to bypass CloudFlare protection")
	rootCmd.PersistentFlags().BoolVar(&debugBrowser, "debug-browser", false, "Enable browser debug mode (show the browser window)")

	rootCmd.AddCommand(searchCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(payloadCmd)
	rootCmd.AddCommand(versionCmd)
}

// createClient builds a new client, honoring the proxy and cookie settings
func createClient() (*sploitus.Client, error) {
	var client *sploitus.Client
	var err error

	if proxyURL != "" {
		client, err = sploitus.NewClientWithProxy(proxyURL)
		if err != nil {
			return nil, fmt.Errorf("failed to create client with proxy: %w", err)
		}
	} else {
		client = sploitus.NewClient()
	}

	if cookiesStr != "" {
		if err := client.SetCookies(cookiesStr); err != nil {
			return nil, fmt.Errorf("failed to set cookies: %w", err)
		}
	}

	return client, nil
}
