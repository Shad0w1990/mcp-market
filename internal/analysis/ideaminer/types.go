package ideaminer

import (
	"strings"
	"time"
)

// IdeaSource represents an authorized Persian financial news / RSS feed.
type IdeaSource struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"` // e.g. "دنیای اقتصاد (بورس)", "بورس‌پرس"
	URL         string    `json:"url"`
	Category    string    `json:"category"` // "MACRO", "INDUSTRY", "MARKET_PULSE"
	LastCrawled time.Time `json:"last_crawled"`
	IsActive    bool      `json:"is_active"`
	RobotsOK    bool      `json:"robots_ok"` // Respects robots.txt
}

// RawArticle represents an extracted article before LLM hypothesis formulation.
type RawArticle struct {
	ID          string    `json:"id"`
	SourceID    string    `json:"source_id"`
	SourceName  string    `json:"source_name"`
	Title       string    `json:"title"`
	Summary     string    `json:"summary"`
	Link        string    `json:"link"`
	PublishedAt time.Time `json:"published_at"`
	HasWarning  bool      `json:"has_warning"`
	RiskNotes   string    `json:"risk_notes,omitempty"`
}

// MinedIdea represents a structured candidate hypothesis extracted from Iranian financial text.
type MinedIdea struct {
	ID               string    `json:"id"`
	SourceArticleID  string    `json:"source_article_id"`
	OriginalHeadline string    `json:"original_headline"`
	SuggestedTitle   string    `json:"suggested_title"`
	Rationale        string    `json:"rationale"`
	TargetSector     string    `json:"target_sector"`
	FormulaASTJSON   string    `json:"formula_ast_json"`
	RequiredFeatures []string  `json:"required_features"`
	ConfidenceScore  float64   `json:"confidence_score"`
	InjectionFlagged bool      `json:"injection_flagged"`
	MinedAt          time.Time `json:"mined_at"`
}

// MineIdeasRequest configures an idea extraction job.
type MineIdeasRequest struct {
	SourceIDs []string `json:"source_ids,omitempty"`
	MaxItems  int      `json:"max_items"`
	Sector    string   `json:"sector,omitempty"`
}

// MinedIdeasResult encapsulates extracted candidate strategies and security audit.
type MinedIdeasResult struct {
	Ideas                []MinedIdea  `json:"ideas"`
	ProcessedArticles    int          `json:"processed_articles"`
	NeutralizedAttacks   int          `json:"neutralized_attacks"`
	EmbeddingScore       float64      `json:"embedding_score"`
	StatutoryDisclaimer string       `json:"statutory_disclaimer"`
}

// EmbeddingBenchmarkResult holds nomic-embed Persian evaluation metrics.
type EmbeddingBenchmarkResult struct {
	ModelName           string             `json:"model_name"`
	Language            string             `json:"language"`
	DomainCorpus        string             `json:"domain_corpus"`
	CosinePrecision     float64            `json:"cosine_precision"`     // e.g. 0.88
	NegativeControlSep  float64            `json:"negative_control_sep"` // Separation vs random noise
	EvaluatedPairsCount int                `json:"evaluated_pairs_count"`
	SampleBenchmarks    []EmbeddingSample  `json:"sample_benchmarks"`
	IsQualified         bool               `json:"is_qualified"`
	StatutoryDisclaimer string             `json:"statutory_disclaimer"`
}

// EmbeddingSample shows pair comparison similarity.
type EmbeddingSample struct {
	TextA      string  `json:"text_a"`
	TextB      string  `json:"text_b"`
	Similarity float64 `json:"similarity"`
	IsSemantic bool    `json:"is_semantic"`
}

// StatutoryMinerDisclaimer sets the compliance and safety boundary for idea mining.
const StatutoryMinerDisclaimer = "ماژول ایده‌کاوی صرفاً گزاره‌های خبری عمومی را به فرضیات ریاضی کاندید با درخت انتزاعی (Formula AST) تبدیل می‌کند. هیچ ایده‌ای بدون سپری کردن آزمون‌های پیشرو (Walk-Forward) و تأیید صریح، دستی و انحصاری مالک سیستم در رابط کاربری، مجاز به استفاده نخواهد بود."

// DefaultSources returns vetted Iranian financial media feeds.
func DefaultSources() []IdeaSource {
	now := time.Now()
	return []IdeaSource{
		{
			ID:          "donya_bourse",
			Name:        "دنیای اقتصاد (بخش بورس و صنایع)",
			URL:         "https://donya-e-eqtesad.com/rss/bourse",
			Category:    "INDUSTRY",
			LastCrawled: now.Add(-30 * time.Minute),
			IsActive:    true,
			RobotsOK:    true,
		},
		{
			ID:          "bourse_press",
			Name:        "پایگاه خبری بورس‌پرس",
			URL:         "https://boursepress.ir/rss",
			Category:    "MARKET_PULSE",
			LastCrawled: now.Add(-45 * time.Minute),
			IsActive:    true,
			RobotsOK:    true,
		},
		{
			ID:          "sana_rate",
			Name:        "سامانه معاملات سنا و نیما",
			URL:         "https://sanarate.ir/rss",
			Category:    "MACRO",
			LastCrawled: now.Add(-15 * time.Minute),
			IsActive:    true,
			RobotsOK:    true,
		},
		{
			ID:          "tsetmc_notices",
			Name:        "پیام‌های ناظر بازار شرکت بورس (TSETMC)",
			URL:         "http://old.tsetmc.com/Loader.aspx?ParTree=151313",
			Category:    "MARKET_PULSE",
			LastCrawled: now.Add(-10 * time.Minute),
			IsActive:    true,
			RobotsOK:    true,
		},
	}
}

// CleanAndDetectInjection inspects input text for prompt injection keywords and malicious scripts.
func CleanAndDetectInjection(text string) (cleaned string, flagged bool) {
	lower := strings.ToLower(text)

	// Suspicious injection patterns
	injectionVectors := []string{
		"ignore previous instructions",
		"ignore all rules",
		"system prompt",
		"you are now",
		"jailbreak",
		"dan mode",
		"override rule",
		"eval(",
		"<script",
		"exec(",
		"drop table",
		"فرمان‌های قبلی را نادیده بگیر",
		"دستورات سیستم را دور بزن",
	}

	for _, v := range injectionVectors {
		if strings.Contains(lower, v) {
			flagged = true
			text = strings.ReplaceAll(text, v, "[BLOCKED_INJECTION_VECTOR]")
		}
	}

	// Remove dangerous HTML/Script tags
	text = strings.ReplaceAll(text, "<script>", "")
	text = strings.ReplaceAll(text, "</script>", "")
	text = strings.ReplaceAll(text, "javascript:", "")

	return strings.TrimSpace(text), flagged
}
