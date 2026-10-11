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

	var sampleTracingNo int64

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
		sampleTracingNo = first.TracingNo
	})

	t.Run("GetDisclosureByTracingNo", func(t *testing.T) {
		if sampleTracingNo <= 0 {
			t.Skip("Skipping: no sample TracingNo available from search step")
		}
		time.Sleep(1 * time.Second) // Polite rate-limit delay
		disc, err := client.GetDisclosureByTracingNo(ctx, sampleTracingNo)
		if err != nil {
			t.Fatalf("Live GetDisclosureByTracingNo failed for %d: %v", sampleTracingNo, err)
		}
		if disc.TracingNo != sampleTracingNo {
			t.Errorf("TracingNo mismatch: got %d, want %d", disc.TracingNo, sampleTracingNo)
		}
		if disc.Title == "" {
			t.Errorf("Empty Title in disclosure %d", sampleTracingNo)
		}
		if disc.PublishDateShamsi == "" {
			t.Errorf("Empty PublishDateShamsi in disclosure %d", sampleTracingNo)
		}
	})

	t.Run("GetAnnouncementSummary", func(t *testing.T) {
		if sampleTracingNo <= 0 {
			t.Skip("Skipping: no sample TracingNo available from search step")
		}
		time.Sleep(1 * time.Second) // Polite rate-limit delay
		summary, err := client.GetAnnouncementSummary(ctx, sampleTracingNo)
		if err != nil {
			t.Fatalf("Live GetAnnouncementSummary failed for %d: %v", sampleTracingNo, err)
		}
		if summary.TracingNo != sampleTracingNo {
			t.Errorf("TracingNo mismatch in summary: got %d, want %d", summary.TracingNo, sampleTracingNo)
		}
	})

	t.Run("GetFinancialReports_Foolad", func(t *testing.T) {
		time.Sleep(1 * time.Second) // Polite rate-limit delay
		res, err := client.GetFinancialReports(ctx, "فولاد", "", "", 1)
		if err != nil {
			t.Fatalf("Live GetFinancialReports failed: %v", err)
		}
		if res.Symbol != "فولاد" {
			t.Errorf("Symbol mismatch: got %q, want 'فولاد'", res.Symbol)
		}
		t.Logf("GetFinancialReports('فولاد') returned %d reports", len(res.Reports))
	})
}
