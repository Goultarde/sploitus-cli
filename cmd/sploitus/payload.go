package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/scagogogo/sploitus-skills/pkg/sploitus"
	"github.com/scagogogo/sploitus-skills/pkg/types"
	"github.com/spf13/cobra"
)

var (
	// payload command flags
	payloadSearchType string
	payloadSortType   string
	payloadMaxResults int
	payloadOutputDir  string
	payloadNaming     string // Naming format: id (exploit ID), title, both
)

var payloadCmd = &cobra.Command{
	Use:   "payload [query]",
	Short: "Search and save exploit code",
	Long: `Search exploit code by keyword and save the results to a local folder.
	This command fetches every matching result and creates one file per result; the file extension is chosen from the exploit's language.
	Result metadata (title, score, URL, etc.) is added as a comment at the top of each file.

	Examples:
		 sploitus payload "wordpress"
		 sploitus payload "cve:2021-44228" --type=cve --output=./exploits
		 sploitus payload "sql injection" --max=50 --naming=title
		 sploitus payload "log4j" --sort=date --naming=both
		 sploitus payload "CVE-2023-xxx" --browser --output=./output`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		query := strings.Join(args, " ")

		// First search, to get the first page of results
		var firstPage *types.SearchResponse
		var err error

		if useBrowser {
			fmt.Println("Using browser automation to bypass CloudFlare protection...")

			browser, browserErr := sploitus.NewBrowserSearcher(debugBrowser)
			if browserErr != nil {
				fmt.Fprintf(os.Stderr, "Failed to create browser: %v\n", browserErr)
				os.Exit(1)
			}
			defer browser.Close()

			firstPage, err = browser.Search(query, payloadSearchType, payloadSortType, 0)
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

			pagination := client.NewPaginationHelper(query, payloadSearchType, payloadSortType)

			fmt.Printf("Searching for exploit code: %q (type: %s, sort: %s)\n",
				query, payloadSearchType, payloadSortType)
			fmt.Println("Fetching matching results, please wait...")

			// Fetch the first page to learn the total count
			firstPage, err = pagination.GetFirstPage()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Search failed: %v\n", err)
				os.Exit(1)
			}
		}

		totalItems := firstPage.ExploitsTotal

		fmt.Printf("Found %d exploit(s)\n", totalItems)

		if totalItems == 0 {
			fmt.Println("No results found")
			return
		}

		limitedResults := totalItems
		if payloadMaxResults > 0 && payloadMaxResults < totalItems {
			limitedResults = payloadMaxResults
			fmt.Printf("Will only fetch the first %d results\n", limitedResults)
		}

		var allExploits []types.Exploit
		allExploits = append(allExploits, firstPage.Exploits...)

		// In browser mode the first page already holds every result;
		// in API mode, walk the remaining pages
		if !useBrowser {
			fmt.Print("Fetching results: ")
			currentPage := 1
			fmt.Printf("%d ", currentPage)

			client, _ := createClient()
			pagination := client.NewPaginationHelper(query, payloadSearchType, payloadSortType)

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

				if payloadMaxResults > 0 && len(allExploits) >= payloadMaxResults {
					allExploits = allExploits[:payloadMaxResults]
					break
				}

				currentPage++
				fmt.Printf("%d ", currentPage)
			}

			fmt.Println("\nFetching completed")
		}

		if payloadOutputDir == "" {
			payloadOutputDir = filepath.Join("payloads", sanitizeFilename(query))
		}

		err = os.MkdirAll(payloadOutputDir, 0755)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to create output directory: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Saving %d exploits to %s...\n", len(allExploits), payloadOutputDir)
		savedCount := 0

		for _, exploit := range allExploits {
			// To enrich each exploit, an extra API call could go here,
			// e.g. exploit = client.GetExploitDetail(exploit.ID)

			fileName, fileContent, err := prepareExploitFile(exploit)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Failed to process %s: %v\n", fileName, err)
				continue
			}

			filePath := filepath.Join(payloadOutputDir, fileName)

			err = os.WriteFile(filePath, []byte(fileContent), 0644)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Failed to save %s: %v\n", fileName, err)
				continue
			}
			savedCount++
		}

		fmt.Printf("Completed! Successfully saved %d/%d exploits\n", savedCount, len(allExploits))
		fmt.Printf("Exploits saved to: %s\n", payloadOutputDir)
	},
}

func init() {
	payloadCmd.Flags().StringVarP(&payloadSearchType, "type", "t", "", "Search type (cve, title, tag)")
	payloadCmd.Flags().StringVarP(&payloadSortType, "sort", "s", "score", "Sort order (score, date)")
	payloadCmd.Flags().IntVarP(&payloadMaxResults, "max", "m", 0, "Maximum number of results (0 means no limit)")
	payloadCmd.Flags().StringVarP(&payloadOutputDir, "output", "o", "", "Output directory (default: ./payloads/<query>)")
	payloadCmd.Flags().StringVarP(&payloadNaming, "naming", "n", "id", "File naming scheme (id, title, both)")
	payloadCmd.Flags().BoolVarP(&useBrowser, "browser", "b", false, "Use an automated browser to bypass CloudFlare protection")
	payloadCmd.Flags().BoolVarP(&debugBrowser, "debug-browser", "d", false, "Enable browser debug mode (show the browser window)")
}

