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

export interface FeatureDef {
  id: string;
  name: string;
  category: 'trend' | 'momentum' | 'volatility' | 'volume' | 'money_flow' | 'statistical' | 'cautionary' | 'orderbook' | 'fundamental';
  warmup_bars: number;
  unit: string;
  description: string;
  forward_only?: boolean;
  tags?: string[];
}

export interface HorizonStats {
  horizon: number;
  mean_ic: number;
  std_ic: number;
  icir: number;
  t_stat: number;
  p_value: number;
  positive_ic_ratio: number;
  top_quantile_return: number;
  bot_quantile_return: number;
  quantile_spread: number;
}

export interface EvaluationResult {
  formula_id: string;
  formula_name: string;
  node_count: number;
  horizons: Record<number, HorizonStats>;
  primary_horizon: number;
  primary_icir: number;
  penalized_score: number;
  deflated_sharpe: number;
  bootstrap_p_value: number;
  negative_control_pass: boolean;
  positive_control_pass: boolean;
  holdout_stats?: HorizonStats | null;
  holdout_passed: boolean;
}

export interface Candidate {
  formula: {
    id: string;
    name: string;
    root: any;
  };
  result: EvaluationResult;
}

export interface ManagedFormula {
  id: string;
  name: string;
  status: 'proposed' | 'screened' | 'validated' | 'holdout_passed' | 'paper_tracking' | 'awaiting_approval' | 'active' | 'retired';
  frozen_ast_json: string;
  validation_result?: EvaluationResult | null;
  paper_days_completed: number;
  min_paper_days: number;
  created_at: string;
  activated_at?: string | null;
  retired_at?: string | null;
  rolling_ic: number;
  drift_warning: boolean;
  drift_details?: string;
}

export interface AssetBreakdown {
  cash_and_equivalents_pct?: number | null;
  short_term_invest_pct?: number | null;
  receivables_pct?: number | null;
  inventory_pct?: number | null;
  prepayments_pct?: number | null;
  fixed_assets_pct?: number | null;
  long_term_invest_pct?: number | null;
  other_assets_pct?: number | null;
  total_assets_rials?: number | null;
}

export interface FinancialRatios {
  symbol: string;
  period_months: number;
  period_end_date: string;
  industry_type: string;
  price_basis_note?: string;
  current_ratio?: number | null;
  quick_ratio?: number | null;
  cash_ratio?: number | null;
  debt_to_assets?: number | null;
  debt_to_equity?: number | null;
  financial_leverage?: number | null;
  interest_coverage?: number | null;
  asset_turnover?: number | null;
  gross_margin?: number | null;
  operating_margin?: number | null;
  net_margin?: number | null;
  roa?: number | null;
  roe?: number | null;
  book_value_per_share?: number | null;
  price_to_book?: number | null;
  eps?: number | null;
  price_to_earnings?: number | null;
  accruals_ratio?: number | null;
  cash_to_net_income?: number | null;
  yoy_revenue_growth?: number | null;
  yoy_net_income_growth?: number | null;
}

export interface FundamentalsSummary {
  symbol: string;
  is_demo_fixture?: boolean;
  report?: any;
  asset_breakdown: AssetBreakdown;
  ratios: FinancialRatios;
}

export interface Watchlist {
  id: string;
  name: string;
  symbols: string[];
  created_at: string;
  updated_at: string;
}

export interface WatchlistItemData {
  symbol: string;
  ins_code?: string;
  company_name: string;
  last_price: number;
  close_price: number;
  yesterday_price: number;
  price_change: number;
  price_change_pct: number;
  close_change_pct: number;
  high_price: number;
  low_price: number;
  volume: number;
  value: number;
  trades_count: number;
  status: string;
  buyer_power_ratio?: number | null;
  has_error?: boolean;
  error_message?: string;
}

export interface OrderBookLevel {
  level: number;
  order_count: number;
  volume: number;
  price: number;
}

