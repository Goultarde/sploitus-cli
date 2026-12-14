package sploitus

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/scagogogo/sploitus-skills/pkg/types"
)

func TestPaginationHelper(t *testing.T) {
	// Test data
	totalItems := 57   // total items
	pageSize := 10     // page size
	expectedPages := 6 // expected total pages (rounded up)

	// Mock server handling pagination requests
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Parse the request body
		var query types.SearchQuery
		err := json.NewDecoder(r.Body).Decode(&query)
		if err != nil {
			t.Errorf("failed to parse request body: %v", err)
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		// Read the offset
		offset := query.Offset

		// Number of results this page should return
		itemsInPage := pageSize
		if offset+pageSize > totalItems {
			itemsInPage = totalItems - offset
			if itemsInPage < 0 {
				itemsInPage = 0
			}
		}

		// Build the mock response
		exploits := make([]types.Exploit, itemsInPage)
		for i := 0; i < itemsInPage; i++ {
			itemIndex := offset + i
			exploits[i] = types.Exploit{
				Title:     "Test exploit " + strconv.Itoa(itemIndex),
				Score:     7.5,
				Href:      "https://example.com/" + strconv.Itoa(itemIndex),
				Type:      "test",
				Published: "2023-01-01",
				ID:        "TEST-" + strconv.Itoa(itemIndex),
				Source:    "test-source",
				Language:  "test",
			}
		}

		response := types.SearchResponse{
			Exploits:      exploits,
			ExploitsTotal: totalItems,
		}

		// Return the JSON response
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Create the client and pagination helper
	client := NewClient()
	client.BaseURL = server.URL

	paginator := client.NewPaginationHelper("test query", "exploits", "default")
	paginator.SetPageSize(pageSize)

	// Test GetFirstPage
	firstPage, err := paginator.GetFirstPage()
	if err != nil {
		t.Fatalf("GetFirstPage failed: %v", err)
	}

	if len(firstPage.Exploits) != pageSize {
		t.Errorf("first page should have %d results, got %d", pageSize, len(firstPage.Exploits))
	}

	if firstPage.ExploitsTotal != totalItems {
		t.Errorf("total items should be %d, got %d", totalItems, firstPage.ExploitsTotal)
	}

	// Test GetNextPage
	secondPage, err := paginator.GetNextPage()
	if err != nil {
		t.Fatalf("GetNextPage failed: %v", err)
	}

	if len(secondPage.Exploits) != pageSize {
		t.Errorf("second page should have %d results, got %d", pageSize, len(secondPage.Exploits))
	}

	if paginator.GetCurrentPosition() != pageSize {
		t.Errorf("current position should be %d, got %d", pageSize, paginator.GetCurrentPosition())
	}

	// Test GetPage
	thirdPage, err := paginator.GetPage(3)
	if err != nil {
		t.Fatalf("GetPage failed: %v", err)
	}

	if len(thirdPage.Exploits) != pageSize {
		t.Errorf("third page should have %d results, got %d", pageSize, len(thirdPage.Exploits))
	}

	if paginator.GetCurrentPosition() != pageSize*2 {
		t.Errorf("current position should be %d, got %d", pageSize*2, paginator.GetCurrentPosition())
	}

	// Test GetPage on the last page
	lastPage, err := paginator.GetPage(6)
	if err != nil {
		t.Fatalf("GetPage failed: %v", err)
	}

	expectedLastPageItems := totalItems - pageSize*5
	if len(lastPage.Exploits) != expectedLastPageItems {
		t.Errorf("last page should have %d results, got %d", expectedLastPageItems, len(lastPage.Exploits))
	}

	// Test a page out of range
	tooFarPage, err := paginator.GetPage(7)
	if err != nil {
		t.Fatalf("GetPage failed: %v", err)
	}

	if len(tooFarPage.Exploits) != 0 {
		t.Errorf("out-of-range page should have 0 results, got %d", len(tooFarPage.Exploits))
	}

	// Test GetTotalPages
	totalPages, err := paginator.GetTotalPages()
	if err != nil {
		t.Fatalf("GetTotalPages failed: %v", err)
	}

	if totalPages != expectedPages {
		t.Errorf("total pages should be %d, got %d", expectedPages, totalPages)
	}

	// Test Reset
	paginator.Reset()
	if paginator.GetCurrentPosition() != 0 {
		t.Errorf("current position should be 0 after Reset, got %d", paginator.GetCurrentPosition())
	}

	// Test page info
	pageInfo := paginator.GetPageInfo()
	if pageInfo == "" {
		t.Error("GetPageInfo should not return an empty string")
	}

	// Test fetching all results
	allResults, err := paginator.GetAllResults()
	if err != nil {
		t.Fatalf("GetAllResults failed: %v", err)
	}

	if len(allResults) != totalItems {
		t.Errorf("all results should have %d items, got %d", totalItems, len(allResults))
	}
}

func TestEnPaginationHelper(t *testing.T) {
	// Test data
	totalItems := 37   // total items
	pageSize := 5      // page size
	expectedPages := 8 // expected total pages (rounded up)

	// Mock server handling pagination requests
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Parse the request body
		var query types.SearchQuery
		err := json.NewDecoder(r.Body).Decode(&query)
		if err != nil {
			t.Errorf("Failed to parse request body: %v", err)
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		// Read the offset
		offset := query.Offset

		// Number of results this page should return
		itemsInPage := pageSize
		if offset+pageSize > totalItems {
			itemsInPage = totalItems - offset
			if itemsInPage < 0 {
				itemsInPage = 0
			}
		}

		// Build the mock response
		exploits := make([]types.Exploit, itemsInPage)
		for i := 0; i < itemsInPage; i++ {
			itemIndex := offset + i
			exploits[i] = types.Exploit{
				Title:     "Test Exploit " + strconv.Itoa(itemIndex),
				Score:     8.5,
				Href:      "https://example.com/" + strconv.Itoa(itemIndex),
				Type:      "test",
				Published: "2023-01-01",
				ID:        "TEST-" + strconv.Itoa(itemIndex),
				Source:    "test-source",
				Language:  "test",
			}
		}

		response := types.SearchResponse{
			Exploits:      exploits,
			ExploitsTotal: totalItems,
		}

		// Return the JSON response
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Create the client and pagination helper
	client := NewClient()
	client.BaseURL = server.URL

	paginator := client.NewEnPaginationHelper("test query", "exploits", "default")
	paginator.SetPageSize(pageSize)

	// Test GetFirstPage
	firstPage, err := paginator.GetFirstPage()
	if err != nil {
		t.Fatalf("GetFirstPage failed: %v", err)
	}

	if len(firstPage.Exploits) != pageSize {
		t.Errorf("First page should have %d results, got %d", pageSize, len(firstPage.Exploits))
	}

	// Test GetTotalPages
	totalPages, err := paginator.GetTotalPages()
	if err != nil {
		t.Fatalf("GetTotalPages failed: %v", err)
	}

	if totalPages != expectedPages {
		t.Errorf("Total pages should be %d, got %d", expectedPages, totalPages)
	}

	// Test GetPageInfo
	pageInfo := paginator.GetPageInfo()
	if pageInfo == "" {
		t.Error("GetPageInfo should not return an empty string")
	}

	// Cover the remaining methods
	paginator2 := client.NewEnPaginationHelper("test query", "exploits", "default")
	paginator2.SetPageSize(pageSize)

	// GetFirstPage for paginator2
	_, err = paginator2.GetFirstPage()
	if err != nil {
		t.Fatalf("GetFirstPage failed: %v", err)
	}

	// HasMore should return true (total not yet known, position 0)
	if !paginator2.HasMore() {
		t.Error("HasMore should return true when total is unknown")
	}

	// GetPageSize
	if paginator2.GetPageSize() != pageSize {
		t.Errorf("GetPageSize should be %d, got %d", pageSize, paginator2.GetPageSize())
	}

	// GetCurrentPage
	if paginator2.GetCurrentPage() != 1 {
		t.Errorf("GetCurrentPage should be 1, got %d", paginator2.GetCurrentPage())
	}

	// GetNextPage
	nextPage, err := paginator2.GetNextPage()
	if err != nil {
		t.Fatalf("GetNextPage failed: %v", err)
	}
	if len(nextPage.Exploits) == 0 {
		t.Error("Expected at least 1 exploit in next page")
	}

	// GetPage
	page3, err := paginator2.GetPage(3)
	if err != nil {
		t.Fatalf("GetPage(3) failed: %v", err)
	}
	if len(page3.Exploits) == 0 {
		t.Error("Expected at least 1 exploit in page 3")
	}

	// GetCurrentPosition
	if paginator2.GetCurrentPosition() <= 0 {
		t.Errorf("GetCurrentPosition should be > 0, got %d", paginator2.GetCurrentPosition())
	}

	// Reset
	paginator2.Reset()
	if paginator2.GetCurrentPosition() != 0 {
		t.Errorf("After Reset, GetCurrentPosition should be 0, got %d", paginator2.GetCurrentPosition())
	}

	// GetAllResults (should work from scratch)
	client2 := NewClient()
	client2.BaseURL = server.URL
	paginator3 := client2.NewEnPaginationHelper("test query", "exploits", "default")
	paginator3.SetPageSize(pageSize)

	allResults, err := paginator3.GetAllResults()
	if err != nil {
		t.Fatalf("GetAllResults failed: %v", err)
	}
	if len(allResults) != totalItems {
		t.Errorf("GetAllResults should return %d items, got %d", totalItems, len(allResults))
	}

	// GetPageInfo after having data
	info := paginator3.GetPageInfo()
	if info == "" {
		t.Error("GetPageInfo should not be empty")
	}
}

func TestPaginationHasMore(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var query types.SearchQuery
		json.NewDecoder(r.Body).Decode(&query)
		offset := query.Offset
		if offset >= 1 {
			json.NewEncoder(w).Encode(types.SearchResponse{
				Exploits:      []types.Exploit{},
				ExploitsTotal: 1,
			})
			return
		}
		json.NewEncoder(w).Encode(types.SearchResponse{
			Exploits: []types.Exploit{{
				Title: "test", Score: 5.0, Href: "https://example.com",
				Type: "exploits", Published: "2023-01-01", ID: "TEST-0",
				Source: "test", Language: "test",
			}},
			ExploitsTotal: 1,
		})
	}))
	defer server.Close()

	client := NewClient()
	client.BaseURL = server.URL

	p := client.NewPaginationHelper("test", "exploits", "default")
	p.SetPageSize(10)

	// HasMore should return true when total is unknown
	if !p.HasMore() {
		t.Error("HasMore should return true when total is unknown")
	}

	// Fetch first page
	_, err := p.GetFirstPage()
	if err != nil {
		t.Fatalf("GetFirstPage failed: %v", err)
	}

	if !p.HasMore() {
		t.Error("HasMore should return true when currentPos < totalItems")
	}

	// GetNextPage should advance past the end
	_, err = p.GetNextPage()
	if err != nil {
		t.Fatalf("GetNextPage failed: %v", err)
	}
	if p.HasMore() {
		t.Error("HasMore should return false when currentPos >= totalItems")
	}
}

