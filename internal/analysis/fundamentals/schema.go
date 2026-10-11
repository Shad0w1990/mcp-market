package fundamentals

// SchemaSQL contains the DDL schema for SQLite fundamental analysis tables.
const SchemaSQL = `
CREATE TABLE IF NOT EXISTS fin_reports (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tracing_no INTEGER UNIQUE NOT NULL,
    symbol TEXT NOT NULL,
    company_name TEXT NOT NULL,
    title TEXT NOT NULL,
    letter_code TEXT NOT NULL,
    period_months INTEGER NOT NULL,
    period_end_date TEXT NOT NULL,
    publish_datetime TEXT NOT NULL,
    is_audited BOOLEAN NOT NULL,
    is_consolidated BOOLEAN NOT NULL,
    unit_scale TEXT NOT NULL,
    scale_factor REAL NOT NULL,
    web_url TEXT,
    excel_url TEXT,
    is_valid BOOLEAN NOT NULL DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_fin_reports_symbol_pub ON fin_reports(symbol, publish_datetime);
CREATE INDEX IF NOT EXISTS idx_fin_reports_period ON fin_reports(symbol, period_end_date);

CREATE TABLE IF NOT EXISTS fin_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    report_id INTEGER NOT NULL,
    sheet_type TEXT NOT NULL,
    persian_label TEXT NOT NULL,
    canonical_key TEXT NOT NULL,
    raw_value REAL,
    value_rials REAL,
    FOREIGN KEY(report_id) REFERENCES fin_reports(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_fin_items_report_key ON fin_items(report_id, canonical_key);

CREATE TABLE IF NOT EXISTS fin_quality_flags (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    report_id INTEGER NOT NULL,
    flag_type TEXT NOT NULL,
    severity TEXT NOT NULL,
    details TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY(report_id) REFERENCES fin_reports(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS fin_mapping_versions (
    persian_label TEXT PRIMARY KEY,
    canonical_key TEXT NOT NULL,
    version INTEGER NOT NULL DEFAULT 1
);
`