export interface OrderBookData {
  ins_code: string;
  symbol: string;
  depth: number;
  has_orders: boolean;
  bids: OrderBookLevel[];
  asks: OrderBookLevel[];
}

export interface ClientTypeBreakdown {
  buy_volume: number;
  buy_count: number;
  sell_volume: number;
  sell_count: number;
  net_volume: number;
  per_capita_buy?: number | null;
  per_capita_sell?: number | null;
}

export interface ClientTypeData {
  ins_code: string;
  symbol: string;
  individual: ClientTypeBreakdown;
  institutional: ClientTypeBreakdown;
  buyer_power_ratio?: number | null;
  ownership_flow?: string | null;
}

export interface HistoryDailyRecord {
  date_shamsi: string;
  date_gregorian: string;
  date_raw: number;
  closing_price: number;
  last_trade_price: number;
  first_price?: number | null;
  yesterday_price: number;
  min_price?: number | null;
  max_price?: number | null;
  price_change: number;
  price_change_percent: number;
  trade_count: number;
  trade_volume: number;
  trade_value: number;
}

export interface SymbolPriceData {
  ins_code: string;
  symbol: string;
  is_adjusted: boolean;
  closing_price: number;
  last_trade_price: number;
  yesterday_price: number;
  first_price?: number | null;
  price_change: number;
  price_change_percent: number;
  closing_price_change: number;
  closing_price_change_percent: number;
  day_min_price?: number | null;
  day_max_price?: number | null;
  trade_volume: number;
  trade_value: number;
  trade_count: number;
  symbol_state: string;
  symbol_state_code?: string;
  is_halted: boolean;
  last_trade_time?: string | null;
}

export interface SymbolInfoData {
  identity: {
    ins_code: string;
    symbol: string;
    company_name: string;
    english_name?: string | null;
    isin?: string | null;
    sector_code?: string | null;
    sector_name?: string | null;
    market_flow: string;
    market_board: string;
  };
  market_parameters: {
    base_volume: number;
    total_shares?: number | null;
    permitted_min_price?: number | null;
    permitted_max_price?: number | null;
  };
  fundamental_indicators?: {
    eps?: number | null;
    eps_raw?: string | null;
    sector_pe?: number | null;
    psr?: number | null;
  };
  price_limits_history?: {
    week_min_price?: number | null;
    week_max_price?: number | null;
    year_min_price?: number | null;
    year_max_price?: number | null;
  };
}

export interface SymbolDetailsData {
  symbol: string;
  ins_code: string;
  info?: SymbolInfoData | null;
  price?: SymbolPriceData | null;
  order_book?: OrderBookData | null;
  client_type?: ClientTypeData | null;
  history?: HistoryDailyRecord[] | null;
}

export interface IndicatorConfig {
  sma_periods?: number[];
  ema_periods?: number[];
  rsi_period?: number;
  macd_fast?: number;
  macd_slow?: number;
  macd_signal?: number;
  bb_period?: number;
  bb_std_dev_mult?: number;
  atr_period?: number;
  volume_sma_period?: number;
  price_source?: 'closing' | 'last_trade';
}

export interface BollingerValue {
  upper?: number | null;
  middle?: number | null;
  lower?: number | null;
  bandwidth?: number | null;
  percent_b?: number | null;
}

export interface MACDValue {
  macd?: number | null;
  signal?: number | null;
  histogram?: number | null;
}

export interface VolumeAnalysis {
  current_volume: number;
  average_volume?: number | null;
  volume_ratio?: number | null;
}

export interface LatestSummary {
  date: string;
  date_shamsi: string;
  close: number;
  price_change_percent?: number | null;
  sma: Record<string, number | null>;
  ema: Record<string, number | null>;
  rsi?: number | null;
  macd?: MACDValue | null;
  bollinger_bands?: BollingerValue | null;
  atr?: number | null;
  volume?: VolumeAnalysis | null;
}

