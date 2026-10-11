// Universal Envelope and Model contracts matching IranMarketMCP specification

export type EnvelopeStatus = 'success' | 'partial_success' | 'error';

export interface EnvelopeWarning {
  code: string;
  message: string;
  severity?: 'info' | 'warning' | 'error';
}

export interface EnvelopeErrorInfo {
  code: string;
  message: string;
  retryable: boolean;
  details?: Record<string, unknown> | null;
}

export interface EnvelopeMeta {
  source: string;
  fetched_at: string;
  as_of?: string | null;
  trading_date?: string | null;
  timezone: string;
  calendar: 'gregorian' | 'solar_hijri';
  is_cached: boolean;
  cache_age_seconds: number;
  is_stale?: boolean;
  is_partial?: boolean;
  units?: Record<string, string>;
}

export interface EnvelopeResponse<T> {
  schema_version: string;
  status: EnvelopeStatus;
  data: T | null;
  meta: EnvelopeMeta | null;
  warnings: EnvelopeWarning[];
  error: EnvelopeErrorInfo | null;
}

export interface HealthData {
  status: string;
  uptime_seconds: number;
  memory_alloc_mb: number;
  total_alloc_mb: number;
  num_goroutine: number;
  offline_ready: boolean;
  app_environment: string;
  network_mode: string;
}

export interface SymbolItem {
  ins_code: string; // Strictly string (17 digits) to prevent JS float precision loss
  symbol: string;
  symbol_original?: string;
  company_name: string;
  market_flow?: string;
  market_board?: string;
  isin?: string | null;
  is_active?: boolean;
}

export interface SearchSymbolsOutput {
  query: string;
  total_found: number;
  results: SymbolItem[];
}
