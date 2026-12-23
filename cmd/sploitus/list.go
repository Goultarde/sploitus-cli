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
	// list command flags
	listSearchType string
	listSortType   string
	listOutputPath string
	listMaxResults int
)

var listCmd = &cobra.Command{
	Use:   "list [query]",
	Short: "Fetch all results for a query",
	Long: `Search the Sploitus database and fetch every matching exploit, handling pagination automatically.
This command walks through all pages to collect every matching result.

Examples:
  sploitus list "wordpress"
  sploitus list "cve:2021-44228" --type=cve
  sploitus list "apache" --sort=date --output=all_results.json
  sploitus list "sql injection" --max=100`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		query := strings.Join(args, " ")

		var results *types.SearchResponse
		var err error

		fmt.Printf("Searching: %q (type: %s, sort: %s)\n",
			query, listSearchType, listSortType)
		fmt.Println("Auto-fetching all results, please wait...")

		if useBrowser {
			fmt.Println("Using browser automation to bypass CloudFlare protection...")

			browser, browserErr := sploitus.NewBrowserSearcher(debugBrowser)
			if browserErr != nil {
				fmt.Fprintf(os.Stderr, "Failed to create browser: %v\n", browserErr)
				os.Exit(1)
			}
			defer browser.Close()

			results, err = browser.Search(query, listSearchType, listSortType, 0)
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

			pagination := client.NewPaginationHelper(query, listSearchType, listSortType)

			// Fetch the first page to learn the total count
			results, err = pagination.GetFirstPage()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Search failed: %v\n", err)
				os.Exit(1)
			}
		}

		totalItems := results.ExploitsTotal

		if useBrowser {
			// In browser mode all results are already fetched
			fmt.Printf("Found %d records\n", totalItems)
		} else {
			// In API mode, compute the total page count
			client, _ := createClient()
			pagination := client.NewPaginationHelper(query, listSearchType, listSortType)
			totalPages, _ := pagination.GetTotalPages()

			fmt.Printf("Found %d records (total %d pages)\n", totalItems, totalPages)
		}

		if totalItems == 0 {
			fmt.Println("No results found")
			return
		}

		var allExploits []types.Exploit
		allExploits = append(allExploits, results.Exploits...)

		limitedResults := totalItems
		if listMaxResults > 0 && listMaxResults < totalItems {
			limitedResults = listMaxResults
			fmt.Printf("Will only fetch the first %d results\n", limitedResults)
		}

		if !useBrowser {
			// Only API mode needs to fetch the remaining pages; the first one is already here
			fmt.Print("Fetching results: ")
			currentPage := 1
			fmt.Printf("%d ", currentPage)

			client, _ := createClient()
			pagination := client.NewPaginationHelper(query, listSearchType, listSortType)

			for len(allExploits) < limitedResults && pagination.HasMore() {
				nextPage, err := pagination.GetNextPage()
				if err != nil {
					fmt.Fprintf(os.Stderr, "\nFailed to get next page: %v\n", err)
					break
				}

				if len(nextPage.Exploits) == 0 {
					break
				}

				allExploits = append(allExploits, nextPage.Exploits...)

				if listMaxResults > 0 && len(allExploits) >= listMaxResults {
					allExploits = allExploits[:listMaxResults]
					break
				}

				currentPage++
				fmt.Printf("%d ", currentPage)
			}

			fmt.Println("\nFetching completed")
		}

		completeResults := &types.SearchResponse{
			Exploits:      allExploits,
			ExploitsTotal: len(allExploits),
		}

		if listOutputPath != "" {
			saveToFile(completeResults, listOutputPath)
			fmt.Printf("Saved %d results to %s\n", len(allExploits), listOutputPath)
		} else {
			fmt.Printf("\nRetrieved %d result summaries:\n", len(allExploits))
			for i, exploit := range allExploits {
				fmt.Printf("%s %s %s\n", bold(fmt.Sprintf("%d.", i+1)), cyan(exploit.Title),
					dim("(Score: ")+scoreColor(exploit.Score)+dim(", Type: "+exploit.Type+")"))
				if exploit.Href != "" {
					fmt.Printf("   %s\n", link(exploit.Href))
				}
			}
			fmt.Println("\nUse the --output parameter to save full results to a file")
		}
	},
}

func init() {
	listCmd.Flags().StringVarP(&listSearchType, "type", "t", "", "Search type (cve, title, tag)")
	listCmd.Flags().StringVarP(&listSortType, "sort", "s", "score", "Sort order (score, date)")
	listCmd.Flags().StringVarP(&listOutputPath, "output", "o", "", "Output file path")
	listCmd.Flags().IntVarP(&listMaxResults, "max", "m", 0, "Maximum number of results (0 means no limit)")
	listCmd.Flags().BoolVarP(&useBrowser, "browser", "b", false, "Use browser automation to search")
	listCmd.Flags().BoolVarP(&debugBrowser, "debug", "d", false, "Debug the browser")
}

// saveToFile writes the results to a JSON file
func saveToFile(results *types.SearchResponse, path string) error {
	var data []byte
	var err error

	if prettyPrint {
		data, err = json.MarshalIndent(results, "", "  ")
	} else {
		data, err = json.Marshal(results)
	}

	if err != nil {
		return fmt.Errorf("JSON serialization failed: %w", err)
	}

	err = os.WriteFile(path, data, 0644)
	if err != nil {
		return fmt.Errorf("Failed to write to file: %w", err)
	}

	return nil
}