export interface BarAnalysis {
  date: string;
  date_shamsi: string;
  close: number;
  price_change_percent?: number | null;
  sma?: Record<string, number | null>;
  ema?: Record<string, number | null>;
  rsi?: number | null;
  macd?: MACDValue | null;
  bollinger_bands?: BollingerValue | null;
  atr?: number | null;
  volume?: VolumeAnalysis | null;
}

export interface TechnicalAnalysisResult {
  symbol: string;
  ins_code: string;
  candle_count: number;
  is_adjusted: boolean;
  price_source_used: string;
  config_used: IndicatorConfig;
  latest: LatestSummary;
  recent_series: BarAnalysis[];
  warmup_notes?: string[];
  disclaimer: string;
}

export interface CodalAttachmentInfo {
  format: string;
  url: string;
  extractable: boolean;
  description: string;
}

export interface CodalDisclosureItem {
  tracing_no: number;
  symbol: string;
  company_name: string;
  title: string;
  letter_code: string;
  publish_date_shamsi: string;
  publish_date_gregorian?: string | null;
  sent_date_shamsi?: string | null;
  sent_date_gregorian?: string | null;
  financial_period_shamsi?: string | null;
  financial_period_iso?: string | null;
  web_url: string;
  pdf_url?: string | null;
  excel_url?: string | null;
  has_html: boolean;
  has_pdf: boolean;
  has_excel: boolean;
  is_audited: boolean;
  is_estimate: boolean;
  under_supervision: boolean;
  supervision_desc?: string | null;
  attachment_type: string;
  extraction_capability?: string;
  provenance?: Record<string, string>;
  fetched_at?: string;
  from_cache?: boolean;
  cache_age_seconds?: number;
}

export interface CodalSearchParams {
  symbol?: string;
  company_name?: string;
  category?: number;
  letter_code?: string;
  from_date?: string;
  to_date?: string;
  page?: number;
  page_size?: number;
  tracing_no?: number;
  audited_only?: boolean;
}

export interface CodalSearchResult {
  page: number;
  page_size: number;
  total_results: number;
  total_pages: number;
  count: number;
  results: CodalDisclosureItem[];
  fetched_at?: string;
  from_cache?: boolean;
  cache_age_seconds?: number;
}

export interface CodalAnnouncementSummary {
  tracing_no: number;
  symbol: string;
  company_name: string;
  title: string;
  letter_code: string;
  category: string;
  publish_date_shamsi: string;
  publish_date_gregorian?: string | null;
  web_url: string;
  verified_metadata: Record<string, any>;
  missing_data: string[];
  available_attachments: CodalAttachmentInfo[];
  safety_notice: string;
  fetched_at?: string;
  from_cache?: boolean;
  cache_age_seconds?: number;
}

export interface CodalCompanyReportsResult {
  symbol: string;
  company_name?: string | null;
  total_found: number;
  page: number;
  disclosures: CodalDisclosureItem[];
  fetched_at?: string;
  from_cache?: boolean;
  cache_age_seconds?: number;
}

export type ScreenerOperator = 'gt' | 'gte' | 'lt' | 'lte' | 'eq' | 'neq' | 'between';

export interface FilterCriterion {
  field: string;
  operator: ScreenerOperator;
  value: number;
  value2?: number;
  string_value?: string;
}

export interface RankingFactor {
  field: string;
  weight: number;
  higher_is_better: boolean;
}

export interface ScreenerConfig {
  name: string;
  description?: string;
  filters: FilterCriterion[];
  ranking: RankingFactor[];
  exclude_suspended: boolean;
  exclude_locked_queues: boolean;
  min_trade_value: number;
}

export interface ScreenerPreset {
  id: string;
  name: string;
  description: string;
  config: ScreenerConfig;
  is_builtin: boolean;
  created_at: string;
  updated_at: string;
}

export interface FactorScoreDetail {
  field: string;
  raw_value: number;
  normalized: number;
  weight: number;
  weighted_score: number;
  higher_is_better: boolean;
}