// getFileExtension picks the file extension from the exploit's language
func getFileExtension(language string) string {
	language = strings.ToLower(language)
	switch language {
	case "python", "py":
		return ".py"
	case "javascript", "js":
		return ".js"
	case "java":
		return ".java"
	case "php":
		return ".php"
	case "ruby", "rb":
		return ".rb"
	case "perl", "pl":
		return ".pl"
	case "bash", "shell", "sh":
		return ".sh"
	case "c":
		return ".c"
	case "c++", "cpp":
		return ".cpp"
	case "c#", "csharp":
		return ".cs"
	case "go", "golang":
		return ".go"
	case "powershell", "ps1":
		return ".ps1"
	case "sql":
		return ".sql"
	case "html":
		return ".html"
	case "xml":
		return ".xml"
	case "rust":
		return ".rs"
	case "swift":
		return ".swift"
	case "kotlin":
		return ".kt"
	case "typescript", "ts":
		return ".ts"
	default:
		return ".txt"
	}
}

// getCommentSymbol returns the comment marker for a language
func getCommentSymbol(language string) string {
	language = strings.ToLower(language)
	switch language {
	case "python", "py", "ruby", "rb", "perl", "pl", "bash", "shell", "sh", "powershell", "ps1":
		return "#"
	case "javascript", "js", "java", "c", "c++", "cpp", "c#", "csharp", "go", "golang", "php", "swift", "kotlin", "typescript", "ts", "rust":
		return "//"
	case "html", "xml":
		return "<!--"
	case "sql":
		return "--"
	default:
		return "#"
	}
}

// getCommentEndSymbol returns the closing comment marker for a language, if any
func getCommentEndSymbol(language string) string {
	language = strings.ToLower(language)
	if language == "html" || language == "xml" {
		return "-->"
	}
	return ""
}

// prepareExploitFile builds the file name and content for an exploit
func prepareExploitFile(exploit types.Exploit) (string, string, error) {
	timestamp := time.Now().Format("20060102_150405")
	var baseName string

	switch payloadNaming {
	case "title":
		baseName = sanitizeFilename(exploit.Title)
	case "both":
		if exploit.ID != "" {
			baseName = sanitizeFilename(exploit.ID + "_" + exploit.Title)
		} else {
			baseName = sanitizeFilename(exploit.Title)
		}
	case "id", "":
		fallthrough
	default:
		if exploit.ID != "" {
			baseName = sanitizeFilename(exploit.ID)
		} else {
			baseName = sanitizeFilename(exploit.Title)
		}
	}

	extension := getFileExtension(exploit.Language)
	fileName := fmt.Sprintf("%s_%s%s", baseName, timestamp, extension)

	commentSymbol := getCommentSymbol(exploit.Language)
	commentEndSymbol := getCommentEndSymbol(exploit.Language)

	// File content starts with a metadata comment block
	var contentBuilder strings.Builder

	if commentEndSymbol != "" { // Languages like HTML need a closing marker
		contentBuilder.WriteString(commentSymbol + "\n")
	}

	var detailURL string
	if exploit.ID != "" {
		// Use the full ID, prefix included
		detailURL = fmt.Sprintf("https://sploitus.com/exploit?id=%s", exploit.ID)
	}

	contentBuilder.WriteString(commentSymbol + " Title: " + exploit.Title + "\n")
	if exploit.ID != "" {
		contentBuilder.WriteString(commentSymbol + " Sploitus Detail URL: " + detailURL + "\n")
	}
	if exploit.Score > 0 {
		contentBuilder.WriteString(commentSymbol + fmt.Sprintf(" Score: %.1f\n", exploit.Score))
	}
	if exploit.Published != "" {
		contentBuilder.WriteString(commentSymbol + " Published: " + exploit.Published + "\n")
	}
	if exploit.Href != "" {
		contentBuilder.WriteString(commentSymbol + " URL: " + exploit.Href + "\n")
	}
	if exploit.Type != "" {
		contentBuilder.WriteString(commentSymbol + " Type: " + exploit.Type + "\n")
	}
	if exploit.Language != "" {
		contentBuilder.WriteString(commentSymbol + " Language: " + exploit.Language + "\n")
	}

	contentBuilder.WriteString(commentSymbol + " " + strings.Repeat("-", 50) + "\n")
	contentBuilder.WriteString(commentSymbol + " Exploit code below\n")
	contentBuilder.WriteString(commentSymbol + " " + strings.Repeat("-", 50) + "\n")

	if commentEndSymbol != "" {
		contentBuilder.WriteString(commentEndSymbol + "\n\n")
	} else {
		contentBuilder.WriteString("\n")
	}

	if exploit.Source != "" {
		contentBuilder.WriteString(exploit.Source)
	} else {
		contentBuilder.WriteString(commentSymbol + " Note: No source code provided for this exploit\n")
		contentBuilder.WriteString(commentSymbol + " Please visit the URL above for more information\n")
	}

	return fileName, contentBuilder.String(), nil
}

// sanitizeFilename replaces characters that are invalid in file names
func sanitizeFilename(input string) string {
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
		" ", "_",
	)

	// Collapse consecutive underscores into one
	result := replacer.Replace(input)
	for strings.Contains(result, "__") {
		result = strings.ReplaceAll(result, "__", "_")
	}

	// Cap the length to avoid overly long file names
	maxLength := 100
	if len(result) > maxLength {
		result = result[:maxLength]
	}

	return result
}