func TestPaginationGetPageSize(t *testing.T) {
	client := NewClient()
	p := client.NewPaginationHelper("test", "exploits", "default")
	if p.GetPageSize() != DefaultPageSize {
		t.Errorf("Default GetPageSize should be %d, got %d", DefaultPageSize, p.GetPageSize())
	}
	p.SetPageSize(5)
	if p.GetPageSize() != 5 {
		t.Errorf("GetPageSize after SetPageSize(5) should be 5, got %d", p.GetPageSize())
	}
}

func TestPaginationGetPage_Invalid(t *testing.T) {
	client := NewClient()
	p := client.NewPaginationHelper("test", "exploits", "default")
	_, err := p.GetPage(0)
	if err == nil {
		t.Error("Expected error for page 0, got nil")
	}
}

func TestPaginationGetPageInfo_UnknownTotal(t *testing.T) {
	client := NewClient()
	p := client.NewPaginationHelper("test", "exploits", "default")
	info := p.GetPageInfo()
	if !strings.Contains(info, "unknown") {
		t.Errorf("GetPageInfo with unknown total should indicate unknown, got: %s", info)
	}
}

func TestPaginationGetNextPage_NoMore(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var query types.SearchQuery
		json.NewDecoder(r.Body).Decode(&query)
		offset := query.Offset
		if offset >= 1 {
			json.NewEncoder(w).Encode(types.SearchResponse{
				Exploits:      []types.Exploit{},
				ExploitsTotal: 1,
			})
			return
		}
		json.NewEncoder(w).Encode(types.SearchResponse{
			Exploits: []types.Exploit{{
				Title: "test", Score: 5.0,
				Type: "exploits", Published: "2023-01-01", ID: "TEST-0",
				Source: "test", Language: "test",
			}},
			ExploitsTotal: 1,
		})
	}))
	defer server.Close()

	client := NewClient()
	client.BaseURL = server.URL

	p := client.NewPaginationHelper("test", "exploits", "default")
	p.SetPageSize(10)

	// Get first page
	_, err := p.GetFirstPage()
	if err != nil {
		t.Fatalf("GetFirstPage failed: %v", err)
	}

	// GetNextPage — totalItems=1, pageSize=10, so we'll advance past end
	np, err := p.GetNextPage()
	if err != nil {
		t.Fatalf("GetNextPage failed: %v", err)
	}
	if len(np.Exploits) != 0 {
		t.Errorf("GetNextPage should return empty results when at end, got %d items", len(np.Exploits))
	}
}