export interface RankedSymbol {
  rank: number;
  symbol: string;
  ins_code: string;
  company_name: string;
  status: string;
  last_price: number;
  price_change_pct: number;
  trade_value: number;
  composite_score: number;
  factor_scores: Record<string, FactorScoreDetail>;
  raw_metrics: Record<string, number>;
}

export interface ExcludedSymbol {
  symbol: string;
  company_name?: string;
  reasons: string[];
}

export interface ScreeningResult {
  timestamp: string;
  total_universe_count: number;
  passed_count: number;
  excluded_count: number;
  results: RankedSymbol[];
  excluded: ExcludedSymbol[];
  config_used: ScreenerConfig;
  statutory_disclaimer: string;
}

export interface ScreenRequest {
  config: ScreenerConfig;
  universe?: any[];
}

export interface LMStudioSettings {
  base_url: string;
  chat_model: string;
  research_model: string;
  timeout_seconds: number;
  temperature: number;
  max_tokens: number;
}

export interface LMStudioStatus {
  reachable: boolean;
  base_url: string;
  loaded_models: string[];
  active_chat_model: string;
  active_research_model: string;
  latency_ms: number;
  checked_at: string;
  error?: string;
}

export interface FactualMismatch {
  number: number;
  context: string;
  message: string;
}

export interface AskRequest {
  prompt: string;
  system_prompt?: string;
  use_model: string; // "chat" or "research"
  model_override?: string;
  verify_numbers?: boolean;
  allowed_numbers?: number[];
}

export interface AskResponse {
  content: string;
  reasoning_content: string;
  model_used: string;
  warnings: string[];
  mismatches: FactualMismatch[];
  statutory_disclaimer: string;
}

export interface FeeModel {
  buy_fee_rate: number;
  sell_fee_rate: number;
  slippage_rate: number;
  daily_price_limit_pct: number;
}

export interface TradeExecution {
  id: string;
  symbol: string;
  sector: string;
  side: 'BUY' | 'SELL';
  date: string;
  price: number;
  shares: number;
  gross_amount: number;
  fee: number;
  net_amount: number;
  reason: string;
  pnl?: number;
  pnl_pct?: number;
}

export interface DailyEquity {
  date: string;
  cash: number;
  holdings_value: number;
  total_equity: number;
  daily_return_pct: number;
  drawdown_pct?: number;
  benchmark_value: number;
  benchmark_daily_return: number;
  active_positions_count: number;
}

export interface PerformanceMetrics {
  initial_capital: number;
  final_equity: number;
  total_return_pct: number;
  cagr: number;
  benchmark_return_pct: number;
  alpha: number;
  beta: number;
  sharpe_ratio: number;
  sortino_ratio: number;
  max_drawdown_pct: number;
  max_drawdown_days: number;
  calmar_ratio: number;
  total_trades: number;
  winning_trades: number;
  losing_trades: number;
  win_rate_pct: number;
  profit_factor: number;
  average_win: number;
  average_loss: number;
  total_fees_paid: number;
}

export interface SectorPerformance {
  sector: string;
  total_trades: number;
  winning_count: number;
  win_rate_pct: number;
  realized_pnl: number;
  return_pct?: number;
}

export interface LiquidityDecilePerformance {
  decile: number;
  total_trades: number;
  winning_count: number;
  win_rate_pct: number;
  realized_pnl: number;
}

export interface BacktestRequest {
  strategy_id: string;
  initial_capital: number;
  start_date?: string;
  end_date?: string;
  symbols?: string[];
  fee_model: FeeModel;
  max_positions: number;
  allocation_pct: number;
  enforce_limit_locks: boolean;
  enforce_suspension: boolean;
  parameters?: Record<string, number>;
}

