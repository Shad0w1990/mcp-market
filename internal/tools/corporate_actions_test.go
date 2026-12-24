package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"mcp-market/internal/analysis/adjust"
	"mcp-market/internal/analysis/limits"
	"mcp-market/internal/analysis/technical"
	"mcp-market/internal/contract"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestTool_RecordListCorporateActions(t *testing.T) {
	t.Setenv("MCP_CORPORATE_ACTIONS_PATH", t.TempDir()+"/corporate_actions.json")
	rec := RecordCorporateActionHandler()

	args := map[string]any{
		"ins_code":     "35700344742885862",
		"symbol":       "فولاد",
		"ex_date":      "2026-10-11",
		"kind":         "capital_increase",
		"increase_pct": 100.0,
		"source_note":  "مجمع عمومی عادی، افزایش سرمایه ۱۰۰٪ از محل تجدید ارزیابی",
	}
	res, err := rec(context.Background(), eventReq(args))
	if err != nil || res.IsError {
		t.Fatalf("record failed: err=%v res=%+v", err, res)
	}
	var env contract.Response[recordCorporateActionResponse]
	if err := json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if env.Status != contract.StatusSuccess || env.Data == nil || env.Data.Duplicate {
		t.Fatalf("unexpected envelope: %+v", env)
	}
	card := env.Data.Action
	if !strings.HasPrefix(card.ID, "act_") || card.IncreasePct != 100 || card.ExDate != "2026-10-11" {
		t.Errorf("unexpected action: %+v", card)
	}
	if env.Meta == nil || env.Meta.Source != "local_corporate_action_store" {
		t.Errorf("unexpected meta: %+v", env.Meta)
	}

	// Duplicate returns the same record with a warning.
	res2, err := rec(context.Background(), eventReq(args))
	if err != nil || res2.IsError {
		t.Fatalf("duplicate failed: %v", err)
	}
	var env2 contract.Response[recordCorporateActionResponse]
	_ = json.Unmarshal([]byte(res2.Content[0].(mcp.TextContent).Text), &env2)
	if !env2.Data.Duplicate || env2.Data.Action.ID != card.ID || len(env2.Warnings) == 0 {
		t.Errorf("expected duplicate warning: %+v warnings=%+v", env2.Data, env2.Warnings)
	}

	// Validation errors.
	for _, bad := range []map[string]any{
		{"symbol": "فولاد", "ex_date": "1405/07/19", "kind": "cash_dividend", "cash_dividend_rial": 100, "source_note": "x"},
		{"symbol": "فولاد", "ex_date": "2026-10-11", "kind": "cash_dividend", "cash_dividend_rial": 100},
		{"symbol": "فولاد", "ex_date": "2026-10-11", "kind": "capital_increase", "increase_pct": 0, "source_note": "x"},
		{"symbol": "فولاد", "kind": "cash_dividend", "cash_dividend_rial": 100, "source_note": "x"},
	} {
		r, e := rec(context.Background(), eventReq(bad))
		if e != nil || r == nil || !r.IsError {
			t.Errorf("expected validation error for %+v, got err=%v res=%+v", bad, e, r)
		}
	}

	// List with and without filter.
	listRes, err := ListCorporateActionsHandler()(context.Background(), eventReq(map[string]any{"symbol_or_inscode": "35700344742885862"}))
	if err != nil || listRes.IsError {
		t.Fatalf("list failed: %v", err)
	}
	var lEnv contract.Response[listCorporateActionsResponse]
	if err := json.Unmarshal([]byte(listRes.Content[0].(mcp.TextContent).Text), &lEnv); err != nil {
		t.Fatal(err)
	}
	if lEnv.Data == nil || lEnv.Data.Count != 1 || lEnv.Data.Actions[0].ID != card.ID {
		t.Errorf("unexpected list: %+v", lEnv.Data)
	}
	emptyRes, _ := ListCorporateActionsHandler()(context.Background(), eventReq(map[string]any{"symbol_or_inscode": "ناموجود"}))
	var eEnv contract.Response[listCorporateActionsResponse]
	_ = json.Unmarshal([]byte(emptyRes.Content[0].(mcp.TextContent).Text), &eEnv)
	if eEnv.Data == nil || eEnv.Data.Count != 0 || eEnv.Data.Actions == nil {
		t.Errorf("expected empty actions array, got %+v", eEnv.Data)
	}
}

