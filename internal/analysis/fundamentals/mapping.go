package fundamentals

import (
	"strings"
	"sync"

	"mcp-market/internal/normalizer"
)

// MappingRegistry maps normalized Persian labels to canonical keys with version tracking.
type MappingRegistry struct {
	mu       sync.RWMutex
	mappings map[string]string // normalized Persian label -> canonical key
	versions map[string]int    // normalized Persian label -> version
}

// NewMappingRegistry creates and initializes a registry with standard Codal mappings.
func NewMappingRegistry() *MappingRegistry {
	r := &MappingRegistry{
		mappings: make(map[string]string),
		versions: make(map[string]int),
	}
	r.registerDefaults()
	return r
}

// Register registers or updates a Persian label to canonical key mapping.
func (r *MappingRegistry) Register(persianLabel, canonicalKey string, version int) {
	norm := NormalizePersianLabel(persianLabel)
	if norm == "" || canonicalKey == "" {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.mappings[norm] = canonicalKey
	if version <= 0 {
		version = 1
	}
	r.versions[norm] = version
}

// Resolve maps a Persian label to its canonical key, returning false if unmapped.
func (r *MappingRegistry) Resolve(persianLabel string) (string, bool) {
	norm := NormalizePersianLabel(persianLabel)
	r.mu.RLock()
	defer r.mu.RUnlock()

	key, ok := r.mappings[norm]
	return key, ok
}

// NormalizePersianLabel normalizes Persian text for consistent lookup.
func NormalizePersianLabel(raw string) string {
	norm := normalizer.NormalizePersian(raw)
	// Remove non-breaking spaces and redundant whitespaces
	norm = strings.ReplaceAll(norm, "\u200c", " ")
	norm = strings.ReplaceAll(norm, "\u00a0", " ")
	norm = strings.ReplaceAll(norm, "‌", " ")
	norm = strings.TrimSpace(norm)
	fields := strings.Fields(norm)
	return strings.Join(fields, " ")
}

func (r *MappingRegistry) registerDefaults() {
	// 1. Balance Sheet Items (ترازنامه)
	r.Register("موجودی نقد", "cash_and_equivalents", 1)
	r.Register("موجودی نقد و معادل‌های نقد", "cash_and_equivalents", 1)
	r.Register("وجوه نقد", "cash_and_equivalents", 1)

	r.Register("سرمایه‌گذاری‌های کوتاه‌مدت", "short_term_investments", 1)
	r.Register("سرمایه‌گذاری‌های کوتاه‌مدت و معادل‌های نقد", "short_term_investments", 1)

	r.Register("دریافتنی‌های تجاری و سایر دریافتنی‌ها", "trade_receivables", 1)
	r.Register("دریافتنی‌های تجاری", "trade_receivables", 1)
	r.Register("حساب‌ها و اسناد دریافتنی تجاری", "trade_receivables", 1)

	r.Register("موجودی مواد و کالا", "inventory", 1)
	r.Register("موجودی کالا", "inventory", 1)

	r.Register("پیش‌پرداخت‌ها", "prepayments", 1)
	r.Register("سفارشات و پیش‌پرداخت‌ها", "prepayments", 1)

	r.Register("جمع دارایی‌های جاری", "total_current_assets", 1)
	r.Register("جمع دارایی‌های جاری شرکت", "total_current_assets", 1)

	r.Register("دارایی‌های ثابت مشهود", "fixed_assets", 1)
	r.Register("اموال ماشین‌آلات و تجهیزات", "fixed_assets", 1)

	r.Register("سرمایه‌گذاری‌های بلندمدت", "long_term_investments", 1)
	r.Register("سرمایه‌گذاری در سهام و سایر اوراق بهادار", "long_term_investments", 1)

	r.Register("دارایی‌های نامشهود", "intangible_assets", 1)
	r.Register("سایر دارایی‌های غیرجاری", "other_non_current_assets", 1)

	r.Register("جمع دارایی‌های غیرجاری", "total_non_current_assets", 1)
	r.Register("جمع دارایی‌ها", "total_assets", 1)

	r.Register("پرداختنی‌های تجاری و سایر پرداختنی‌ها", "trade_payables", 1)
	r.Register("پرداختنی‌های تجاری", "trade_payables", 1)
	r.Register("حساب‌ها و اسناد پرداختنی تجاری", "trade_payables", 1)

	r.Register("مالیات پرداختنی", "tax_payable", 1)
	r.Register("ذخیره مالیات", "tax_payable", 1)

	r.Register("تسهیلات مالی کوتاه‌مدت", "short_term_borrowings", 1)
	r.Register("تسهیلات مالی جاری", "short_term_borrowings", 1)

	r.Register("جمع بدهی‌های جاری", "total_current_liabilities", 1)

	r.Register("تسهیلات مالی بلندمدت", "long_term_borrowings", 1)
	r.Register("تسهیلات مالی غیرجاری", "long_term_borrowings", 1)

	r.Register("جمع بدهی‌های غیرجاری", "total_non_current_liabilities", 1)
	r.Register("جمع بدهی‌ها", "total_liabilities", 1)

	r.Register("سرمایه", "stated_capital", 1)
	r.Register("سرمایه ثبت شده", "stated_capital", 1)

	r.Register("اندوخته قانونی", "legal_reserve", 1)
	r.Register("سایر اندوخته‌ها", "other_reserves", 1)

	r.Register("سود (زیان) انباشته", "retained_earnings", 1)
	r.Register("سود یا زیان انباشته", "retained_earnings", 1)

	r.Register("جمع حقوق مالکانه", "total_equity", 1)
	r.Register("جمع حقوق صاحبان سهام", "total_equity", 1)
	r.Register("جمع بدهی‌ها و حقوق مالکانه", "total_liabilities_and_equity", 1)
	r.Register("جمع بدهی‌ها و حقوق صاحبان سهام", "total_liabilities_and_equity", 1)

	// 2. Income Statement Items (سود و زیان)
	r.Register("درآمدهای عملیاتی", "operating_revenue", 1)
	r.Register("فروش خالص", "operating_revenue", 1)
	r.Register("درآمد حاصل از ارائه خدمات", "operating_revenue", 1)

	r.Register("بهای تمام‌شده درآمدهای عملیاتی", "cogs", 1)
	r.Register("بهای تمام شده کالای فروش رفته", "cogs", 1)

	r.Register("سود (زیان) ناخالص", "gross_profit", 1)
	r.Register("سود یا زیان ناخالص", "gross_profit", 1)

	r.Register("هزینه‌های فروش، اداری و عمومی", "sga_expenses", 1)
	r.Register("هزینه‌های عمومی، اداری و تشکیلاتی", "sga_expenses", 1)

	r.Register("سایر درآمدهای عملیاتی", "other_operating_income", 1)
	r.Register("سایر درآمدها و هزینه‌های عملیاتی", "other_operating_income", 1)

	r.Register("سود (زیان) عملیاتی", "operating_profit", 1)
	r.Register("سود یا زیان عملیاتی", "operating_profit", 1)

	r.Register("هزینه‌های مالی", "financial_expenses", 1)
	r.Register("سایر درآمدها و هزینه‌های غیرعملیاتی", "non_operating_items", 1)

	r.Register("سود (زیان) عملیات در حال تداوم قبل از مالیات", "pre_tax_profit", 1)
	r.Register("سود (زیان) قبل از مالیات", "pre_tax_profit", 1)

	r.Register("مالیات بر درآمد", "income_tax", 1)
	r.Register("هزینه مالیات بر درآمد", "income_tax", 1)

	r.Register("سود (زیان) خالص", "net_income", 1)
	r.Register("سود یا زیان خالص", "net_income", 1)

	// 3. Cash Flow Items (جریان وجوه نقد)
	r.Register("جریان خالص ورود (خروج) نقد ناشی از فعالیت‌های عملیاتی", "operating_cash_flow", 1)
	r.Register("جریان‌های نقدی ناشی از فعالیت‌های عملیاتی", "operating_cash_flow", 1)

	r.Register("جریان خالص ورود (خروج) نقد ناشی از فعالیت‌های سرمایه‌گذاری", "investing_cash_flow", 1)
	r.Register("جریان‌های نقدی ناشی از فعالیت‌های سرمایه‌گذاری", "investing_cash_flow", 1)

	r.Register("جریان خالص ورود (خروج) نقد ناشی از فعالیت‌های تأمین مالی", "financing_cash_flow", 1)
	r.Register("جریان‌های نقدی ناشی از فعالیت‌های تأمین مالی", "financing_cash_flow", 1)

	r.Register("خالص افزایش (کاهش) در موجودی نقد", "net_cash_flow", 1)
}