export interface BacktestResult {
  strategy_id: string;
  strategy_name: string;
  config: BacktestRequest;
  metrics: PerformanceMetrics;
  equity_curve: DailyEquity[];
  trades: TradeExecution[];
  sector_breakdown: SectorPerformance[];
  liquidity_breakdown: LiquidityDecilePerformance[];
  statutory_disclaimer: string;
}

export interface StrategyInfo {
  id: string;
  name: string;
  description: string;
  default_params: Record<string, number>;
}

export interface VerificationMetric {
  horizon_days: number;
  target_date: string;
  spearman_correlation: number;
  top_decile_return_pct: number;
  bottom_decile_return_pct: number;
  long_short_spread_pct: number;
  equal_weight_market_return_pct: number;
  excess_return_over_market_pct: number;
  random_selection_return_pct: number;
  excess_return_over_random_pct: number;
  symbols_evaluated: number;
  realized_returns?: Record<string, number>;
}

export interface SelfVerificationReport {
  formula_id: string;
  formula_name: string;
  mode: string;
  cutoff_date: string;
  snapshot_hash: string;
  horizons: Record<number, VerificationMetric>;
  rolling_ic: number;
  drift_status: string;
  drift_warning: boolean;
  drift_details?: string;
  verified_at: string;
  statutory_disclaimer: string;
}

export interface VerifyRequest {
  formula_id?: string;
  cutoff_date?: string;
  horizons?: number[];
  mode?: string;
  seed?: number;
}

export interface ResearchHypothesis {
  id: string;
  title: string;
  rationale: string;
  target_sector: string;
  required_features: string[];
  formula_ast_json: string;
  parameters?: Record<string, number>;
  proposed_by: string;
  created_at: string;
  owner_approved: boolean;
  approved_at?: string;
}

export interface WalkForwardConfig {
  train_window_days: number;
  test_window_days: number;
  step_days: number;
  initial_capital: number;
  fee_model: FeeModel;
}

export interface WalkForwardWindowResult {
  window_index: number;
  train_start: string;
  train_end: string;
  test_start: string;
  test_end: string;
  train_cagr: number;
  train_sharpe: number;
  train_max_dd: number;
  test_cagr: number;
  test_sharpe: number;
  test_max_dd: number;
  degradation_pct: number;
}

export interface WalkForwardResult {
  hypothesis_id: string;
  hypothesis_title: string;
  windows: WalkForwardWindowResult[];
  overall_train_sharpe: number;
  overall_test_sharpe: number;
  efficiency_ratio: number;
  stability_score: number;
  overfitting_risk: string; // "LOW" | "MEDIUM" | "HIGH"
  drift_warning: boolean;
  statutory_disclaimer: string;
}

export interface BaselineStrategyMeta {
  id: string;
  name: string;
  description: string;
  type?: string;
  test_cagr?: number;
  test_return?: number;
  test_sharpe: number;
  test_max_dd?: number;
  alpha_spread?: number;
  alpha_return_spread?: number;
  is_negative_control?: boolean;
  is_estimated?: boolean;
}

export interface WalkForwardRequest {
  hypothesis: ResearchHypothesis;
  strategy_id: string;
  config: WalkForwardConfig;
  symbols?: string[];
}

export interface WalkForwardResponse {
  result: WalkForwardResult;
  baselines: BaselineStrategyMeta[];
  is_simulated?: boolean;
  data_source?: string;
}

export type MacroCategory =
  | 'CURRENCY'
  | 'GOLD'
  | 'ENERGY'
  | 'METALS'
  | 'PETROCHEM'
  | 'RATES'
  | 'INFLATION';

export interface MacroIndicator {
  id: string;
  name: string;
  category: MacroCategory;
  unit: string;
  value: number;
  previous_value: number;
  change_pct: number;
  published_at: string;
  trading_session_effective: string;
  source: string;
  is_available: boolean;
  is_stale: boolean;
  feature_candidate_key: string;
  notes?: string;
}

export interface MacroSeriesPoint {
  date: string;
  value: number;
  change_pct: number;
}