func TestEnPaginationGetPageInfo_UnknownTotal(t *testing.T) {
	client := NewClient()
	p := client.NewEnPaginationHelper("test", "exploits", "default")
	info := p.GetPageInfo()
	if !strings.Contains(info, "unknown") {
		t.Errorf("GetPageInfo with unknown total should indicate unknown, got: %s", info)
	}
}

func TestPaginationGetTotalPages_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient()
	client.BaseURL = server.URL

	p := client.NewPaginationHelper("test", "exploits", "default")
	_, err := p.GetTotalPages()
	if err == nil {
		t.Error("Expected error when server returns 500, got nil")
	}
}

func TestPaginationGetAllResults_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient()
	client.BaseURL = server.URL

	p := client.NewPaginationHelper("test", "exploits", "default")
	_, err := p.GetAllResults()
	if err == nil {
		t.Error("Expected error when server returns 500, got nil")
	}
}

func TestPaginationGetNextPage_Error(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount == 1 {
			json.NewEncoder(w).Encode(types.SearchResponse{
				Exploits: []types.Exploit{{
					Title: "test", Score: 5.0, Href: "https://example.com",
					Type: "exploits", Published: "2023-01-01", ID: "TEST-0",
					Source: "test", Language: "test",
				}},
				ExploitsTotal: 100,
			})
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	client := NewClient()
	client.BaseURL = server.URL

	p := client.NewPaginationHelper("test", "exploits", "default")
	p.SetPageSize(10)

	_, err := p.GetFirstPage()
	if err != nil {
		t.Fatalf("GetFirstPage failed: %v", err)
	}

	_, err = p.GetNextPage()
	if err == nil {
		t.Error("Expected error when server returns 500 on GetNextPage, got nil")
	}
}

func TestPaginationGetTotalPages_WithCachedTotal(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(types.SearchResponse{
			Exploits: []types.Exploit{{
				Title: "test", Score: 5.0, Href: "https://example.com",
				Type: "exploits", Published: "2023-01-01", ID: "TEST-0",
				Source: "test", Language: "test",
			}},
			ExploitsTotal: 25,
		})
	}))
	defer server.Close()

	client := NewClient()
	client.BaseURL = server.URL

	p := client.NewPaginationHelper("test", "exploits", "default")
	p.SetPageSize(10)

	// First call should fetch and cache
	pages, err := p.GetTotalPages()
	if err != nil {
		t.Fatalf("GetTotalPages failed: %v", err)
	}
	if pages != 3 {
		t.Errorf("Expected 3 pages for 25 items at page size 10, got %d", pages)
	}

	// Second call should use cached total
	pages, err = p.GetTotalPages()
	if err != nil {
		t.Fatalf("GetTotalPages (cached) failed: %v", err)
	}
	if pages != 3 {
		t.Errorf("Expected 3 pages (cached), got %d", pages)
	}
}

