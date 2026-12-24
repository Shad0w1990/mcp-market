package tools

import (
	"testing"

	"mcp-market/internal/provider/tsetmc"
)

func TestBuildFlowInputs_IndividualVsLegalMapping(t *testing.T) {
	ct := map[string]tsetmc.ClientTypeAllItem{
		"123": {
			InsCode:     "123",
			BuyIVolume:  1000, // Individual (real / haghighi)
			SellIVolume: 2500,
			BuyNVolume:  3000, // Non-individual (legal / hoghooghi)
			SellNVolume: 1500,
			BuyCountI:   10,
			SellCountI:  50,
		},
	}
	got := buildFlowInputs(ct)["123"]
	if got.BuyRealShares != 1000 || got.SellRealShares != 2500 {
		t.Fatalf("real shares mapped wrong: got buy=%d sell=%d, want 1000/2500", got.BuyRealShares, got.SellRealShares)
	}
	if got.BuyLegalShares != 3000 || got.SellLegalShares != 1500 {
		t.Fatalf("legal shares mapped wrong: got buy=%d sell=%d, want 3000/1500", got.BuyLegalShares, got.SellLegalShares)
	}
	if got.BuyRealCount != 10 || got.SellRealCount != 50 {
		t.Fatalf("real counts mapped wrong: got buy=%d sell=%d, want 10/50", got.BuyRealCount, got.SellRealCount)
	}
}
