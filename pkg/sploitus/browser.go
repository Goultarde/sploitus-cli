package sploitus

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/scagogogo/sploitus-skills/pkg/types"
)

// BrowserSearcher runs searches through a real browser
type BrowserSearcher struct {
	launcher *launcher.Launcher
	browser  *rod.Browser
	debug    bool
}

// NewBrowserSearcher creates a new browser searcher
func NewBrowserSearcher(debug bool) (*BrowserSearcher, error) {
	// Configure the headless browser
	l := launcher.New().
		Headless(!debug). // Show the browser window in debug mode
		Devtools(false).  // Disable DevTools
		UserDataDir("").  // No user data directory
		NoSandbox(true).  // Disable the sandbox (needed in some environments)
		Proxy("")         // No proxy

	url := l.MustLaunch()

	// Create the browser
	browser := rod.New().
		ControlURL(url).
		Trace(debug)

	// Connect to the browser
	err := browser.Connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to browser: %w", err)
	}

	return &BrowserSearcher{
		launcher: l,
		browser:  browser,
		debug:    debug,
	}, nil
}

// Close closes the browser
func (bs *BrowserSearcher) Close() error {
	return bs.browser.Close()
}

// Search runs a search in the browser and returns the results
func (bs *BrowserSearcher) Search(query string, searchType string, sort string, offset int) (*types.SearchResponse, error) {
	// Create a page
	page, err := bs.browser.Page(proto.TargetCreateTarget{URL: "about:blank"})
	if err != nil {
		return nil, fmt.Errorf("failed to create page: %w", err)
	}
	defer page.Close()

	// Set custom headers
	page.MustEvalOnNewDocument(`() => {
		Object.defineProperty(navigator, 'webdriver', {get: () => false});
	}`)

	// Visit the home page first to get CloudFlare clearance
	fmt.Println("Visiting the Sploitus home page...")
	if err := page.Navigate(DefaultBaseURL); err != nil {
		return nil, fmt.Errorf("failed to navigate to the Sploitus home page: %w", err)
	}

	// Wait for the CloudFlare check to finish (smart wait instead of a fixed sleep)
	fmt.Println("Waiting for CloudFlare verification...")
	_ = page.WaitStable(2 * time.Second)

	// Wait for the page to finish loading
	if err := page.WaitLoad(); err != nil {
		// Give it one more chance, CloudFlare may not be done yet
		time.Sleep(3 * time.Second)
		if err := page.WaitLoad(); err != nil {
			return nil, fmt.Errorf("failed waiting for page load: %w", err)
		}
	}

	// Now run the search
	fmt.Printf("Searching: %s\n", query)

	// Find the search box and type the query
	searchBox := page.MustElement("input[type='text']")
	searchBox.MustInput(query)
	time.Sleep(1 * time.Second)

	// Press Enter to trigger the search
	searchBox.MustType(input.Enter)
	fmt.Println("Search submitted, waiting for results...")

	// Wait for search results to load (smart wait instead of a fixed sleep)
	_ = page.WaitStable(3 * time.Second)

	// Extract results directly from the page
	fmt.Println("Extracting search results from the page...")
	exploits := bs.extractResultsFromPage(page)
	if exploits != nil && len(exploits.Exploits) > 0 {
		fmt.Printf("Extracted %d results\n", len(exploits.Exploits))
		return exploits, nil
	}

	return nil, fmt.Errorf("failed to get search results: could not extract data from the page")
}

// extractResultsFromPage extracts search results from the page
func (bs *BrowserSearcher) extractResultsFromPage(page *rod.Page) *types.SearchResponse {
	// Wait for the result list to appear
	selectors := []string{
		"a[href*='/exploit?id=']",
		".text-default",
		"div[class*='card']",
		"div[class*='result']",
		"article",
	}

	var resultItems []*rod.Element
	var err error

	// Try each selector
	for _, selector := range selectors {
		resultItems, err = page.Elements(selector)
		if err == nil && len(resultItems) > 0 {
			if bs.debug {
				fmt.Printf("Selector %s matched %d elements\n", selector, len(resultItems))
			}
			// Handle the link selector
			if selector == "a[href*='/exploit?id=']" {
				exploits := extractExploitsFromLinks(resultItems)
				if len(exploits) > 0 {
					return &types.SearchResponse{
						Exploits:      exploits,
						ExploitsTotal: len(exploits),
					}
				}
			}
			break
		}
	}

	if len(resultItems) == 0 {
		if bs.debug {
			fmt.Println("No result items found")
			html, _ := page.HTML()
			if len(html) > 500 {
				fmt.Printf("Page HTML snippet: %s...\n", html[:500])
			}
		}
		return nil
	}

	// Extract each result
	var exploits []types.Exploit
	for _, item := range resultItems {
		exploit := extractExploitFromCard(item)
		if exploit.Title != "" {
			exploits = append(exploits, exploit)
		}
	}

	return &types.SearchResponse{
		Exploits:      exploits,
		ExploitsTotal: len(exploits),
	}
}

// extractExploitsFromLinks extracts exploit info from a list of link elements
func extractExploitsFromLinks(items []*rod.Element) []types.Exploit {
	var exploits []types.Exploit
	for _, item := range items {
		var exploit types.Exploit

		title, _ := item.Text()
		if title != "" {
			exploit.Title = title
		}

		href, err := item.Attribute("href")
		if err == nil && href != nil {
			exploit.Href = DefaultBaseURL + *href
			exploit.ID = parseExploitIDFromHref(*href)
		}

		if exploit.Title != "" {
			exploits = append(exploits, exploit)
		}
	}
	return exploits
}

// parseExploitIDFromHref extracts the exploit ID from an href attribute
// e.g. "/exploit?id=0147E6AA-6963-51CE-90F9-420346FA917B" → "0147E6AA-6963-51CE-90F9-420346FA917B"
func parseExploitIDFromHref(href string) string {
	if strings.Contains(href, "id=") {
		parts := strings.Split(href, "id=")
		if len(parts) > 1 {
			return parts[1]
		}
	}
	return ""
}

// extractExploitFromCard extracts exploit info from a card element
func extractExploitFromCard(item *rod.Element) types.Exploit {
	var exploit types.Exploit

	titleElem, err := item.Element(".exploit-title a")
	if err == nil {
		exploit.Title, _ = titleElem.Text()
		href, err := titleElem.Attribute("href")
		if err == nil && href != nil {
			exploit.Href = *href
		}
	}

	scoreElem, err := item.Element(".exploit-score")
	if err == nil {
		score, _ := scoreElem.Text()
		fmt.Sscanf(score, "%f", &exploit.Score)
	}

	idElem, err := item.Element(".exploit-id")
	if err == nil {
		exploit.ID, _ = idElem.Text()
	}

	typeElem, err := item.Element(".exploit-type")
	if err == nil {
		exploit.Type, _ = typeElem.Text()
	}

	dateElem, err := item.Element(".exploit-date")
	if err == nil {
		exploit.Published, _ = dateElem.Text()
	}

	return exploit
}