func TestPaginationGetPage_WithError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient()
	client.BaseURL = server.URL

	p := client.NewPaginationHelper("test", "exploits", "default")
	_, err := p.GetPage(1)
	if err == nil {
		t.Error("Expected error when server returns 500 on GetPage, got nil")
	}
}

func TestEnPaginationHasMore_TotalUnknown(t *testing.T) {
	client := NewClient()
	p := client.NewEnPaginationHelper("test", "exploits", "default")
	if !p.HasMore() {
		t.Error("HasMore should return true when total is unknown")
	}
}

func TestEnPaginationGetNextPage_Error(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount == 1 {
			json.NewEncoder(w).Encode(types.SearchResponse{
				Exploits: []types.Exploit{{
					Title: "test", Score: 5.0, Href: "https://example.com",
					Type: "exploits", Published: "2023-01-01", ID: "TEST-0",
					Source: "test", Language: "test",
				}},
				ExploitsTotal: 100,
			})
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	client := NewClient()
	client.BaseURL = server.URL

	p := client.NewEnPaginationHelper("test", "exploits", "default")
	p.SetPageSize(10)

	_, err := p.GetFirstPage()
	if err != nil {
		t.Fatalf("GetFirstPage failed: %v", err)
	}

	_, err = p.GetNextPage()
	if err == nil {
		t.Error("Expected error when server returns 500 on GetNextPage, got nil")
	}
}

func TestEnPaginationGetPage_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient()
	client.BaseURL = server.URL

	p := client.NewEnPaginationHelper("test", "exploits", "default")
	_, err := p.GetPage(1)
	if err == nil {
		t.Error("Expected error when server returns 500 on GetPage, got nil")
	}
}