type technicalToolPayload struct {
	Symbol      string `json:"symbol"`
	InsCode     string `json:"ins_code"`
	IsAdjusted  bool   `json:"is_adjusted"`
	CandleCount int    `json:"candle_count"`
	Adjustment  *struct {
		AppliedActions  []adjust.AppliedAction `json:"applied_actions"`
		SkippedActions  []adjust.SkippedAction `json:"skipped_actions"`
		UnexplainedGaps []adjust.GapFlag       `json:"unexplained_gaps"`
	} `json:"adjustment"`
	ReturnCensoring *limits.CensoringReport `json:"return_censoring"`
	RecentSeries    []struct {
		Date  string  `json:"date"`
		Close float64 `json:"close"`
	} `json:"recent_series"`
	Latest struct {
		Close float64 `json:"close"`
	} `json:"latest"`
}

func warningCodes(ws []contract.Warning) []string {
	out := make([]string, 0, len(ws))
	for _, w := range ws {
		out = append(out, w.Code)
	}
	return out
}

func hasWarning(ws []contract.Warning, code string) bool {
	for _, w := range ws {
		if w.Code == code {
			return true
		}
	}
	return false
}

func TestTool_AnalyzeTechnicals_Adjust(t *testing.T) {
	client, cleanup := setupMockClient(t)
	defer cleanup()
	handler := AnalyzeSymbolTechnicalsHandler(client)

	// 1. Without adjust: raw data and UNADJUSTED_PRICE warning, no adjustment block.
	res, err := handler(context.Background(), eventReq(map[string]any{
		"symbol_or_inscode": "35700344742885862", "limit": 15,
	}))
	if err != nil || res.IsError {
		t.Fatalf("raw analysis failed: err=%v res=%+v", err, res)
	}
	var rawEnv contract.Response[technicalToolPayload]
	if err := json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &rawEnv); err != nil {
		t.Fatal(err)
	}
	if rawEnv.Data == nil || rawEnv.Data.IsAdjusted || rawEnv.Data.Adjustment != nil {
		t.Fatalf("raw analysis should be unadjusted: %+v", rawEnv.Data)
	}
	if !hasWarning(rawEnv.Warnings, "UNADJUSTED_PRICE") {
		t.Errorf("raw warnings=%v want UNADJUSTED_PRICE", warningCodes(rawEnv.Warnings))
	}
	// Censoring diagnostics on raw data: the only within-window return
	// (2026-10-10 close 3330 -> 2026-10-11 close 3300 = -0.9009%) is ordinary
	// inside the 3% band then in force.
	rc := rawEnv.Data.ReturnCensoring
	if rc == nil {
		t.Fatalf("return_censoring block missing from analysis payload")
	}
	if rc.Profile != "standard" || rc.ScheduleChangeDate != "2026-12-22" || rc.LatestDate != "2026-10-11" || rc.LatestBandPct != 3 {
		t.Errorf("unexpected censoring report header: %+v", rc)
	}
	if rc.Observations != 1 || rc.Uncensored != 1 || rc.UpperCensored != 0 || rc.LowerCensored != 0 || rc.BeyondBand != 0 {
		t.Errorf("unexpected censoring counts: %+v", rc.ReturnStats)
	}
	if diffAbs(rc.RawMeanPct-(-0.9009009)) > 1e-4 || rc.CensoredSharePct != 0 {
		t.Errorf("raw mean=%v share=%v want ~-0.9009 / 0", rc.RawMeanPct, rc.CensoredSharePct)
	}
	if !rc.Converged || rc.TobitMeanPct != rc.RawMeanPct || rc.TobitStdDevPct != 0 {
		t.Errorf("single uncensored observation: %+v", rc.ReturnStats)
	}
	rawLatest := rawEnv.Data.Latest.Close

	// Invalid instrument_profile is rejected; leveraged profile is accepted.
	if badRes, badErr := handler(context.Background(), eventReq(map[string]any{
		"symbol_or_inscode": "35700344742885862", "limit": 15, "instrument_profile": "options",
	})); badErr != nil || badRes == nil || !badRes.IsError {
		t.Errorf("invalid instrument_profile should return tool error, err=%v res=%+v", badErr, badRes)
	}
	levRes, err := handler(context.Background(), eventReq(map[string]any{
		"symbol_or_inscode": "35700344742885862", "limit": 15, "instrument_profile": "leveraged",
	}))
	if err != nil || levRes.IsError {
		t.Fatalf("leveraged profile analysis failed: err=%v res=%+v", err, levRes)
	}
	var levEnv contract.Response[technicalToolPayload]
	_ = json.Unmarshal([]byte(levRes.Content[0].(mcp.TextContent).Text), &levEnv)
	if levEnv.Data == nil || levEnv.Data.ReturnCensoring == nil || levEnv.Data.ReturnCensoring.Profile != "leveraged" {
		t.Errorf("leveraged profile not reflected: %+v", levEnv.Data)
	}
	// In October 2026 a leveraged fund was still under the ±4% band.
	if lrc := levEnv.Data.ReturnCensoring; lrc != nil && lrc.LatestBandPct != 4 {
		t.Errorf("leveraged October 2026 band=%v want 4", lrc.LatestBandPct)
	}

	// 2. adjust=true with an empty registry: nothing applied, warning explains why.
	t.Setenv("MCP_CORPORATE_ACTIONS_PATH", t.TempDir()+"/none.json")
	res, err = handler(context.Background(), eventReq(map[string]any{
		"symbol_or_inscode": "35700344742885862", "limit": 15, "adjust": true,
	}))
	if err != nil || res.IsError {
		t.Fatalf("empty-registry analysis failed: err=%v res=%+v", err, res)
	}
	var emptyEnv contract.Response[technicalToolPayload]
	_ = json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &emptyEnv)
	if emptyEnv.Data == nil || emptyEnv.Data.IsAdjusted || emptyEnv.Data.Adjustment == nil || len(emptyEnv.Data.Adjustment.AppliedActions) != 0 {
		t.Fatalf("empty registry should apply nothing: %+v", emptyEnv.Data)
	}
	if !hasWarning(emptyEnv.Warnings, "UNADJUSTED_PRICE") {
		t.Errorf("empty-registry warnings=%v want UNADJUSTED_PRICE", warningCodes(emptyEnv.Warnings))
	}

	// 3. Record a cash dividend of 30 Rials with ex-date 2026-10-11. Fixture
	//    history: 2026-10-10 close 3330, 2026-10-11 close 3300, so the adjusted
	//    pre-ex-date close becomes 3330 * (3330-30)/3330 = 3300 and is continuous.
	t.Setenv("MCP_CORPORATE_ACTIONS_PATH", t.TempDir()+"/corporate_actions.json")
	recRes, err := RecordCorporateActionHandler()(context.Background(), eventReq(map[string]any{
		"ins_code":           "35700344742885862",
		"ex_date":            "2026-10-11",
		"kind":               "cash_dividend",
		"cash_dividend_rial": 30.0,
		"source_note":        "آزمون سود نقدی ۳۰ ریال",
	}))
	if err != nil || recRes.IsError {
		t.Fatalf("record action failed: err=%v res=%+v", err, recRes)
	}

	res, err = handler(context.Background(), eventReq(map[string]any{
		"symbol_or_inscode": "35700344742885862", "limit": 15, "adjust": true,
	}))
	if err != nil || res.IsError {
		t.Fatalf("adjusted analysis failed: err=%v res=%+v", err, res)
	}
	var adjEnv contract.Response[technicalToolPayload]
	if err := json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &adjEnv); err != nil {
		t.Fatal(err)
	}
	d := adjEnv.Data
	if d == nil {
		t.Fatalf("adjusted data is null")
	}
	if !d.IsAdjusted {
		t.Errorf("is_adjusted=false want true")
	}
	if d.CandleCount != 2 || d.Adjustment == nil || len(d.Adjustment.AppliedActions) != 1 {
		t.Fatalf("unexpected adjustment payload: %+v", d.Adjustment)
	}
	ap := d.Adjustment.AppliedActions[0]
	wantFactor := 3300.0 / 3330.0
	if diff := ap.AdjustmentFactor - wantFactor; diff > 1e-9 || diff < -1e-9 {
		t.Errorf("adjustment factor=%v want %v", ap.AdjustmentFactor, wantFactor)
	}
	if ap.BarsAffected != 1 || ap.PreActionClose != 3330 || ap.Kind != adjust.KindCashDividend {
		t.Errorf("unexpected applied action: %+v", ap)
	}
	if !hasWarning(adjEnv.Warnings, "CORPORATE_ACTION_ADJUSTED") {
		t.Errorf("adjusted warnings=%v want CORPORATE_ACTION_ADJUSTED", warningCodes(adjEnv.Warnings))
	}
	if hasWarning(adjEnv.Warnings, "UNEXPLAINED_PRICE_GAP") {
		t.Errorf("adjusted series should have no unexplained gap: %+v", adjEnv.Warnings)
	}
	// Latest bar (ex-date) unchanged; earlier bar scaled by the dividend factor.
	if d.Latest.Close != rawLatest {
		t.Errorf("latest close changed by adjustment: got %v want raw %v", d.Latest.Close, rawLatest)
	}
	if len(d.RecentSeries) != 2 {
		t.Fatalf("recent series len=%d want 2", len(d.RecentSeries))
	}
	if d.RecentSeries[0].Date != "2026-10-10" || diffAbs(d.RecentSeries[0].Close-3300) > 0.01 {
		t.Errorf("pre-ex-date bar not adjusted: %+v want 2026-10-10 close 3300", d.RecentSeries[0])
	}
	if d.RecentSeries[1].Date != "2026-10-11" || d.RecentSeries[1].Close != 3300 {
		t.Errorf("ex-date bar should be unchanged: %+v", d.RecentSeries[1])
	}
	// After adjustment both closes are 3300, so the ex-date return is zero
	// instead of an artificial -0.9% drop.
	if d.ReturnCensoring == nil || d.ReturnCensoring.Observations != 1 || d.ReturnCensoring.Uncensored != 1 || diffAbs(d.ReturnCensoring.RawMeanPct) > 1e-9 {
		t.Errorf("adjusted censoring report should show zero-return continuous series: %+v", d.ReturnCensoring)
	}

	if adjEnv.Meta == nil || adjEnv.Meta.Source != "tsetmc.com" {
		t.Errorf("meta source=%v", adjEnv.Meta)
	}
}

func diffAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// TestAdjustCandlesForActions_GapFlags exercises the helper directly with a
// synthetic price series that contains an unexplained 50% drop.
func TestAdjustCandlesForActions_GapFlags(t *testing.T) {
	t.Setenv("MCP_CORPORATE_ACTIONS_PATH", t.TempDir()+"/none.json")
	candles := []technical.Candle{
		{Date: "2026-12-09", DateShamsi: "1405/09/18", Open: 10000, High: 10100, Low: 9900, Close: 10000, LastTrade: 10000, Volume: 1000},
		{Date: "2026-12-10", DateShamsi: "1405/09/19", Open: 5000, High: 5100, Low: 4900, Close: 5000, LastTrade: 5000, Volume: 1000},
	}
	summary, applied, err := adjustCandlesForActions("نمادآزمون", "", &candles)
	if err != nil {
		t.Fatalf("helper error: %v", err)
	}
	if applied {
		t.Errorf("no action recorded, applied should be false")
	}
	if len(summary.UnexplainedGaps) != 1 || summary.UnexplainedGaps[0].Date != "2026-12-10" {
		t.Errorf("expected one unexplained gap on 2026-12-10, got %+v", summary.UnexplainedGaps)
	}
	if candles[0].Close != 10000 || candles[1].Close != 5000 {
		t.Errorf("candles must stay raw when no action applies: %+v", candles)
	}
}
