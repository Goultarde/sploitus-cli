package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/Goultarde/sploitus-cli/pkg/sploitus"
	"github.com/Goultarde/sploitus-cli/pkg/types"
	"github.com/spf13/cobra"
)

var (
	// search command flags
	pageNumber      int
	pageSize        int
	searchType      string
	sortType        string
	searchOutputDir string
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search exploits (with pagination)",
	Long: `Search the Sploitus database for exploits, with pagination.

Examples:
  sploitus search "wordpress"
  sploitus search "cve:2021-44228" --type=cve
  sploitus search "apache" --sort=date --page=2 --size=20
  sploitus search "sql injection" --output=results.json`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		query := strings.Join(args, " ")

		fmt.Printf("Searching for: %q (page: %d, size: %d)\n", query, pageNumber, pageSize)

		var results *types.SearchResponse
		var err error

		if useBrowser {
			fmt.Println("Using browser automation to bypass CloudFlare protection...")

			browser, browserErr := sploitus.NewBrowserSearcher(debugBrowser)
			if browserErr != nil {
				fmt.Fprintf(os.Stderr, "Failed to create browser: %v\n", browserErr)
				os.Exit(1)
			}
			defer browser.Close()

			offset := (pageNumber - 1) * pageSize
			results, err = browser.Search(query, searchType, sortType, offset)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Browser search failed: %v\n", err)
				os.Exit(1)
			}
		} else {
			client, err := createClient()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			pagination := client.NewPaginationHelper(query, searchType, sortType)
			pagination.SetPageSize(pageSize)

			if pageNumber == 1 {
				results, err = pagination.GetFirstPage()
			} else {
				results, err = pagination.GetPage(pageNumber)
			}

			if err != nil {
				fmt.Fprintf(os.Stderr, "Search failed: %v\n", err)
				os.Exit(1)
			}
		}

		if searchOutputDir != "" {
			data, err := json.MarshalIndent(results, "", "  ")
			if err != nil {
				fmt.Fprintf(os.Stderr, "Failed to encode results: %v\n", err)
				os.Exit(1)
			}

			err = os.WriteFile(searchOutputDir, data, 0644)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Failed to write results to file: %v\n", err)
				os.Exit(1)
			}

			fmt.Printf("Results saved to %s\n", searchOutputDir)
			return
		}

		fmt.Println(green(fmt.Sprintf("Found %d exploits (total: %d)", len(results.Exploits), results.ExploitsTotal)) + "\n")
		printResults(results.Exploits)

		if results.ExploitsTotal > pageSize {
			totalPages := (results.ExploitsTotal + pageSize - 1) / pageSize
			fmt.Printf("\nPage %d of %d\n", pageNumber, totalPages)
			if pageNumber < totalPages {
				fmt.Printf("For next page, use: --page=%d\n", pageNumber+1)
			}
		}
	},
}

func init() {
	searchCmd.Flags().IntVarP(&pageNumber, "page", "g", 1, "Page number")
	searchCmd.Flags().IntVarP(&pageSize, "size", "n", 10, "Results per page")
	searchCmd.Flags().StringVarP(&searchType, "type", "t", "", "Search type (cve, title, tag)")
	searchCmd.Flags().StringVarP(&sortType, "sort", "s", "score", "Sort order (score, date)")
	searchCmd.Flags().StringVarP(&searchOutputDir, "output", "o", "", "Output file path")
	searchCmd.Flags().BoolVarP(&useBrowser, "browser", "b", false, "Use browser automation to search")
	searchCmd.Flags().BoolVarP(&debugBrowser, "debug", "d", false, "Debug the browser")
}

// printResults prints search results to the console
func printResults(exploits []types.Exploit) {
	for i, exploit := range exploits {
		fmt.Printf("%s %s\n", bold(fmt.Sprintf("%d.", i+1)), cyan(exploit.Title))
		fmt.Printf("   %s %s\n", dim("ID:"), exploit.ID)
		fmt.Printf("   %s %s\n", dim("Score:"), scoreColor(exploit.Score))
		if exploit.Type != "" {
			fmt.Printf("   %s %s\n", dim("Type:"), exploit.Type)
		}
		if exploit.Published != "" {
			fmt.Printf("   %s %s\n", dim("Published:"), exploit.Published)
		}
		if exploit.Href != "" {
			fmt.Printf("   %s %s\n", dim("URL:"), link(exploit.Href))
		}
		fmt.Println()
	}
}