func TestEnPaginationGetAllResults_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient()
	client.BaseURL = server.URL

	p := client.NewEnPaginationHelper("test", "exploits", "default")
	_, err := p.GetAllResults()
	if err == nil {
		t.Error("Expected error when server returns 500 on GetAllResults, got nil")
	}
}

func TestEnPaginationGetTotalPages_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient()
	client.BaseURL = server.URL

	p := client.NewEnPaginationHelper("test", "exploits", "default")
	_, err := p.GetTotalPages()
	if err == nil {
		t.Error("Expected error when server returns 500 on GetTotalPages, got nil")
	}
}

func TestEnPaginationGetPage_Invalid(t *testing.T) {
	client := NewClient()
	p := client.NewEnPaginationHelper("test", "exploits", "default")
	_, err := p.GetPage(0)
	if err == nil {
		t.Error("Expected error for page 0, got nil")
	}
}

func TestExportJSON_PermissionError(t *testing.T) {
	response := &types.SearchResponse{
		Exploits: []types.Exploit{
			{Title: "test", Score: 5.0, Type: "exploits", ID: "TEST-1"},
		},
		ExploitsTotal: 1,
	}
	// Use a path that's likely to fail (root-owned directory, or a file path with null bytes)
	err := ExportJSON(response, "/root/forbidden_path/file.json")
	// We expect an error (either permission denied or no such directory)
	if err == nil {
		t.Error("Expected error for invalid output path, got nil")
	}
}
func TestEnPaginationHasMore_False(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(types.SearchResponse{
			Exploits: []types.Exploit{{
				Title: "test", Score: 5.0, Href: "https://example.com",
				Type: "exploits", Published: "2023-01-01", ID: "TEST-0",
				Source: "test", Language: "test",
			}},
			ExploitsTotal: 1,
		})
	}))
	defer server.Close()

	client := NewClient()
	client.BaseURL = server.URL

	p := client.NewEnPaginationHelper("test", "exploits", "default")
	p.SetPageSize(10)

	// GetFirstPage
	_, err := p.GetFirstPage()
	if err != nil {
		t.Fatalf("GetFirstPage failed: %v", err)
	}

	// HasMore should be true (currentPos=0, totalItems=1)
	if !p.HasMore() {
		t.Error("HasMore should be true when currentPos < totalItems")
	}

	// GetNextPage to advance past end
	_, err = p.GetNextPage()
	if err != nil {
		t.Fatalf("GetNextPage failed: %v", err)
	}

	// Now HasMore should be false (currentPos=10, totalItems=1)
	if p.HasMore() {
		t.Error("HasMore should be false when currentPos >= totalItems")
	}
}