export interface MacroSeries {
  indicator_id: string;
  name: string;
  unit: string;
  points: MacroSeriesPoint[];
}

export interface MacroSnapshot {
  as_of: string;
  indicators: MacroIndicator[];
  candidate_feature_keys: string[];
  statutory_disclaimer: string;
}

export interface IdeaSource {
  id: string;
  name: string;
  url: string;
  category: string;
  last_crawled: string;
  is_active: boolean;
  robots_ok: boolean;
}

export interface MinedIdea {
  id: string;
  source_article_id: string;
  original_headline: string;
  suggested_title: string;
  rationale: string;
  target_sector: string;
  formula_ast_json: string;
  required_features: string[];
  confidence_score: number;
  injection_flagged: boolean;
  mined_at: string;
}

export interface MineIdeasRequest {
  source_ids?: string[];
  max_items?: number;
  sector?: string;
}

export interface MinedIdeasResult {
  ideas: MinedIdea[];
  processed_articles: number;
  neutralized_attacks: number;
  embedding_score: number;
  statutory_disclaimer: string;
}

export interface EmbeddingSample {
  text_a: string;
  text_b: string;
  similarity: number;
  is_semantic: boolean;
}

export interface EmbeddingBenchmarkResult {
  model_name: string;
  language: string;
  domain_corpus: string;
  cosine_precision: number;
  negative_control_sep: number;
  evaluated_pairs_count: number;
  sample_benchmarks: EmbeddingSample[];
  is_qualified: boolean;
  statutory_disclaimer: string;
}

export type EventCategory =
  | 'DIVIDEND_CAPITAL'
  | 'FX_POLICY'
  | 'ENERGY_RATIONING'
  | 'GEOPOLITICAL_STRESS'
  | 'INTEREST_RATE_SHIFT'
  | 'COMMODITY_SHOCK';

export interface HistoricalEvent {
  id: string;
  title: string;
  category: EventCategory;
  date: string;
  sector: string;
  affected_symbols: string[];
  event_window_days: number;
  abnormal_return_pct: number;
  cumulative_abnormal_return_pct: number;
  is_overlapping: boolean;
  sample_count: number;
  is_statistically_significant: boolean;
}

export interface EventStudySummary {
  category: EventCategory;
  title: string;
  event_count: number;
  mean_car: number;
  median_car: number;
  win_rate_pct: number;
  overlapping_count: number;
  sample_warning?: string;
}

export interface RiskFlag {
  id: string;
  title: string;
  type: string;
  severity: string;
  active_since: string;
  effective_trading_session: string;
  is_stress_test_only: boolean;
  scenario_description: string;
  estimated_market_shock_pct: number;
}

export interface EventStudyReport {
  studies: EventStudySummary[];
  active_risk_flags: RiskFlag[];
  recent_events: HistoricalEvent[];
  statutory_disclaimer: string;
}

// === Golden Selector Types ===
export type MarketCategory = 'بورس' | 'فرابورس' | 'پایه' | 'سایر';
export type BuyabilityStatus =
  | 'READY_TO_BUY'
  | 'MODERATE_LIQUIDITY'
  | 'LOCKED_BUY_QUEUE'
  | 'LOCKED_SELL_QUEUE'
  | 'SUSPENDED_HALTED';

export interface FactorBreakdown {
  smart_money_score: number;
  technical_score: number;
  fundamental_score: number;
  buyability_score: number;
  psychology_score?: number;
  forecast_score?: number;
  institutional_safety_score?: number;
  price_action_score?: number;
}

export interface DynamicMarketRegime {
  asset_class: string;
  detected_limit_pct: number;
  upper_limit_pct: number;
  lower_limit_pct: number;
  is_asymmetric_band: boolean;
  is_restricted_emergency: boolean;
  has_base_volume: boolean;
  volume_fill_ratio: number;
  is_likely_closing_starved: boolean;
  next_trading_session_date: string;
  days_until_next_session: number;
  weekend_risk_penalty_factor: number;
  market_phase: string;
}

