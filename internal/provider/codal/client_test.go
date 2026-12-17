package codal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"mcp-market/internal/ratelimit"
)

func TestClient_SearchDisclosures_Offline(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/search/v2/q" {
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(SampleCodalSearchJSON))
	}))
	defer server.Close()

	client := NewClient(ClientOptions{
		BaseURL:    server.URL,
		WebBaseURL: "https://codal.ir",
		HTTPClient: server.Client(),
		Limiter:    ratelimit.NewLimiter(10, 10, 5),
		CacheTTL:   1 * time.Minute,
	})

	ctx := context.Background()
	res, err := client.SearchDisclosures(ctx, SearchDisclosuresParams{
		Symbol: "فولاد",
		Page:   1,
	})
	if err != nil {
		t.Fatalf("SearchDisclosures failed: %v", err)
	}

	if res.TotalResults != 2 {
		t.Errorf("TotalResults = %d, want 2", res.TotalResults)
	}
	if len(res.Results) != 2 {
		t.Fatalf("Results count = %d, want 2", len(res.Results))
	}

	first := res.Results[0]
	if first.TracingNo != 1605314 {
		t.Errorf("first TracingNo = %d, want 1605314", first.TracingNo)
	}
	if first.Symbol != "فولاد" {
		t.Errorf("first Symbol = %q, want 'فولاد'", first.Symbol)
	}
	if !first.IsAudited {
		t.Errorf("first IsAudited = false, want true")
	}
	if first.WebURL != "https://codal.ir/Reports/Decision.aspx?LetterSerial=1289456&rt=0&let=6" {
		t.Errorf("first WebURL = %q", first.WebURL)
	}
	if first.PublishDateShamsi != "1403/07/28 14:35:10" {
		t.Errorf("first PublishDateShamsi = %q", first.PublishDateShamsi)
	}
	if first.PublishDateGregorian == nil || *first.PublishDateGregorian == "" {
		t.Errorf("first PublishDateGregorian should not be empty")
	}

	// Verify Cache hit
	res2, err := client.SearchDisclosures(ctx, SearchDisclosuresParams{
		Symbol: "فولاد",
		Page:   1,
	})
	if err != nil {
		t.Fatalf("second search failed: %v", err)
	}
	if !res2.FromCache {
		t.Errorf("second search expected FromCache = true")
	}
}

func TestClient_GetDisclosureByTracingNo_Offline(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(SampleCodalSearchJSON))
	}))
	defer server.Close()

	client := NewClient(ClientOptions{
		BaseURL:    server.URL,
		WebBaseURL: "https://codal.ir",
		HTTPClient: server.Client(),
		Limiter:    ratelimit.NewLimiter(10, 10, 5),
	})

	ctx := context.Background()
	d, err := client.GetDisclosureByTracingNo(ctx, 1605314)
	if err != nil {
		t.Fatalf("GetDisclosureByTracingNo failed: %v", err)
	}
	if d.TracingNo != 1605314 {
		t.Errorf("TracingNo = %d, want 1605314", d.TracingNo)
	}

	// Non-existent tracing number
	_, err = client.GetDisclosureByTracingNo(ctx, 9999999)
	if err == nil {
		t.Fatal("expected error for non-existent tracing number, got nil")
	}
}

func TestClient_GetFinancialReports_Offline(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(SampleCodalSearchJSON))
	}))
	defer server.Close()

	client := NewClient(ClientOptions{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
		Limiter:    ratelimit.NewLimiter(10, 10, 5),
	})

	ctx := context.Background()
	fin, err := client.GetFinancialReports(ctx, "فولاد", "1403/01/01", "1403/12/29", 1)
	if err != nil {
		t.Fatalf("GetFinancialReports failed: %v", err)
	}
	if len(fin.Reports) == 0 {
		t.Fatal("expected financial reports, got 0")
	}

	first := fin.Reports[0]
	if first.ReportPeriod != "6-Month (Interim)" {
		t.Errorf("ReportPeriod = %q, want '6-Month (Interim)'", first.ReportPeriod)
	}
	if first.FinancialPeriodShamsi == nil || *first.FinancialPeriodShamsi != "1403/06/31" {
		t.Errorf("FinancialPeriodShamsi = %v, want '1403/06/31'", first.FinancialPeriodShamsi)
	}
	if first.FinancialPeriodISO == nil || *first.FinancialPeriodISO != "2024-09-21" {
		t.Errorf("FinancialPeriodISO = %v, want '2024-09-21'", first.FinancialPeriodISO)
	}
	if first.Currency != "IRR (Iranian Rial)" {
		t.Errorf("Currency = %q", first.Currency)
	}
}

