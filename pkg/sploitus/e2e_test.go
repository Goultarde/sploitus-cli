package sploitus

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/scagogogo/sploitus-skills/pkg/types"
)

// TestE2E_SearchWithRealCookie end-to-end test with a real cookie
// Requires the SPLOITUS_COOKIE environment variable (copied from the browser)
// The test is skipped when the variable is not set
func TestE2E_SearchWithRealCookie(t *testing.T) {
	cookieStr := os.Getenv("SPLOITUS_COOKIE")
	if cookieStr == "" {
		t.Skip("SKIP: SPLOITUS_COOKIE environment variable required (copy the cookie from your browser)")
	}

	client := NewClient()
	err := client.SetCookies(cookieStr)
	if err != nil {
		t.Fatalf("SetCookies failed: %v", err)
	}

	// Search by CVE number
	resp, err := client.Search("CVE-2025-1316", "exploits", "default", 0)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if resp.ExploitsTotal == 0 {
		t.Error("Expected at least 1 result")
	}
	t.Logf("Found %d total exploits", resp.ExploitsTotal)

	// Check the returned fields
	for _, exp := range resp.Exploits {
		if exp.Title == "" {
			t.Error("Exploit title should not be empty")
		}
		if exp.Score <= 0 {
			t.Errorf("Exploit score should be positive, got %f", exp.Score)
		}
		if exp.ID == "" {
			t.Error("Exploit ID should not be empty")
		}
	}
}

// TestE2E_SearchByKeyword searches a keyword with a real cookie
func TestE2E_SearchByKeyword(t *testing.T) {
	cookieStr := os.Getenv("SPLOITUS_COOKIE")
	if cookieStr == "" {
		t.Skip("SKIP: SPLOITUS_COOKIE environment variable required")
	}

	client := NewClient()
	client.SetCookies(cookieStr)

	// Search by keyword
	keywords := []string{"wordpress", "apache", "linux", "kernel"}
	for _, kw := range keywords {
		resp, err := client.Search(kw, "exploits", "default", 0)
		if err != nil {
			t.Errorf("Search %q failed: %v", kw, err)
			continue
		}
		t.Logf("Keyword %q: %d results", kw, resp.ExploitsTotal)
		if resp.ExploitsTotal > 0 && len(resp.Exploits) == 0 {
			t.Errorf("Search %q: has total but no items", kw)
		}
	}
}

// TestE2E_SearchWithPagination end-to-end pagination test
func TestE2E_SearchWithPagination(t *testing.T) {
	cookieStr := os.Getenv("SPLOITUS_COOKIE")
	if cookieStr == "" {
		t.Skip("SKIP: SPLOITUS_COOKIE environment variable required")
	}

	client := NewClient()
	client.SetCookies(cookieStr)

	p := client.NewPaginationHelper("CVE-2024", "exploits", "default")
	p.SetPageSize(10)

	// Page 1
	page1, err := p.GetFirstPage()
	if err != nil {
		t.Fatalf("GetFirstPage failed: %v", err)
	}
	if page1.ExploitsTotal == 0 {
		t.Skip("No results for CVE-2024, skipping pagination test")
	}
	t.Logf("Page 1: %d items, total: %d", len(page1.Exploits), page1.ExploitsTotal)

	// Page 2
	if p.HasMore() {
		page2, err := p.GetNextPage()
		if err != nil {
			t.Fatalf("GetNextPage failed: %v", err)
		}
		t.Logf("Page 2: %d items", len(page2.Exploits))
	}
}

// TestE2E_GetExploitDetail end-to-end exploit detail test
func TestE2E_GetExploitDetail(t *testing.T) {
	cookieStr := os.Getenv("SPLOITUS_COOKIE")
	if cookieStr == "" {
		t.Skip("SKIP: SPLOITUS_COOKIE environment variable required")
	}

	client := NewClient()
	client.SetCookies(cookieStr)

	// Search a known exploit first to get its ID
	resp, err := client.Search("CVE-2025-1316", "exploits", "default", 0)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if resp.ExploitsTotal == 0 {
		t.Skip("No results for CVE-2025-1316")
	}

	// Fetch the details
	exploitID := resp.Exploits[0].ID
	detail, err := client.GetExploitDetail(exploitID)
	if err != nil {
		t.Fatalf("GetExploitDetail(%s) failed: %v", exploitID, err)
	}
	if detail == nil {
		t.Fatal("Detail should not be nil")
	}
	t.Logf("Detail: ID=%s, Title=%s, Score=%.1f", detail.ID, detail.Title, detail.Score)

	if detail.Source == "" {
		t.Log("Detail source is empty (expected if no POC available)")
	}
}

// TestE2E_ExportJSON end-to-end export test
func TestE2E_ExportJSON(t *testing.T) {
	cookieStr := os.Getenv("SPLOITUS_COOKIE")
	if cookieStr == "" {
		t.Skip("SKIP: SPLOITUS_COOKIE environment variable required")
	}

	client := NewClient()
	client.SetCookies(cookieStr)

	resp, err := client.Search("test", "exploits", "default", 0)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if resp.ExploitsTotal == 0 {
		t.Skip("No results for 'test'")
	}

	// Export
	outputPath := "/tmp/sploitus_e2e_export.json"
	err = ExportJSON(resp, outputPath)
	if err != nil {
		t.Fatalf("ExportJSON failed: %v", err)
	}

	// Check the exported content
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	var loaded types.SearchResponse
	err = json.Unmarshal(data, &loaded)
	if err != nil {
		t.Fatalf("Unmarshal exported JSON failed: %v", err)
	}
	if loaded.ExploitsTotal != resp.ExploitsTotal {
		t.Errorf("Export total mismatch: %d vs %d", loaded.ExploitsTotal, resp.ExploitsTotal)
	}
	os.Remove(outputPath)
	t.Log("Export JSON verified successfully")
}