export interface PriceActionMetrics {
  symbol?: string;
  primary_pattern: string;
  market_structure?: string;
  body_ratio_pct?: number;
  lower_wick_ratio_pct?: number;
  upper_wick_ratio_pct?: number;
  is_bullish_rejection?: boolean;
  is_bearish_rejection?: boolean;
  is_stopping_volume?: boolean;
  has_bullish_fvg?: boolean;
  fvg_size_pct?: number;
  price_action_score: number;
  price_action_signals?: string[];
}

export interface MarketTrendSnapshot {
  timestamp: string;
  regime: string;
  retail_equities_net_flow: number;
  fixed_income_net_flow: number;
  capital_flight_ratio: number;
  capital_flight_severity: string;
  total_market_trade_value: number;
  advance_decline_ratio: number;
  buy_to_sell_queue_ratio: number;
  analysis_summary: string;
  weekend_risk_factor: number;
}

export interface InstitutionalSellMetrics {
  legal_sell_volume_pct: number;
  legal_buy_volume_pct: number;
  legal_net_volume: number;
  legal_seller_power_ratio: number;
  is_selling_at_upper_limit: boolean;
  retail_absorption_rate: number;
  dump_level: string;
  penalty_discount_factor: number;
  warning_message?: string;
}

export interface StockPsychologyMetrics {
  last_vs_close_spread_pct: number;
  closing_strength_score: number;
  fear_greed_index: number;
  sentiment: string;
  late_session_aggression: string;
  fake_queue_suspected: boolean;
  psychology_score: number;
  psychology_insights: string[];
}

export interface TrendForecastResult {
  symbol: string;
  company_name: string;
  evaluation_horizon: string;
  forecast_1d: string;
  forecast_3d: string;
  confidence_score: number;
  expected_return_pct_3d: number;
  market_alignment_factor: number;
  catalyst_drivers: string[];
  risk_headwinds: string[];
  forecasting_summary: string;
}

export interface BottomReversalMetrics {
  symbol?: string;
  is_at_correction_bottom?: boolean;
  reversal_confidence_score: number;
  reversal_score?: number;
  exhaustion_stage: string;
  estimated_correction_pct?: number;
  volume_dry_up_ratio?: number;
  buyer_power_at_dip: number;
  smart_money_accumulation?: boolean;
  rsi_slope_positive?: boolean;
  macd_hist_positive_ticking?: boolean;
  late_session_demand_spike?: boolean;
  institutional_support?: boolean;
  margin_of_safety?: number;
  piotroski_score?: number;
  price_action?: PriceActionMetrics;
  reversal_catalysts: string[];
  warning_risks?: string[];
}

export interface ScoredGoldenSymbol {
  rank: number;
  symbol: string;
  ins_code: string;
  company_name: string;
  market: MarketCategory;
  market_board: string;
  sector_name?: string;
  last_price: number;
  price_change_pct: number;
  value: number;
  buyer_power_ratio?: number;
  composite_score: number;
  factors: FactorBreakdown;
  buyability_status: BuyabilityStatus;
  execution_prob: number;
  regime?: DynamicMarketRegime;
  intrinsic_value?: number;
  margin_of_safety?: number;
  piotroski_score?: number;
  institutional?: InstitutionalSellMetrics;
  psychology?: StockPsychologyMetrics;
  forecast?: TrendForecastResult;
  bottom_reversal?: BottomReversalMetrics;
  price_action?: PriceActionMetrics;
  why_selected: string[];
  risk_notes?: string[];
}

export interface MarketGroupPicks {
  market: MarketCategory;
  total_evaluated: number;
  eligible_count: number;
  top_5: ScoredGoldenSymbol[];
}

export interface SectorGroupPicks {
  sector: string;
  total_evaluated: number;
  eligible_count: number;
  top_5: ScoredGoldenSymbol[];
}