func TestClient_GetAnnouncementSummary_Offline(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(SampleCodalSearchJSON))
	}))
	defer server.Close()

	client := NewClient(ClientOptions{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
		Limiter:    ratelimit.NewLimiter(10, 10, 5),
	})

	ctx := context.Background()
	summary, err := client.GetAnnouncementSummary(ctx, 1605314)
	if err != nil {
		t.Fatalf("GetAnnouncementSummary failed: %v", err)
	}

	if summary.TracingNo != 1605314 {
		t.Errorf("TracingNo = %d", summary.TracingNo)
	}
	if len(summary.MissingData) == 0 {
		t.Errorf("expected explicit missing data list, got empty")
	}
	if summary.SafetyNotice == "" {
		t.Errorf("expected safety notice")
	}
	if len(summary.AvailableAttachments) == 0 {
		t.Errorf("expected available attachments")
	}
}

func TestClient_BotDetection_Offline(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(SampleCodalBotDetectedJSON))
	}))
	defer server.Close()

	client := NewClient(ClientOptions{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
		Limiter:    ratelimit.NewLimiter(10, 10, 5),
	})

	ctx := context.Background()
	_, err := client.SearchDisclosures(ctx, SearchDisclosuresParams{
		Symbol: "فولاد",
	})
	if err == nil {
		t.Fatal("expected ErrCodalBotDetected, got nil")
	}
	if err != ErrCodalBotDetected {
		t.Errorf("err = %v, want ErrCodalBotDetected", err)
	}
}

func TestClient_InvalidDateFormat(t *testing.T) {
	client := NewClient(ClientOptions{})
	ctx := context.Background()
	_, err := client.SearchDisclosures(ctx, SearchDisclosuresParams{
		FromDate: "1403/99/99",
	})
	if err == nil {
		t.Fatal("expected error on invalid Shamsi date, got nil")
	}
}

func TestDetectCategoryFromTitle_NormalizedPersian(t *testing.T) {
	c := NewClient(ClientOptions{})
	// Title after NormalizePersian has spaces instead of ZWNJ (\u200C)
	got := c.detectCategoryFromTitle("اطلاعات و صورت های مالی میاندوره ای دوره 6 ماهه", "ن-31")
	if got != "Financial Statements (صورتهای مالی)" {
		t.Fatalf("expected Financial Statements category for normalized title, got %q", got)
	}
}

func TestClient_PaginationAndCacheKeyIsolation_Offline(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Page":1,"Total":25,"IsAttacker":false,"Letters":[
			{"Id":1,"Symbol":"فولاد","CompanyName":"فولاد","Title":"گزارش 1","LetterCode":"ن-۳۰","PublishDateTime":"1403/07/28 14:35:10","Url":"/1","TracingNo":101},
			{"Id":2,"Symbol":"فولاد","CompanyName":"فولاد","Title":"گزارش 2","LetterCode":"ن-۳۱","PublishDateTime":"1403/07/29 14:35:10","Url":"/2","TracingNo":102}
		]}`))
	}))
	defer server.Close()

	client := NewClient(ClientOptions{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
		Limiter:    ratelimit.NewLimiter(20, 20, 5),
		CacheTTL:   10 * time.Millisecond,
	})

	ctx := context.Background()
	res1, err := client.SearchDisclosures(ctx, SearchDisclosuresParams{
		Symbol:   "فولاد",
		PageSize: 10,
	})
	if err != nil {
		t.Fatalf("SearchDisclosures failed: %v", err)
	}
	if res1.PageSize != 10 {
		t.Fatalf("PageSize = %d, want 10", res1.PageSize)
	}
	if res1.TotalPages != 3 {
		t.Fatalf("TotalPages = %d, want 3 for Total=25 and PageSize=10", res1.TotalPages)
	}

	// Changing PageSize or AuditedOnly must not hit the PageSize=10 cache entry.
	res2, err := client.SearchDisclosures(ctx, SearchDisclosuresParams{
		Symbol:      "فولاد",
		PageSize:    1,
		AuditedOnly: true,
	})
	if err != nil {
		t.Fatalf("second SearchDisclosures failed: %v", err)
	}
	if res2.FromCache {
		t.Fatalf("expected cache miss when PageSize and AuditedOnly differ")
	}
	if res2.Count != 1 || res2.TotalPages != 25 {
		t.Fatalf("got Count=%d TotalPages=%d, want Count=1 TotalPages=25", res2.Count, res2.TotalPages)
	}
	if requests != 2 {
		t.Fatalf("expected 2 upstream requests, got %d", requests)
	}

	time.Sleep(20 * time.Millisecond)
	if purged := client.PurgeExpired(); purged != 2 {
		t.Fatalf("PurgeExpired = %d, want 2", purged)
	}
}

func TestClient_SearchDisclosures_Live(t *testing.T) {
	if os.Getenv("CODAL_LIVE_TEST") != "1" {
		t.Skip("skipping live Codal test; set CODAL_LIVE_TEST=1 to enable")
	}

	client := NewClient(ClientOptions{})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	res, err := client.SearchDisclosures(ctx, SearchDisclosuresParams{
		Symbol: "فولاد",
		Page:   1,
	})
	if err != nil {
		t.Fatalf("live Codal search failed: %v", err)
	}
	if res.TotalResults == 0 {
		t.Errorf("expected results for live symbol فولاد, got 0")
	}
	t.Logf("Live search found %d disclosures for فولاد", res.TotalResults)
}