// TestE2E_ProxySearch end-to-end proxy test
func TestE2E_ProxySearch(t *testing.T) {
	cookieStr := os.Getenv("SPLOITUS_COOKIE")
	if cookieStr == "" {
		t.Skip("SKIP: SPLOITUS_COOKIE environment variable required")
	}

	proxyURL := os.Getenv("SPLOITUS_PROXY")
	if proxyURL == "" {
		t.Skip("SKIP: SPLOITUS_PROXY environment variable required to test the proxy")
	}

	client, err := NewClientWithProxy(proxyURL)
	if err != nil {
		t.Fatalf("NewClientWithProxy failed: %v", err)
	}
	client.SetCookies(cookieStr)

	resp, err := client.Search("CVE-2023-1234", "exploits", "default", 0)
	if err != nil {
		t.Fatalf("Proxy search failed: %v", err)
	}
	t.Logf("Proxy search: %d results", resp.ExploitsTotal)
}

// TestE2E_SearchWithAllTypes tests every search type
func TestE2E_SearchWithAllTypes(t *testing.T) {
	cookieStr := os.Getenv("SPLOITUS_COOKIE")
	if cookieStr == "" {
		t.Skip("SKIP: SPLOITUS_COOKIE environment variable required")
	}

	client := NewClient()
	client.SetCookies(cookieStr)

	searchTypes := []string{"exploits", "tools", ""}
	sorts := []string{"default", "score", "date"}

	for _, st := range searchTypes {
		for _, sort := range sorts {
			resp, err := client.Search("test", st, sort, 0)
			if err != nil {
				t.Errorf("Search(type=%q, sort=%q) failed: %v", st, sort, err)
				continue
			}
			t.Logf("type=%q sort=%q → %d total", st, sort, resp.ExploitsTotal)
		}
	}
}

// TestE2E_SearchPayloadCommand checks that the payload command can get source code
func TestE2E_SearchPayloadCommand(t *testing.T) {
	cookieStr := os.Getenv("SPLOITUS_COOKIE")
	if cookieStr == "" {
		t.Skip("SKIP: SPLOITUS_COOKIE environment variable required")
	}

	client := NewClient()
	client.SetCookies(cookieStr)

	// Search an exploit that has a POC
	resp, err := client.Search("CVE-2025-1316", "exploits", "default", 0)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if resp.ExploitsTotal == 0 {
		t.Skip("No results")
	}

	// Check that the source field holds the POC
	pocFound := false
	for _, exp := range resp.Exploits {
		if strings.Contains(exp.Source, "git clone") || strings.Contains(exp.Source, "```") {
			pocFound = true
			t.Logf("POC found: %s (source length: %d bytes)", exp.Title, len(exp.Source))
			break
		}
	}
	if !pocFound {
		t.Log("No POC source found in first page results")
	}
}

// TestE2E_GetExploitDetailBySearch checks fetching details through search
func TestE2E_GetExploitDetailBySearch(t *testing.T) {
	cookieStr := os.Getenv("SPLOITUS_COOKIE")
	if cookieStr == "" {
		t.Skip("SKIP: SPLOITUS_COOKIE environment variable required")
	}

	client := NewClient()
	client.SetCookies(cookieStr)

	// Search results should hold all the needed information
	resp, err := client.Search("CVE-2025-1316", "exploits", "default", 0)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if resp.ExploitsTotal == 0 {
		t.Skip("No results")
	}

	for _, exp := range resp.Exploits {
		if exp.ID == "" {
			t.Error("Empty exploit ID")
		}
		if exp.Title == "" {
			t.Error("Empty exploit title")
		}
		if exp.Score <= 0 {
			t.Errorf("Non-positive score: %f", exp.Score)
		}
		if exp.Language == "" {
			t.Log("Empty language, likely not a direct code exploit")
		}
	}
}

// TestE2E_ListAllResults fetches all results with automatic pagination
func TestE2E_ListAllResults(t *testing.T) {
	cookieStr := os.Getenv("SPLOITUS_COOKIE")
	if cookieStr == "" {
		t.Skip("SKIP: SPLOITUS_COOKIE environment variable required")
	}

	client := NewClient()
	client.SetCookies(cookieStr)

	p := client.NewPaginationHelper("test", "exploits", "default")
	p.SetPageSize(10)

	all, err := p.GetAllResults()
	if err != nil {
		t.Fatalf("GetAllResults failed: %v", err)
	}
	t.Logf("GetAllResults: %d total items", len(all))

	if len(all) > 0 {
		t.Logf("First: %s, Last: %s", all[0].Title, all[len(all)-1].Title)
	}
}

// TestE2E_SearchByCVEOnly searches by CVE number only
func TestE2E_SearchByCVEOnly(t *testing.T) {
	cookieStr := os.Getenv("SPLOITUS_COOKIE")
	if cookieStr == "" {
		t.Skip("SKIP: SPLOITUS_COOKIE environment variable required")
	}

	client := NewClient()
	client.SetCookies(cookieStr)

	cves := []string{"CVE-2025-1316", "CVE-2024-0001", "CVE-2023-1234"}
	for _, cve := range cves {
		resp, err := client.Search(cve, "exploits", "default", 0)
		if err != nil {
			t.Logf("CVE %s search: %v (may not exist)", cve, err)
			continue
		}
		t.Logf("CVE %s: %d results", cve, resp.ExploitsTotal)
	}
}
