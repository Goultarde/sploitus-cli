package main

import (
	"fmt"
	"log"

	"github.com/scagogogo/sploitus-skills/pkg/sploitus"
	"github.com/scagogogo/sploitus-skills/pkg/types"
)

func main() {
	// Create the client
	client := sploitus.NewClient()

	// Create the pagination helper
	paginator := client.NewPaginationHelper("CVE-2023", "exploits", "default")

	// Show 10 results per page
	paginator.SetPageSize(10)

	// Get the first page of results
	firstPage, err := paginator.GetFirstPage()
	if err != nil {
		log.Fatalf("Failed to get first page: %v", err)
	}

	// Show result info
	fmt.Println("===== Page 1 =====")
	fmt.Println(paginator.GetPageInfo())
	fmt.Printf("Number of results: %d\n", len(firstPage.Exploits))
	for i, exploit := range firstPage.Exploits {
		fmt.Printf("%d. %s (Score: %.1f)\n", i+1, exploit.Title, exploit.Score)
	}

	// Get the next page
	if paginator.HasMore() {
		nextPage, err := paginator.GetNextPage()
		if err != nil {
			log.Fatalf("Failed to get next page: %v", err)
		}

		fmt.Println("\n===== Page 2 =====")
		fmt.Println(paginator.GetPageInfo())
		fmt.Printf("Number of results: %d\n", len(nextPage.Exploits))
		for i, exploit := range nextPage.Exploits {
			fmt.Printf("%d. %s (Score: %.1f)\n", i+1, exploit.Title, exploit.Score)
		}
	}

	// Get a specific page
	page3, err := paginator.GetPage(3)
	if err != nil {
		log.Fatalf("Failed to get page 3: %v", err)
	}

	fmt.Println("\n===== Page 3 =====")
	fmt.Println(paginator.GetPageInfo())
	fmt.Printf("Number of results: %d\n", len(page3.Exploits))

	// Get the total page count
	totalPages, err := paginator.GetTotalPages()
	if err != nil {
		log.Fatalf("Failed to get total pages: %v", err)
	}
	fmt.Printf("\nTotal: %d pages of results\n", totalPages)

	// EnPaginationHelper behaves the same as PaginationHelper
	fmt.Println("\n===== English Pagination =====")
	enPaginator := client.NewEnPaginationHelper("CVE-2023", "exploits", "default")
	enPaginator.SetPageSize(10)

	enFirstPage, err := enPaginator.GetFirstPage()
	if err != nil {
		log.Fatalf("Failed to get first page: %v", err)
	}

	fmt.Println(enPaginator.GetPageInfo())
	fmt.Printf("Number of results: %d\n", len(enFirstPage.Exploits))

	// Advanced usage: fetch several pages (use with care, there may be a lot of data)
	fmt.Println("\n===== Partial fetch example =====")
	// New paginator with a small page size for the demo
	demoPageSize := 5
	paginator = client.NewPaginationHelper("CVE-2023-1234", "exploits", "default")
	paginator.SetPageSize(demoPageSize)

	// Browse the first 3 pages
	var allResults []string
	for i := 0; i < 3; i++ {
		if !paginator.HasMore() {
			break
		}

		var page *types.SearchResponse
		if i == 0 {
			page, err = paginator.GetFirstPage()
		} else {
			page, err = paginator.GetNextPage()
		}

		if err != nil {
			log.Fatalf("Failed to get page: %v", err)
		}

		fmt.Printf("--- Page %d ---\n", paginator.GetCurrentPage())

		if len(page.Exploits) == 0 {
			fmt.Println("No more results")
			break
		}

		for _, exploit := range page.Exploits {
			allResults = append(allResults, exploit.Title)
		}
	}

	fmt.Printf("\nCollected %d results\n", len(allResults))
}