func TestPaginationGetNextPage_AlreadyAtEnd(t *testing.T) {
	// When totalItems >= 0 and currentPos >= totalItems, GetNextPage should return empty
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(types.SearchResponse{
			Exploits: []types.Exploit{{
				Title: "test", Score: 5.0, Href: "https://example.com",
				Type: "exploits", Published: "2023-01-01", ID: "TEST-0",
				Source: "test", Language: "test",
			}},
			ExploitsTotal: 1,
		})
	}))
	defer server.Close()

	client := NewClient()
	client.BaseURL = server.URL

	p := client.NewPaginationHelper("test", "exploits", "default")
	p.SetPageSize(10)

	// Get first page to set totalItems
	_, err := p.GetFirstPage()
	if err != nil {
		t.Fatalf("GetFirstPage failed: %v", err)
	}

	// currentPos=0, totalItems=1, so advance past end
	_, err = p.GetNextPage()
	if err != nil {
		t.Fatalf("GetNextPage failed: %v", err)
	}
	// currentPos=10, totalItems=1, so now at end
	// This should trigger the early return branch
	finalPage, err := p.GetNextPage()
	if err != nil {
		t.Fatalf("GetNextPage (at end) failed: %v", err)
	}
	if len(finalPage.Exploits) != 0 {
		t.Errorf("Expected empty page when at end, got %d items", len(finalPage.Exploits))
	}
}

func TestEnPaginationGetNextPage_AlreadyAtEnd(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(types.SearchResponse{
			Exploits: []types.Exploit{{
				Title: "test", Score: 5.0, Href: "https://example.com",
				Type: "exploits", Published: "2023-01-01", ID: "TEST-0",
				Source: "test", Language: "test",
			}},
			ExploitsTotal: 1,
		})
	}))
	defer server.Close()

	client := NewClient()
	client.BaseURL = server.URL

	p := client.NewEnPaginationHelper("test", "exploits", "default")
	p.SetPageSize(10)

	_, err := p.GetFirstPage()
	if err != nil {
		t.Fatalf("GetFirstPage failed: %v", err)
	}

	_, err = p.GetNextPage()
	if err != nil {
		t.Fatalf("GetNextPage failed: %v", err)
	}

	// Now at end - should trigger early return
	finalPage, err := p.GetNextPage()
	if err != nil {
		t.Fatalf("GetNextPage (at end) failed: %v", err)
	}
	if len(finalPage.Exploits) != 0 {
		t.Errorf("Expected empty page when at end, got %d items", len(finalPage.Exploits))
	}
}
