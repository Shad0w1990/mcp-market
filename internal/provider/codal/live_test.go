//go:build live

package codal

import (
	"context"
	"testing"
	"time"
)

// TestLive_Codal_Endpoints performs live network verification against search.codal.ir.
// It runs ONLY when explicitly invoked via: go test -v -tags=live ./internal/provider/codal/...
func TestLive_Codal_Endpoints(t *testing.T) {
	opts := ClientOptions{
		BaseURL:      "https://search.codal.ir",
		WebBaseURL:   "https://codal.ir",
		RateLimitRPS: 1.0,
		CacheTTL:     5 * time.Minute,
	}
	client := NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	t.Run("SearchDisclosures_Foolad", func(t *testing.T) {
		time.Sleep(1 * time.Second) // Polite rate-limit delay
		res, err := client.SearchDisclosures(ctx, SearchDisclosuresParams{
			Symbol:   "فولاد",
			PageSize: 3,
		})
		if err != nil {
			t.Fatalf("Live SearchDisclosures failed: %v", err)
		}
		if res.TotalResults <= 0 {
			t.Errorf("Expected TotalResults > 0, got %d", res.TotalResults)
		}
		if len(res.Results) == 0 {
			t.Fatalf("Expected at least 1 disclosure result for 'فولاد'")
		}
		first := res.Results[0]
		if first.TracingNo <= 0 {
			t.Errorf("Invalid TracingNo: %d", first.TracingNo)
		}
		if first.Title == "" {
			t.Errorf("Empty disclosure title")
		}
	})
}
