package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Goultarde/sploitus-cli/pkg/sploitus"
	"github.com/Goultarde/sploitus-cli/pkg/types"
)

func TestFetchPage(t *testing.T) {
	const total = 35
	// Mimics Sploitus: at most 10 results per request, whatever the page size.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q types.SearchQuery
		json.NewDecoder(r.Body).Decode(&q)
		resp := types.SearchResponse{ExploitsTotal: total}
		for i := q.Offset; i < q.Offset+10 && i < total; i++ {
			resp.Exploits = append(resp.Exploits, types.Exploit{ID: fmt.Sprint(i)})
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := sploitus.NewClient()
	client.BaseURL = server.URL

	cases := []struct{ offset, size, want int }{
		{0, 2, 2},    // fewer than one API page
		{0, 25, 25},  // spans three API pages
		{20, 20, 15}, // stops at the end of the results
		{40, 10, 0},  // past the end
	}
	for _, c := range cases {
		page, err := fetchPage(client, "q", c.offset, c.size)
		if err != nil {
			t.Fatalf("offset=%d size=%d: %v", c.offset, c.size, err)
		}
		if len(page.Exploits) != c.want {
			t.Errorf("offset=%d size=%d: got %d results, want %d", c.offset, c.size, len(page.Exploits), c.want)
		}
		if c.want > 0 && page.Exploits[0].ID != fmt.Sprint(c.offset) {
			t.Errorf("offset=%d: first ID %s, want %d", c.offset, page.Exploits[0].ID, c.offset)
		}
	}
}
