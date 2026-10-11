//go:build live

package tsetmc

import (
	"context"
	"testing"
	"time"
)

// TestLive_TSETMC_Endpoints performs live network verification against cdn.tsetmc.com.
// It runs ONLY when explicitly invoked via: go test -v -tags=live ./internal/provider/tsetmc/...
func TestLive_TSETMC_Endpoints(t *testing.T) {
	opts := DefaultClientOptions()
	opts.RequestTimeout = 15 * time.Second
	client := NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// 1. Live Market Overview
	t.Run("MarketOverview", func(t *testing.T) {
		time.Sleep(1 * time.Second) // Polite rate-limit delay
		res, err := client.GetMarketOverview(ctx, 1)
		if err != nil {
			t.Fatalf("GetMarketOverview failed: %v", err)
		}
		if res.OverallIndex == nil || *res.OverallIndex <= 0 {
			t.Errorf("Expected OverallIndex > 0, got %v", res.OverallIndex)
		}
		if res.MarketName == "" {
			t.Errorf("Expected non-empty MarketName")
		}
	})

	// 2. Live Symbol Search
	t.Run("SearchSymbols_Foolad", func(t *testing.T) {
		time.Sleep(1 * time.Second) // Polite rate-limit delay
		res, err := client.SearchSymbols(ctx, "فولاد")
		if err != nil {
			t.Fatalf("SearchSymbols failed: %v", err)
		}
		if len(res.Results) == 0 {
			t.Fatalf("Expected at least one result for query 'فولاد'")
		}
		found := false
		for _, item := range res.Results {
			if item.Symbol == "فولاد" && item.InsCode != "" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Could not locate symbol 'فولاد' with valid InsCode in results: %+v", res.Results)
		}
	})

	// 3. Live Symbol Price & Order Book
	t.Run("SymbolPriceAndOrderBook_Foolad", func(t *testing.T) {
		time.Sleep(1 * time.Second) // Polite rate-limit delay
		price, err := client.GetSymbolPrice(ctx, "فولاد")
		if err != nil {
			t.Fatalf("GetSymbolPrice failed: %v", err)
		}
		if price.ClosingPrice <= 0 {
			t.Errorf("Expected ClosingPrice > 0, got %f", price.ClosingPrice)
		}
		if price.InsCode == "" {
			t.Errorf("Expected non-empty InsCode")
		}

		time.Sleep(1 * time.Second) // Polite rate-limit delay
		book, err := client.GetSymbolOrderBook(ctx, "فولاد")
		if err != nil {
			t.Fatalf("GetSymbolOrderBook failed: %v", err)
		}
		if book.InsCode == "" {
			t.Errorf("Expected non-empty InsCode in OrderBook")
		}
	})

	// 4. Live History (5 records)
	t.Run("SymbolHistory_Foolad", func(t *testing.T) {
		time.Sleep(1 * time.Second) // Polite rate-limit delay
		hist, err := client.GetSymbolHistory(ctx, "فولاد", 5)
		if err != nil {
			t.Fatalf("GetSymbolHistory failed: %v", err)
		}
		if len(hist.Records) == 0 {
			t.Fatalf("Expected at least 1 historical record, got 0")
		}
		first := hist.Records[0]
		if first.ClosingPrice <= 0 || first.DateGregorian == "" {
			t.Errorf("Historical record has invalid fields: %+v", first)
		}
	})

	// 5. Live History with limit=300: record count verification, sorting, deduplication & field completeness
	t.Run("SymbolHistory_Foolad_300Limit", func(t *testing.T) {
		time.Sleep(1 * time.Second) // Polite rate-limit delay
		hist, err := client.GetSymbolHistory(ctx, "فولاد", 300)
		if err != nil {
			t.Fatalf("GetSymbolHistory limit=300 failed: %v", err)
		}
		count := len(hist.Records)
		t.Logf("GetSymbolHistory('فولاد', limit=300) returned %d records", count)
		if count == 0 {
			t.Fatalf("Expected records > 0, got 0")
		}

		seenDates := make(map[string]bool)
		for i, rec := range hist.Records {
			// Field non-emptiness & sanity
			if rec.ClosingPrice <= 0 {
				t.Errorf("Record[%d] invalid ClosingPrice: %f", i, rec.ClosingPrice)
			}
			if rec.TradeVolume < 0 {
				t.Errorf("Record[%d] negative TradeVolume: %d", i, rec.TradeVolume)
			}
			if rec.DateGregorian == "" {
				t.Errorf("Record[%d] empty DateGregorian", i)
			}
			if rec.DateShamsi == "" {
				t.Errorf("Record[%d] empty DateShamsi", i)
			}

			// Deduplication
			if seenDates[rec.DateGregorian] {
				t.Errorf("Duplicate date found in history: %s at index %d", rec.DateGregorian, i)
			}
			seenDates[rec.DateGregorian] = true

			// Sorting verification (descending by date)
			if i > 0 {
				prevDate := hist.Records[i-1].DateGregorian
				if prevDate <= rec.DateGregorian {
					t.Errorf("Dates not sorted strictly descending: prev=%s, curr=%s at index %d", prevDate, rec.DateGregorian, i)
				}
			}
		}
	})
}