export interface GoldenConfig {
  min_trade_value: number;
  min_buyer_power_ratio: number;
  exclude_locked_buy_queues: boolean;
  max_allowed_queue_ratio: number;
  exclude_suspended: boolean;
  exclude_hostile_institutional_dumps: boolean;
  smart_money_weight: number;
  fundamental_weight: number;
  psychology_weight: number;
  forecast_weight: number;
  price_action_weight: number;
  technical_weight: number;
  buyability_weight: number;
}

export interface GoldenScreenResult {
  evaluated_at: string;
  total_universe_count: number;
  excluded_suspended: number;
  excluded_locked_queue: number;
  excluded_low_liquidity: number;
  excluded_institutional_dump: number;
  market_categories: Record<string, MarketGroupPicks>;
  sector_categories?: Record<string, SectorGroupPicks>;
  final_golden_5: ScoredGoldenSymbol[];
  bottom_reversal_picks?: ScoredGoldenSymbol[];
  market_trend?: MarketTrendSnapshot;
  statutory_disclaimer: string;
}

export interface GoldenBacktestRequest {
  lookback_days: number;
  horizon_days: number;
  initial_capital: number;
  fee_model: FeeModel;
}

export interface HistoricalPickPerformance {
  symbol: string;
  company_name: string;
  market: MarketCategory;
  selection_date: string;
  selection_price: number;
  intrinsic_value: number;
  margin_of_safety: number;
  is_fillable_next_day: boolean;
  execution_price: number;
  price_t1: number;
  price_t3: number;
  price_t5: number;
  net_return_1d: number;
  net_return_3d: number;
  net_return_5d: number;
  is_win: boolean;
}

export interface HistoricalDayResult {
  date: string;
  evaluated_count: number;
  excluded_locked_queue: number;
  top_picks: HistoricalPickPerformance[];
  day_benchmark_return: number;
  day_average_return: number;
}

export interface GoldenBacktestSummary {
  lookback_sessions: number;
  total_picks_evaluated: number;
  fillable_picks_count: number;
  fillable_success_rate: number;
  win_rate_1d: number;
  win_rate_3d: number;
  win_rate_5d: number;
  average_net_return_1d: number;
  average_net_return_3d: number;
  average_net_return_5d: number;
  cumulative_return_net: number;
  benchmark_return_net: number;
  alpha_vs_benchmark: number;
  locked_queues_avoided: number;
  is_simulated: boolean;
  data_source: string;
  sessions: HistoricalDayResult[];
  statutory_disclaimer: string;
}

export interface GoldenOptimizationCandidate {
  config: GoldenConfig;
  win_rate: number;
  average_net_return: number;
  profit_factor: number;
  sharpe_ratio: number;
  max_drawdown: number;
  fillable_success_rate: number;
  composite_score_rank: number;
}

export interface GoldenOptimizationReport {
  total_windows_evaluated: number;
  historical_span_years: number;
  total_permutations: number;
  baseline_metrics: GoldenOptimizationCandidate;
  optimal_metrics: GoldenOptimizationCandidate;
  top_parameter_sets: GoldenOptimizationCandidate[];
  regime_performance: Record<string, number>;
  is_simulated: boolean;
  data_source: string;
  statutory_disclaimer: string;
}

export interface GoldenOptimizationRequest {
  lookback_windows: number;
  target_objective: 'max_sharpe' | 'max_winrate' | 'min_drawdown' | 'balanced';
  custom_initial_config?: GoldenConfig;
  auto_apply_to_engine: boolean;
}

export interface DynamicOptimizationResult {
  evaluated_at: string;
  windows_tested: number;
  objective_used: string;
  applied_to_engine: boolean;
  baseline_metrics: GoldenOptimizationCandidate;
  optimal_metrics: GoldenOptimizationCandidate;
  top_ranked_permutations: GoldenOptimizationCandidate[];
  improvement_summary: string;
  regime_win_rates: Record<string, number>;
  is_simulated: boolean;
  data_source: string;
}



