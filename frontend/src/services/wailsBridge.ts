import {
  Candidate,
  CodalAnnouncementSummary,
  CodalCompanyReportsResult,
  CodalSearchParams,
  CodalSearchResult,
  EnvelopeResponse,
  FeatureDef,
  FundamentalsSummary,
  HealthData,
  IndicatorConfig,
  ManagedFormula,
  ScreenRequest,
  ScreenerPreset,
  ScreeningResult,
  SearchSymbolsOutput,
  SymbolDetailsData,
  TechnicalAnalysisResult,
  Watchlist,
  WatchlistItemData,
  LMStudioSettings,
  LMStudioStatus,
  AskRequest,
  AskResponse,
  BacktestRequest,
  BacktestResult,
  StrategyInfo,
  SelfVerificationReport,
  VerifyRequest,
  WalkForwardRequest,
  WalkForwardResponse,
  MacroSnapshot,
  MacroSeries,
  IdeaSource,
  MinedIdeasResult,
  MineIdeasRequest,
  EmbeddingBenchmarkResult,
  EventStudyReport,
  RiskFlag,
  GoldenConfig,
  GoldenScreenResult,
  GoldenBacktestRequest,
  GoldenBacktestSummary,
  GoldenOptimizationReport,
  GoldenOptimizationRequest,
  DynamicOptimizationResult,
  MarketTrendSnapshot,
  StockPsychologyMetrics,
  TrendForecastResult,
  ScoredGoldenSymbol,
  PriceActionMetrics,
} from '../types/envelope';

// Type definition for Wails window runtime bindings
declare global {
  interface Window {
    go?: {
      desktop?: {
        Service?: {
          GetHealth: () => Promise<EnvelopeResponse<HealthData>>;
          SearchSymbols: (query: string) => Promise<EnvelopeResponse<SearchSymbolsOutput>>;
          ListFeatures: () => Promise<EnvelopeResponse<FeatureDef[]>>;
          ListFormulas: () => Promise<EnvelopeResponse<ManagedFormula[]>>;
          SearchFormulas: (seed: number, maxCandidates: number) => Promise<EnvelopeResponse<Candidate[]>>;
          ApproveFormula: (formulaId: string) => Promise<EnvelopeResponse<string>>;
          RetireFormula: (formulaId: string) => Promise<EnvelopeResponse<string>>;
          GetSymbolFundamentals: (symbol: string) => Promise<EnvelopeResponse<FundamentalsSummary>>;
          GetWatchlists: () => Promise<EnvelopeResponse<Watchlist[]>>;
          CreateWatchlist: (name: string) => Promise<EnvelopeResponse<Watchlist>>;
          DeleteWatchlist: (id: string) => Promise<EnvelopeResponse<string>>;
          AddSymbolToWatchlist: (id: string, symbol: string) => Promise<EnvelopeResponse<Watchlist>>;
          RemoveSymbolFromWatchlist: (id: string, symbol: string) => Promise<EnvelopeResponse<Watchlist>>;
          GetWatchlistItems: (id: string) => Promise<EnvelopeResponse<WatchlistItemData[]>>;
          GetSymbolDetails: (symbol: string) => Promise<EnvelopeResponse<SymbolDetailsData>>;
          GetTechnicalAnalysis: (symbol: string, cfg?: IndicatorConfig) => Promise<EnvelopeResponse<TechnicalAnalysisResult>>;
          SearchCodal: (params: CodalSearchParams) => Promise<EnvelopeResponse<CodalSearchResult>>;
          GetCodalAnnouncement: (tracingNo: number) => Promise<EnvelopeResponse<CodalAnnouncementSummary>>;
          GetCodalCompanyReports: (symbol: string, page?: number) => Promise<EnvelopeResponse<CodalCompanyReportsResult>>;
          GetScreenerPresets: () => Promise<EnvelopeResponse<ScreenerPreset[]>>;
          SaveScreenerPreset: (preset: ScreenerPreset) => Promise<EnvelopeResponse<ScreenerPreset>>;
          DeleteScreenerPreset: (id: string) => Promise<EnvelopeResponse<string>>;
          RunScreener: (req: ScreenRequest) => Promise<EnvelopeResponse<ScreeningResult>>;
          GetLMStudioConfig: () => Promise<EnvelopeResponse<LMStudioSettings>>;
          SaveLMStudioConfig: (cfg: LMStudioSettings) => Promise<EnvelopeResponse<LMStudioSettings>>;
          CheckLMStudioHealth: () => Promise<EnvelopeResponse<LMStudioStatus>>;
          AskLMStudio: (req: AskRequest) => Promise<EnvelopeResponse<AskResponse>>;
          GetBacktestStrategies: () => Promise<EnvelopeResponse<StrategyInfo[]>>;
          RunBacktest: (req: BacktestRequest) => Promise<EnvelopeResponse<BacktestResult>>;
          RunPredictThenVerify: (req: VerifyRequest) => Promise<EnvelopeResponse<SelfVerificationReport>>;
          RunWalkForwardAnalysis: (req: WalkForwardRequest) => Promise<EnvelopeResponse<WalkForwardResponse>>;
          ApproveResearchHypothesis: (hypothesisId: string) => Promise<EnvelopeResponse<string>>;
          GetMacroSnapshot: () => Promise<EnvelopeResponse<MacroSnapshot>>;
          GetMacroHistory: (indicatorId: string, limit?: number) => Promise<EnvelopeResponse<MacroSeries>>;
          GetIdeaSources: () => Promise<EnvelopeResponse<IdeaSource[]>>;
          MineIdeas: (req: MineIdeasRequest) => Promise<EnvelopeResponse<MinedIdeasResult>>;
          EvaluatePersianEmbeddings: () => Promise<EnvelopeResponse<EmbeddingBenchmarkResult>>;
          GetEventStudyReport: () => Promise<EnvelopeResponse<EventStudyReport>>;
          GetRiskFlags: () => Promise<EnvelopeResponse<RiskFlag[]>>;
          RunGoldenScreener: (cfg: GoldenConfig) => Promise<EnvelopeResponse<GoldenScreenResult>>;
          RunGoldenBacktest: (req: GoldenBacktestRequest) => Promise<EnvelopeResponse<GoldenBacktestSummary>>;
          RunGoldenOptimization: () => Promise<EnvelopeResponse<GoldenOptimizationReport>>;
          RunGoldenOptimizationOnDemand: (req: GoldenOptimizationRequest) => Promise<EnvelopeResponse<DynamicOptimizationResult>>;
          GetMarketTrendAndCapitalFlight: () => Promise<EnvelopeResponse<MarketTrendSnapshot>>;
          AnalyzeStockPsychology: (symbol: string) => Promise<EnvelopeResponse<StockPsychologyMetrics>>;
          ForecastSymbolTrend: (symbol: string) => Promise<EnvelopeResponse<TrendForecastResult>>;
          GetBottomReversalPicks: () => Promise<EnvelopeResponse<ScoredGoldenSymbol[]>>;
          AnalyzePriceAction: (symbol: string) => Promise<EnvelopeResponse<PriceActionMetrics>>;
          ClearCache: () => Promise<EnvelopeResponse<boolean>>;
        };
      };
    };
  }
}

/**
 * Invokes the desktop offline health check.
 * Zero network requests are issued.
 */
export async function fetchHealth(): Promise<EnvelopeResponse<HealthData>> {
  if (window.go?.desktop?.Service?.GetHealth) {
    return await window.go.desktop.Service.GetHealth();
  }

  // Fallback for standalone browser Vite dev mode
  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      status: 'healthy',
      uptime_seconds: 42.0,
      memory_alloc_mb: 24.5,
      total_alloc_mb: 68.2,
      num_goroutine: 12,
      offline_ready: true,
      app_environment: 'desktop_dev_standalone',
      network_mode: 'on_demand',
    },
    meta: {
      source: 'desktop_system_dev',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'gregorian',
      is_cached: false,
      cache_age_seconds: 0,
    },
    warnings: [],
    error: null,
  };
}

/**
 * Invokes symbol search via Go Wails IPC.
 */
export async function searchSymbolsIPC(query: string): Promise<EnvelopeResponse<SearchSymbolsOutput>> {
  if (window.go?.desktop?.Service?.SearchSymbols) {
    return await window.go.desktop.Service.SearchSymbols(query);
  }

  // Fallback mock for browser preview
  if (!query.trim()) {
    return {
      schema_version: '1.0.0',
      status: 'error',
      data: null,
      meta: {
        source: 'desktop_system_dev',
        fetched_at: new Date().toISOString(),
        timezone: 'Asia/Tehran',
        calendar: 'gregorian',
        is_cached: false,
        cache_age_seconds: 0,
      },
      warnings: [],
      error: {
        code: 'INVALID_ARGUMENT',
        message: 'عبارت جستجو نمی‌تواند خالی باشد',
        retryable: false,
      },
    };
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      query,
      total_found: 1,
      results: [
        {
          ins_code: '46348559193224090',
          symbol: query,
          symbol_original: query,
          company_name: 'فولاد مبارکه اصفهان',
          market_flow: 'بورس اوراق بهادار تهران',
          market_board: 'بازار اول (تابلوی اصلی)',
          isin: 'IRO1FOLD0001',
          is_active: true,
        },
      ],
    },
    meta: {
      source: 'tsetmc.com',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'gregorian',
      is_cached: false,
      cache_age_seconds: 0,
      units: { ins_code: 'string_numeric_id' },
    },
    warnings: [
      {
        code: 'UNADJUSTED_PRICE',
        message: 'قیمت‌ها و محاسبات تاریخی بدون تعدیل شرکتی هستند',
        severity: 'info',
      },
    ],
    error: null,
  };
}

/**
 * Fetches all features in the P5 feature registry.
 */
export async function fetchFeatures(): Promise<EnvelopeResponse<FeatureDef[]>> {
  if (window.go?.desktop?.Service?.ListFeatures) {
    return await window.go.desktop.Service.ListFeatures();
  }

  // Standalone browser dev mock
  return {
    schema_version: '1.0.0',
    status: 'success',
    data: [
      { id: 'sma_20', name: 'SMA 20', category: 'trend', warmup_bars: 20, unit: 'price', description: 'Simple Moving Average 20' },
      { id: 'rsi_14', name: 'RSI 14', category: 'momentum', warmup_bars: 14, unit: 'oscillator', description: 'Relative Strength Index 14' },
      { id: 'atr_14', name: 'ATR 14', category: 'volatility', warmup_bars: 14, unit: 'price', description: 'Average True Range 14' },
      { id: 'buyer_power_ratio', name: 'Buyer Power Ratio', category: 'money_flow', warmup_bars: 1, unit: 'ratio', description: 'سرانه خرید به فروش حقیقی' },
      { id: 'pe_raw', name: 'Price to Earnings', category: 'fundamental', warmup_bars: 1, unit: 'ratio', description: 'نسبت قیمت به سود هر سهم Point-in-Time' },
      { id: 'pb_raw', name: 'Price to Book', category: 'fundamental', warmup_bars: 1, unit: 'ratio', description: 'نسبت قیمت به ارزش دفتری (UNADJUSTED_PRICE)' },
      { id: 'roe', name: 'Return on Equity', category: 'fundamental', warmup_bars: 1, unit: 'percent', description: 'بازدهی حقوق صاحبان سهام سالانه' },
      { id: 'debt_to_assets', name: 'Debt to Assets', category: 'fundamental', warmup_bars: 1, unit: 'ratio', description: 'نسبت کل بدهی به کل دارایی' },
    ],
    meta: {
      source: 'features_registry',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
    },
    warnings: [],
    error: null,
  };
}

/**
 * Fetches all formulas tracked in the Formula Lab lifecycle.
 */
export async function fetchFormulas(): Promise<EnvelopeResponse<ManagedFormula[]>> {
  if (window.go?.desktop?.Service?.ListFormulas) {
    return await window.go.desktop.Service.ListFormulas();
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: [],
    meta: {
      source: 'formula_lifecycle',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
    },
    warnings: [],
    error: null,
  };
}

/**
 * Executes formula search.
 */
export async function searchFormulasIPC(seed: number = 1337, maxCandidates: number = 15): Promise<EnvelopeResponse<Candidate[]>> {
  if (window.go?.desktop?.Service?.SearchFormulas) {
    return await window.go.desktop.Service.SearchFormulas(seed, maxCandidates);
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: [],
    meta: {
      source: 'formula_search_dev',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
    },
    warnings: [],
    error: null,
  };
}

/**
 * Manually activates a formula by Project Owner.
 */
export async function approveFormulaIPC(formulaId: string): Promise<EnvelopeResponse<string>> {
  if (window.go?.desktop?.Service?.ApproveFormula) {
    return await window.go.desktop.Service.ApproveFormula(formulaId);
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: `فرمول ${formulaId} با تأیید مالک فعال شد (Dev Mode)`,
    meta: null,
    warnings: [],
    error: null,
  };
}

/**
 * Decommissions a formula by Project Owner.
 */
export async function retireFormulaIPC(formulaId: string): Promise<EnvelopeResponse<string>> {
  if (window.go?.desktop?.Service?.RetireFormula) {
    return await window.go.desktop.Service.RetireFormula(formulaId);
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: `فرمول ${formulaId} بازنشسته شد (Dev Mode)`,
    meta: null,
    warnings: [],
    error: null,
  };
}

/**
 * Fetches Point-in-Time financial statement and ratios for a symbol.
 */
export async function fetchFundamentalsIPC(symbol: string): Promise<EnvelopeResponse<FundamentalsSummary>> {
  if (window.go?.desktop?.Service?.GetSymbolFundamentals) {
    return await window.go.desktop.Service.GetSymbolFundamentals(symbol);
  }

  // Fallback dev mock
  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      symbol,
      is_demo_fixture: true,
      asset_breakdown: {
        cash_and_equivalents_pct: 12.5,
        short_term_invest_pct: 8.0,
        receivables_pct: 22.0,
        inventory_pct: 18.5,
        prepayments_pct: 4.0,
        fixed_assets_pct: 25.0,
        long_term_invest_pct: 7.0,
        other_assets_pct: 3.0,
        total_assets_rials: 540000000000000,
      },
      ratios: {
        symbol,
        period_months: 6,
        period_end_date: '1403/06/31',
        industry_type: 'standard',
        price_basis_note: 'UNADJUSTED_PRICE',
        current_ratio: 1.85,
        quick_ratio: 1.15,
        cash_ratio: 0.38,
        debt_to_assets: 0.42,
        debt_to_equity: 0.72,
        financial_leverage: 1.72,
        interest_coverage: 14.8,
        gross_margin: 34.2,
        operating_margin: 28.5,
        net_margin: 24.1,
        roa: 16.5,
        roe: 28.4,
        book_value_per_share: 1250.0,
        price_to_book: 4.2,
        eps: 550.0,
        price_to_earnings: 9.5,
        accruals_ratio: 0.025,
        cash_to_net_income: 1.12,
        yoy_revenue_growth: 38.5,
        yoy_net_income_growth: 31.0,
      },
    },
    meta: {
      source: 'codal_fundamentals_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
    },
    warnings: [
      {
        code: 'DEV_MOCK_DATA',
        message: 'حالت پیش‌نمایش مرورگر: این گزارش نمونهٔ شبیه‌سازی‌شدهٔ فرانت‌اند است و دادهٔ زندهٔ کدال نیست.',
        severity: 'warning',
      },
      {
        code: 'UNADJUSTED_PRICE',
        message: 'ارزش دفتری و قیمت روز بدون اعمال تعدیلات شرکتی محاسبه شده است',
        severity: 'info',
      },
    ],
    error: null,
  };
}

/**
 * Fetches all user watchlists.
 */
export async function fetchWatchlists(): Promise<EnvelopeResponse<Watchlist[]>> {
  if (window.go?.desktop?.Service?.GetWatchlists) {
    return await window.go.desktop.Service.GetWatchlists();
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: [
      {
        id: 'default',
        name: 'دیده‌بان پیش‌فرض',
        symbols: ['فولاد', 'فملی'],
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      },
    ],
    meta: {
      source: 'watchlist_store_dev',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
    },
    warnings: [],
    error: null,
  };
}

/**
 * Creates a new watchlist.
 */
export async function createWatchlistIPC(name: string): Promise<EnvelopeResponse<Watchlist>> {
  if (window.go?.desktop?.Service?.CreateWatchlist) {
    return await window.go.desktop.Service.CreateWatchlist(name);
  }

  const id = 'wl_' + Date.now();
  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      id,
      name,
      symbols: [],
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    },
    meta: null,
    warnings: [],
    error: null,
  };
}

/**
 * Deletes a watchlist by ID.
 */
export async function deleteWatchlistIPC(id: string): Promise<EnvelopeResponse<string>> {
  if (window.go?.desktop?.Service?.DeleteWatchlist) {
    return await window.go.desktop.Service.DeleteWatchlist(id);
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: `دیده‌بان ${id} با موفقیت حذف شد`,
    meta: null,
    warnings: [],
    error: null,
  };
}

/**
 * Adds a symbol to a watchlist.
 */
export async function addSymbolToWatchlistIPC(id: string, symbol: string): Promise<EnvelopeResponse<Watchlist>> {
  if (window.go?.desktop?.Service?.AddSymbolToWatchlist) {
    return await window.go.desktop.Service.AddSymbolToWatchlist(id, symbol);
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      id,
      name: 'دیده‌بان انتخابی',
      symbols: [symbol],
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    },
    meta: null,
    warnings: [],
    error: null,
  };
}

/**
 * Removes a symbol from a watchlist.
 */
export async function removeSymbolFromWatchlistIPC(id: string, symbol: string): Promise<EnvelopeResponse<Watchlist>> {
  if (window.go?.desktop?.Service?.RemoveSymbolFromWatchlist) {
    return await window.go.desktop.Service.RemoveSymbolFromWatchlist(id, symbol);
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      id,
      name: 'دیده‌بان انتخابی',
      symbols: [],
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    },
    meta: null,
    warnings: [],
    error: null,
  };
}

/**
 * Fetches real-time market data for all symbols in a watchlist.
 */
export async function fetchWatchlistItems(id: string): Promise<EnvelopeResponse<WatchlistItemData[]>> {
  if (window.go?.desktop?.Service?.GetWatchlistItems) {
    return await window.go.desktop.Service.GetWatchlistItems(id);
  }

  // Standalone dev preview
  return {
    schema_version: '1.0.0',
    status: 'success',
    data: [
      {
        symbol: 'فولاد',
        company_name: 'فولاد مبارکه اصفهان',
        ins_code: '46348559193224090',
        last_price: 5200,
        close_price: 5180,
        yesterday_price: 5090,
        price_change: 110,
        price_change_pct: 2.15,
        close_change_pct: 1.76,
        high_price: 5250,
        low_price: 5100,
        volume: 45000000,
        value: 234000000000,
        trades_count: 8520,
        status: 'مجاز',
        buyer_power_ratio: 1.45,
        has_error: false,
        error_message: '',
      },
      {
        symbol: 'فملی',
        company_name: 'ملی صنایع مس ایران',
        ins_code: '35425587644337450',
        last_price: 7850,
        close_price: 7890,
        yesterday_price: 7920,
        price_change: -70,
        price_change_pct: -0.88,
        close_change_pct: -0.38,
        high_price: 7950,
        low_price: 7800,
        volume: 28000000,
        value: 220000000000,
        trades_count: 5310,
        status: 'مجاز',
        buyer_power_ratio: 0.92,
        has_error: false,
        error_message: '',
      },
    ],
    meta: {
      source: 'tsetmc.com',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'gregorian',
      is_cached: false,
      cache_age_seconds: 0,
    },
    warnings: [
      {
        code: 'UNADJUSTED_PRICE',
        message: 'قیمت‌ها بدون تعدیل شرکتی نمایش داده می‌شوند',
        severity: 'info',
      },
    ],
    error: null,
  };
}

/**
 * Fetches comprehensive instrument profile, live quote, order book, money flow, and daily history.
 */
export async function fetchSymbolDetailsIPC(symbol: string): Promise<EnvelopeResponse<SymbolDetailsData>> {
  if (window.go?.desktop?.Service?.GetSymbolDetails) {
    return await window.go.desktop.Service.GetSymbolDetails(symbol);
  }

  // Standalone dev preview
  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      symbol,
      ins_code: '46348559193224090',
      info: {
        identity: {
          ins_code: '46348559193224090',
          symbol,
          company_name: 'فولاد مبارکه اصفهان',
          english_name: 'Mobarakeh Steel Co.',
          isin: 'IRO1FOLD0001',
          sector_code: '27',
          sector_name: 'فلزات اساسی',
          market_flow: 'بورس اوراق بهادار تهران',
          market_board: 'بازار اول (تابلوی اصلی)',
        },
        market_parameters: {
          base_volume: 1,
          total_shares: 800000000000,
          permitted_min_price: 4950,
          permitted_max_price: 5460,
        },
        fundamental_indicators: {
          eps: 550,
          eps_raw: '550',
          sector_pe: 7.8,
          psr: 2.1,
        },
        price_limits_history: {
          week_min_price: 5010,
          week_max_price: 5350,
          year_min_price: 4200,
          year_max_price: 6800,
        },
      },
      price: {
        ins_code: '46348559193224090',
        symbol,
        is_adjusted: false,
        closing_price: 5180,
        last_trade_price: 5200,
        yesterday_price: 5090,
        first_price: 5120,
        price_change: 110,
        price_change_percent: 2.16,
        closing_price_change: 90,
        closing_price_change_percent: 1.77,
        day_min_price: 5100,
        day_max_price: 5250,
        trade_volume: 45000000,
        trade_value: 234000000000,
        trade_count: 8520,
        symbol_state: 'مجاز',
        symbol_state_code: 'A',
        is_halted: false,
        last_trade_time: '12:29:45',
      },
      order_book: {
        ins_code: '46348559193224090',
        symbol,
        depth: 5,
        has_orders: true,
        bids: [
          { level: 1, order_count: 24, volume: 850000, price: 5190 },
          { level: 2, order_count: 18, volume: 620000, price: 5180 },
          { level: 3, order_count: 12, volume: 450000, price: 5170 },
          { level: 4, order_count: 9, volume: 380000, price: 5160 },
          { level: 5, order_count: 31, volume: 1200000, price: 5150 },
        ],
        asks: [
          { level: 1, order_count: 15, volume: 420000, price: 5200 },
          { level: 2, order_count: 22, volume: 780000, price: 5210 },
          { level: 3, order_count: 14, volume: 510000, price: 5220 },
          { level: 4, order_count: 8, volume: 290000, price: 5230 },
          { level: 5, order_count: 45, volume: 1650000, price: 5240 },
        ],
      },
      client_type: {
        ins_code: '46348559193224090',
        symbol,
        individual: {
          buy_volume: 28500000,
          buy_count: 1420,
          sell_volume: 19800000,
          sell_count: 1350,
          net_volume: 8700000,
          per_capita_buy: 20070,
          per_capita_sell: 14666,
        },
        institutional: {
          buy_volume: 16500000,
          buy_count: 12,
          sell_volume: 25200000,
          sell_count: 18,
          net_volume: -8700000,
          per_capita_buy: null,
          per_capita_sell: null,
        },
        buyer_power_ratio: 1.37,
        ownership_flow: 'legal_to_real',
      },
      history: [
        {
          date_shamsi: '1405/07/20',
          date_gregorian: '2026-10-11',
          date_raw: 20261011,
          closing_price: 5180,
          last_trade_price: 5200,
          first_price: 5120,
          yesterday_price: 5090,
          min_price: 5100,
          max_price: 5250,
          price_change: 110,
          price_change_percent: 2.16,
          trade_count: 8520,
          trade_volume: 45000000,
          trade_value: 234000000000,
        },
        {
          date_shamsi: '1405/07/19',
          date_gregorian: '2026-10-10',
          date_raw: 20261010,
          closing_price: 5090,
          last_trade_price: 5080,
          first_price: 5050,
          yesterday_price: 5040,
          min_price: 5020,
          max_price: 5110,
          price_change: 40,
          price_change_percent: 0.79,
          trade_count: 6240,
          trade_volume: 32000000,
          trade_value: 162880000000,
        },
        {
          date_shamsi: '1405/07/16',
          date_gregorian: '2026-10-07',
          date_raw: 20261007,
          closing_price: 5040,
          last_trade_price: 5030,
          first_price: 5000,
          yesterday_price: 4980,
          min_price: 4970,
          max_price: 5060,
          price_change: 50,
          price_change_percent: 1.0,
          trade_count: 5800,
          trade_volume: 29000000,
          trade_value: 145500000000,
        },
      ],
    },
    meta: {
      source: 'tsetmc.com',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: { ins_code: 'string_numeric_id', price: 'IRR' },
    },
    warnings: [
      {
        code: 'UNADJUSTED_PRICE',
        message: 'قیمت‌ها و تاریخچه معاملاتی بدون تعدیل شرکتی هستند',
        severity: 'info',
      },
    ],
    error: null,
  };
}

/**
 * Executes deterministic technical analysis on recent candles of a symbol.
 */
export async function fetchTechnicalAnalysisIPC(
  symbol: string,
  cfg?: IndicatorConfig
): Promise<EnvelopeResponse<TechnicalAnalysisResult>> {
  if (window.go?.desktop?.Service?.GetTechnicalAnalysis) {
    return await window.go.desktop.Service.GetTechnicalAnalysis(symbol, cfg);
  }

  // Standalone dev preview
  const defaultCfg: IndicatorConfig = {
    sma_periods: [20, 50],
    ema_periods: [12, 26],
    rsi_period: 14,
    macd_fast: 12,
    macd_slow: 26,
    macd_signal: 9,
    bb_period: 20,
    bb_std_dev_mult: 2.0,
    atr_period: 14,
    volume_sma_period: 20,
    price_source: 'closing',
    ...cfg,
  };

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      symbol,
      ins_code: '46348559193224090',
      candle_count: 45,
      is_adjusted: false,
      price_source_used: defaultCfg.price_source || 'closing',
      config_used: defaultCfg,
      latest: {
        date: '2026-10-11',
        date_shamsi: '1405/07/20',
        close: 5180,
        price_change_percent: 2.16,
        sma: {
          sma_20: 5040,
          sma_50: null,
        },
        ema: {
          ema_12: 5110,
          ema_26: 5020,
        },
        rsi: 58.4,
        macd: {
          macd: 42.5,
          signal: 31.0,
          histogram: 11.5,
        },
        bollinger_bands: {
          upper: 5320,
          middle: 5040,
          lower: 4760,
          bandwidth: 11.11,
          percent_b: 0.75,
        },
        atr: 115.0,
        volume: {
          current_volume: 45000000,
          average_volume: 34500000,
          volume_ratio: 1.3,
        },
      },
      recent_series: [
        {
          date: '2026-10-11',
          date_shamsi: '1405/07/20',
          close: 5180,
          price_change_percent: 2.16,
          rsi: 58.4,
          macd: { macd: 42.5, signal: 31.0, histogram: 11.5 },
          bollinger_bands: { upper: 5320, middle: 5040, lower: 4760, bandwidth: 11.11, percent_b: 0.75 },
          atr: 115.0,
        },
        {
          date: '2026-10-10',
          date_shamsi: '1405/07/19',
          close: 5090,
          price_change_percent: 0.79,
          rsi: 54.2,
          macd: { macd: 36.0, signal: 28.1, histogram: 7.9 },
          bollinger_bands: { upper: 5280, middle: 5020, lower: 4760, bandwidth: 10.36, percent_b: 0.63 },
          atr: 110.0,
        },
        {
          date: '2026-10-07',
          date_shamsi: '1405/07/16',
          close: 5040,
          price_change_percent: 1.0,
          rsi: 52.0,
          macd: { macd: 31.5, signal: 26.2, histogram: 5.3 },
          bollinger_bands: { upper: 5260, middle: 5005, lower: 4750, bandwidth: 10.19, percent_b: 0.57 },
          atr: 108.0,
        },
      ],
      warmup_notes: [
        'SMA(50) به دلیل ناکافی بودن تعداد کندل‌های دریافتی (۴۵ کندل) در دوره گرم‌شدن قرار دارد و مقدار آن null است.',
      ],
      disclaimer: 'محاسبات تکنیکال صرفاً آماری و گذشته‌نگر بوده و هیچ‌گونه توصیه مالی، هدف قیمتی یا سیگنال خرید و فروش محسوب نمی‌شوند.',
    },
    meta: {
      source: 'technical_analysis_engine',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: { ins_code: 'string_numeric_id', price: 'IRR' },
    },
    warnings: [
      {
        code: 'UNADJUSTED_PRICE',
        message: 'کلیه محاسبات اندیکاتورها و میانگین‌ها بر روی داده‌های خام و بدون تعدیل شرکتی انجام شده‌اند',
        severity: 'info',
      },
    ],
    error: null,
  };
}

/**
 * Searches Codal announcements with optional filters.
 */
export async function fetchCodalSearchIPC(
  params: CodalSearchParams
): Promise<EnvelopeResponse<CodalSearchResult>> {
  if (window.go?.desktop?.Service?.SearchCodal) {
    return await window.go.desktop.Service.SearchCodal(params);
  }

  // Vite dev fallback
  const sampleDisclosures = [
    {
      tracing_no: 1258490,
      symbol: params.symbol || 'فولاد',
      company_name: 'فولاد مبارکه اصفهان',
      title: 'اطلاعات و صورت‌های مالی میاندوره‌ای دوره ۶ ماهه منتهی به ۱۴۰۳/۰۶/۳۱ (حسابرسی نشده)',
      letter_code: 'ن-۳۰',
      publish_date_shamsi: '1403/07/28',
      publish_date_gregorian: '2024-10-19',
      sent_date_shamsi: '1403/07/28 16:42:10',
      sent_date_gregorian: '2024-10-19T13:12:10Z',
      financial_period_shamsi: '1403/06/31',
      financial_period_iso: '2024-09-21',
      web_url: 'https://codal.ir/Reports/Decision.aspx?LetterSerial=1258490',
      pdf_url: 'https://codal.ir/Reports/DownloadFile.aspx?id=1258490&type=pdf',
      excel_url: 'https://codal.ir/Reports/DownloadFile.aspx?id=1258490&type=excel',
      has_html: true,
      has_pdf: true,
      has_excel: true,
      is_audited: false,
      is_estimate: false,
      under_supervision: false,
      supervision_desc: null,
      attachment_type: 'multiple',
      extraction_capability: 'HTML & Excel tabular parsing available',
    },
    {
      tracing_no: 1258310,
      symbol: params.symbol || 'فملی',
      company_name: 'ملی صنایع مس ایران',
      title: 'گزارش فعالیت ماهانه دوره ۱ ماهه منتهی به ۱۴۰۳/۰۷/۳۰',
      letter_code: 'ن-۳۱',
      publish_date_shamsi: '1403/08/05',
      publish_date_gregorian: '2024-10-26',
      sent_date_shamsi: '1403/08/05 18:05:02',
      sent_date_gregorian: '2024-10-26T14:35:02Z',
      financial_period_shamsi: '1403/07/30',
      financial_period_iso: '2024-10-21',
      web_url: 'https://codal.ir/Reports/Decision.aspx?LetterSerial=1258310',
      pdf_url: 'https://codal.ir/Reports/DownloadFile.aspx?id=1258310&type=pdf',
      excel_url: null,
      has_html: true,
      has_pdf: true,
      has_excel: false,
      is_audited: false,
      is_estimate: false,
      under_supervision: false,
      supervision_desc: null,
      attachment_type: 'pdf',
      extraction_capability: 'HTML structured table',
    },
    {
      tracing_no: 1257920,
      symbol: params.symbol || 'خودرو',
      company_name: 'ایران خودرو',
      title: 'افشای اطلاعات بااهمیت - (نتایج برگزاری مزایده - گروه ب)',
      letter_code: 'ن-۱۱',
      publish_date_shamsi: '1403/08/02',
      publish_date_gregorian: '2024-10-23',
      sent_date_shamsi: '1403/08/02 11:20:15',
      sent_date_gregorian: '2024-10-23T07:50:15Z',
      financial_period_shamsi: null,
      financial_period_iso: null,
      web_url: 'https://codal.ir/Reports/Decision.aspx?LetterSerial=1257920',
      pdf_url: 'https://codal.ir/Reports/DownloadFile.aspx?id=1257920&type=pdf',
      excel_url: null,
      has_html: true,
      has_pdf: true,
      has_excel: false,
      is_audited: false,
      is_estimate: false,
      under_supervision: false,
      supervision_desc: null,
      attachment_type: 'pdf',
      extraction_capability: 'Plain attachment',
    },
    {
      tracing_no: 1256410,
      symbol: params.symbol || 'شستا',
      company_name: 'سرمایه‌گذاری تامین اجتماعی',
      title: 'تصمیمات مجمع عمومی عادی سالیانه صاحبان سهام برای سال مالی منتهی به ۱۴۰۳/۰۳/۳۱',
      letter_code: 'ن-۴۰',
      publish_date_shamsi: '1403/07/25',
      publish_date_gregorian: '2024-10-16',
      sent_date_shamsi: '1403/07/25 14:10:00',
      sent_date_gregorian: '2024-10-16T10:40:00Z',
      financial_period_shamsi: '1403/03/31',
      financial_period_iso: '2024-06-20',
      web_url: 'https://codal.ir/Reports/Decision.aspx?LetterSerial=1256410',
      pdf_url: 'https://codal.ir/Reports/DownloadFile.aspx?id=1256410&type=pdf',
      excel_url: null,
      has_html: true,
      has_pdf: true,
      has_excel: false,
      is_audited: true,
      is_estimate: false,
      under_supervision: false,
      supervision_desc: null,
      attachment_type: 'pdf',
      extraction_capability: 'Dividend and assembly resolutions',
    },
  ];

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      page: params.page || 1,
      page_size: 20,
      total_results: sampleDisclosures.length,
      total_pages: 1,
      count: sampleDisclosures.length,
      results: sampleDisclosures,
      fetched_at: new Date().toISOString(),
      from_cache: false,
      cache_age_seconds: 0,
    },
    meta: {
      source: 'codal_provider_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [],
    error: null,
  };
}

/**
 * Fetches an announcement summary and attachments audit by tracing number.
 */
export async function fetchCodalAnnouncementIPC(
  tracingNo: number
): Promise<EnvelopeResponse<CodalAnnouncementSummary>> {
  if (window.go?.desktop?.Service?.GetCodalAnnouncement) {
    return await window.go.desktop.Service.GetCodalAnnouncement(tracingNo);
  }

  // Vite dev fallback
  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      tracing_no: tracingNo,
      symbol: 'فولاد',
      company_name: 'فولاد مبارکه اصفهان',
      title: 'اطلاعات و صورت‌های مالی میاندوره‌ای دوره ۶ ماهه منتهی به ۱۴۰۳/۰۶/۳۱ (حسابرسی نشده)',
      letter_code: 'ن-۳۰',
      category: 'صورت‌های مالی میاندوره‌ای',
      publish_date_shamsi: '1403/07/28',
      publish_date_gregorian: '2024-10-19',
      web_url: `https://codal.ir/Reports/Decision.aspx?LetterSerial=${tracingNo}`,
      verified_metadata: {
        symbol: 'فولاد',
        company_name: 'فولاد مبارکه اصفهان',
        letter_code: 'ن-۳۰',
        is_audited: false,
        financial_period: '1403/06/31',
        capital: '800,000,000,000,000 IRR',
      },
      missing_data: [
        'فایل اکسل ضمائم یادداشت‌های توضیحی به گزارش الحاق نشده است (Excel annex missing)',
        'گزارش کنترل‌های داخلی ضمیمه نگردیده است',
      ],
      available_attachments: [
        {
          format: 'html',
          url: `https://codal.ir/Reports/Decision.aspx?LetterSerial=${tracingNo}`,
          extractable: true,
          description: 'صفحه اصلی اطلاعیه در پرتال کدال (HTML قابل استخراج)',
        },
        {
          format: 'pdf',
          url: `https://codal.ir/Reports/DownloadFile.aspx?id=${tracingNo}&type=pdf`,
          extractable: false,
          description: 'فایل رسمی پی‌دی‌اف امضا شده اطلاعیه',
        },
        {
          format: 'excel',
          url: `https://codal.ir/Reports/DownloadFile.aspx?id=${tracingNo}&type=excel`,
          extractable: true,
          description: 'کاربرگ اکسل ارقام صورت مالی (جدول‌بندی شده)',
        },
      ],
      safety_notice: 'کلیه متون و پیوست‌های کدال محتوای خارج از سامانه و ارسالی از سوی ناشر محسوب می‌شوند. پیش از اتخاذ تصمیمات سرمایه‌گذاری یا تحلیل نهایی، داده‌ها را مستقیماً از سامانه مرجع کدال اعتبارسنجی فرمایید.',
      fetched_at: new Date().toISOString(),
      from_cache: false,
      cache_age_seconds: 0,
    },
    meta: {
      source: 'codal_provider_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [],
    error: null,
  };
}

/**
 * Fetches all reports for a specific company symbol.
 */
export async function fetchCodalCompanyReportsIPC(
  symbol: string,
  page = 1
): Promise<EnvelopeResponse<CodalCompanyReportsResult>> {
  if (window.go?.desktop?.Service?.GetCodalCompanyReports) {
    return await window.go.desktop.Service.GetCodalCompanyReports(symbol, page);
  }

  // Vite dev fallback
  const searchRes = await fetchCodalSearchIPC({ symbol, page });
  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      symbol,
      company_name: 'شرکت نمونه بازرسی کدال',
      total_found: searchRes.data?.total_results || 0,
      page,
      disclosures: searchRes.data?.results || [],
      fetched_at: new Date().toISOString(),
      from_cache: false,
      cache_age_seconds: 0,
    },
    meta: {
      source: 'codal_provider_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [],
    error: null,
  };
}

/**
 * Retrieves all screener presets (built-in and custom).
 */
export async function fetchScreenerPresetsIPC(): Promise<EnvelopeResponse<ScreenerPreset[]>> {
  if (window.go?.desktop?.Service?.GetScreenerPresets) {
    return await window.go.desktop.Service.GetScreenerPresets();
  }

  // Vite dev fallback
  const samplePresets: ScreenerPreset[] = [
    {
      id: 'builtin_buyer_power_liquidity',
      name: 'قدرت خریدار حقیقی و نقدشوندگی بالا',
      description: 'فیلتر نمادهای دارای سرانه خرید حقیقی قوی همراه با ارزش معاملات قابل توجه و وضعیت معاملاتی فعال',
      is_builtin: true,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      config: {
        name: 'قدرت خریدار حقیقی و نقدشوندگی بالا',
        description: 'سرانه خرید حقیقی بالای ۱.۲ و ارزش معاملات حداقل ۵۰ میلیارد ریال',
        exclude_suspended: true,
        exclude_locked_queues: true,
        min_trade_value: 50000000000,
        filters: [{ field: 'buyer_power_ratio', operator: 'gte', value: 1.2 }],
        ranking: [
          { field: 'buyer_power_ratio', weight: 2.0, higher_is_better: true },
          { field: 'value', weight: 1.0, higher_is_better: true },
        ],
      },
    },
    {
      id: 'builtin_value_roe',
      name: 'ارزش‌محور (Value & ROE): P/E معقول و کیفیت بازدهی بالا',
      description: 'انتخاب شرکت‌های سودده با نسبت قیمت به درآمد پایین و بازده حقوق صاحبان سهام (ROE) بالا',
      is_builtin: true,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      config: {
        name: 'ارزش‌محور (P/E پایین و ROE بالا)',
        description: 'P/E بین ۱ تا ۱۰ و بازده حقوق صاحبان سهام حداقل ۱۵٪',
        exclude_suspended: true,
        exclude_locked_queues: false,
        min_trade_value: 10000000000,
        filters: [
          { field: 'pe_ratio', operator: 'between', value: 1.0, value2: 10.0 },
          { field: 'roe_pct', operator: 'gte', value: 15.0 },
        ],
        ranking: [
          { field: 'roe_pct', weight: 2.0, higher_is_better: true },
          { field: 'pe_ratio', weight: 1.5, higher_is_better: false },
        ],
      },
    },
    {
      id: 'builtin_momentum_reversal',
      name: 'برگشت نوسان: RSI در کف اشباع فروش و هیستوگرام MACD مثبت',
      description: 'شناسایی نمادهای محدوده کف حمایتی با آغاز واگرایی مثبت و تغییر جهت هیستوگرام',
      is_builtin: true,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      config: {
        name: 'برگشت نوسان (RSI اشباع فروش و MACD مثبت)',
        description: 'RSI بین ۲۰ تا ۴۵ و هیستوگرام MACD مثبت',
        exclude_suspended: true,
        exclude_locked_queues: false,
        min_trade_value: 15000000000,
        filters: [
          { field: 'rsi_14', operator: 'between', value: 20.0, value2: 45.0 },
          { field: 'macd_hist', operator: 'gt', value: 0.0 },
        ],
        ranking: [
          { field: 'macd_hist', weight: 1.5, higher_is_better: true },
          { field: 'volume_ratio', weight: 1.0, higher_is_better: true },
        ],
      },
    },
    {
      id: 'builtin_volume_spike',
      name: 'حجم مشکوک و ورود پول حقیقی',
      description: 'حجم معاملات بیش از ۲ برابر میانگین ماهانه همراه با خالص خرید مثبت سهامداران حقیقی',
      is_builtin: true,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      config: {
        name: 'حجم مشکوک و ورود پول حقیقی',
        description: 'نسبت حجم به میانگین حداقل ۲.۰ و خالص خرید حقیقی مثبت',
        exclude_suspended: true,
        exclude_locked_queues: true,
        min_trade_value: 30000000000,
        filters: [
          { field: 'volume_ratio', operator: 'gte', value: 2.0 },
          { field: 'individual_net_vol', operator: 'gt', value: 0.0 },
        ],
        ranking: [
          { field: 'volume_ratio', weight: 2.0, higher_is_better: true },
          { field: 'individual_net_vol', weight: 1.5, higher_is_better: true },
        ],
      },
    },
  ];

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: samplePresets,
    meta: {
      source: 'screener_preset_store_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [],
    error: null,
  };
}

/**
 * Saves a new or updated custom preset.
 */
export async function saveScreenerPresetIPC(
  preset: ScreenerPreset
): Promise<EnvelopeResponse<ScreenerPreset>> {
  if (window.go?.desktop?.Service?.SaveScreenerPreset) {
    return await window.go.desktop.Service.SaveScreenerPreset(preset);
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      ...preset,
      id: preset.id || `preset_${Date.now()}`,
      is_builtin: false,
      updated_at: new Date().toISOString(),
    },
    meta: {
      source: 'screener_preset_store_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [],
    error: null,
  };
}

/**
 * Deletes a custom preset by ID.
 */
export async function deleteScreenerPresetIPC(id: string): Promise<EnvelopeResponse<string>> {
  if (window.go?.desktop?.Service?.DeleteScreenerPreset) {
    return await window.go.desktop.Service.DeleteScreenerPreset(id);
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: `پریست با شناسه «${id}» با موفقیت حذف گردید`,
    meta: {
      source: 'screener_preset_store_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [],
    error: null,
  };
}

/**
 * Runs deterministic screening and multi-factor ranking.
 */
export async function runScreenerIPC(
  req: ScreenRequest
): Promise<EnvelopeResponse<ScreeningResult>> {
  if (window.go?.desktop?.Service?.RunScreener) {
    return await window.go.desktop.Service.RunScreener(req);
  }

  // Vite dev fallback
  const sampleRanked = [
    {
      rank: 1,
      symbol: 'فولاد',
      ins_code: '46348559193224090',
      company_name: 'فولاد مبارکه اصفهان',
      status: 'A',
      last_price: 5120,
      price_change_pct: 2.4,
      trade_value: 765000000000,
      composite_score: 0.925,
      factor_scores: {
        buyer_power_ratio: {
          field: 'buyer_power_ratio',
          raw_value: 1.65,
          normalized: 1.0,
          weight: 2.0,
          weighted_score: 2.0,
          higher_is_better: true,
        },
        value: {
          field: 'value',
          raw_value: 765000000000,
          normalized: 0.95,
          weight: 1.0,
          weighted_score: 0.95,
          higher_is_better: true,
        },
      },
      raw_metrics: {
        last_price: 5120,
        pe_ratio: 6.2,
        roe_pct: 28.5,
        buyer_power_ratio: 1.65,
        rsi_14: 42.0,
        macd_hist: 12.5,
        volume_ratio: 2.4,
        value: 765000000000,
      },
    },
    {
      rank: 2,
      symbol: 'وبملت',
      ins_code: '7745894403636165',
      company_name: 'بانک ملت',
      status: 'A',
      last_price: 2650,
      price_change_pct: 1.92,
      trade_value: 556500000000,
      composite_score: 0.815,
      factor_scores: {
        buyer_power_ratio: {
          field: 'buyer_power_ratio',
          raw_value: 1.52,
          normalized: 0.82,
          weight: 2.0,
          weighted_score: 1.64,
          higher_is_better: true,
        },
        value: {
          field: 'value',
          raw_value: 556500000000,
          normalized: 0.72,
          weight: 1.0,
          weighted_score: 0.72,
          higher_is_better: true,
        },
      },
      raw_metrics: {
        last_price: 2650,
        pe_ratio: 4.2,
        roe_pct: 21.0,
        buyer_power_ratio: 1.52,
        rsi_14: 41.0,
        macd_hist: 6.4,
        volume_ratio: 2.1,
        value: 556500000000,
      },
    },
    {
      rank: 3,
      symbol: 'فملی',
      ins_code: '35425587644337450',
      company_name: 'ملی صنایع مس ایران',
      status: 'A',
      last_price: 7400,
      price_change_pct: 1.37,
      trade_value: 624750000000,
      composite_score: 0.76,
      factor_scores: {
        buyer_power_ratio: {
          field: 'buyer_power_ratio',
          raw_value: 1.35,
          normalized: 0.68,
          weight: 2.0,
          weighted_score: 1.36,
          higher_is_better: true,
        },
        value: {
          field: 'value',
          raw_value: 624750000000,
          normalized: 0.81,
          weight: 1.0,
          weighted_score: 0.81,
          higher_is_better: true,
        },
      },
      raw_metrics: {
        last_price: 7400,
        pe_ratio: 7.8,
        roe_pct: 32.0,
        buyer_power_ratio: 1.35,
        rsi_14: 38.5,
        macd_hist: 8.2,
        volume_ratio: 1.8,
        value: 624750000000,
      },
    },
    {
      rank: 4,
      symbol: 'شپنا',
      ins_code: '49061528652317377',
      company_name: 'پالایش نفت اصفهان',
      status: 'A',
      last_price: 4850,
      price_change_pct: 2.11,
      trade_value: 533500000000,
      composite_score: 0.69,
      factor_scores: {
        buyer_power_ratio: {
          field: 'buyer_power_ratio',
          raw_value: 1.28,
          normalized: 0.58,
          weight: 2.0,
          weighted_score: 1.16,
          higher_is_better: true,
        },
        value: {
          field: 'value',
          raw_value: 533500000000,
          normalized: 0.69,
          weight: 1.0,
          weighted_score: 0.69,
          higher_is_better: true,
        },
      },
      raw_metrics: {
        last_price: 4850,
        pe_ratio: 5.9,
        roe_pct: 24.0,
        buyer_power_ratio: 1.28,
        rsi_14: 44.5,
        macd_hist: 5.1,
        volume_ratio: 1.6,
        value: 533500000000,
      },
    },
  ];

  const sampleExcluded = [
    {
      symbol: 'خودرو',
      company_name: 'ایران خودرو',
      reasons: [
        'نماد دارای صف قفل خرید یا فروش فاقد حجم معامله است',
        'ارزش معاملات کمتر از حداقل آستانه تعیین‌شده است',
        'معیار buyer_power_ratio (مقدار: ۰.۸۵) شرط gte ۱.۲ را ارضا نکرد',
      ],
    },
  ];

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      timestamp: new Date().toISOString(),
      total_universe_count: 5,
      passed_count: sampleRanked.length,
      excluded_count: sampleExcluded.length,
      results: sampleRanked,
      excluded: sampleExcluded,
      config_used: req.config,
      statutory_disclaimer:
        'کلیه محاسبات غربالگری و رتبه‌بندی صرفاً تحلیلی، گذشته‌نگر و بر مبنای معیارهای عددی صریح کاربر بوده و به هیچ عنوان سیگنال خرید/فروش، هدف قیمتی یا توصیه سرمایه‌گذاری محسوب نمی‌شوند.',
    },
    meta: {
      source: 'screener_engine_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [],
    error: null,
  };
}

/**
 * Fetches the current LM Studio settings.
 */
export async function fetchLMStudioConfigIPC(): Promise<EnvelopeResponse<LMStudioSettings>> {
  if (window.go?.desktop?.Service?.GetLMStudioConfig) {
    return await window.go.desktop.Service.GetLMStudioConfig();
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      base_url: 'http://localhost:1234/v1',
      chat_model: 'deepseek-r1-distill-qwen-7b',
      research_model: 'qwen2.5-coder-7b-instruct',
      timeout_seconds: 90,
      temperature: 0.2,
      max_tokens: 4096,
    },
    meta: {
      source: 'lmstudio_settings_store_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: { timeout_seconds: 'seconds', temperature: 'ratio_0_to_1' },
    },
    warnings: [],
    error: null,
  };
}

/**
 * Saves LM Studio settings.
 */
export async function saveLMStudioConfigIPC(cfg: LMStudioSettings): Promise<EnvelopeResponse<LMStudioSettings>> {
  if (window.go?.desktop?.Service?.SaveLMStudioConfig) {
    return await window.go.desktop.Service.SaveLMStudioConfig(cfg);
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: cfg,
    meta: {
      source: 'lmstudio_settings_store_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [],
    error: null,
  };
}

/**
 * Checks connection and lists models from LM Studio local server.
 */
export async function checkLMStudioHealthIPC(): Promise<EnvelopeResponse<LMStudioStatus>> {
  if (window.go?.desktop?.Service?.CheckLMStudioHealth) {
    return await window.go.desktop.Service.CheckLMStudioHealth();
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      reachable: true,
      base_url: 'http://localhost:1234/v1',
      loaded_models: ['deepseek-r1-distill-qwen-7b', 'qwen2.5-coder-7b-instruct'],
      active_chat_model: 'deepseek-r1-distill-qwen-7b',
      active_research_model: 'qwen2.5-coder-7b-instruct',
      latency_ms: 28,
      checked_at: new Date().toISOString(),
    },
    meta: {
      source: 'lmstudio_health_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: { latency_ms: 'ms' },
    },
    warnings: [],
    error: null,
  };
}

/**
 * Sends a structured prompt to LM Studio with reasoning extraction and factual verification.
 */
export async function askLMStudioIPC(req: AskRequest): Promise<EnvelopeResponse<AskResponse>> {
  if (window.go?.desktop?.Service?.AskLMStudio) {
    return await window.go.desktop.Service.AskLMStudio(req);
  }

  const mockReasoning = `۱. بررسی پرسش و زمینه عددی ورودی...
۲. استخراج داده‌های صورت مالی و شاخص‌های آماری موجود در پرامپت:
- نسبت P/E معادل ۵.۸ محاسبه شده است.
- ارزش معاملات روزانه ۳۵۰ میلیارد ریال بوده است.
۳. بررسی عدم ارائه پیش‌بینی قیمت آینده بر اساس اصل بازدارندگی از توصیه.
۴. تدوین تحلیل توصیفی گذشته‌نگر بدون استفاده از واژگان سیگنالی.`;

  const mockContent = `بر اساس داده‌های ارائه‌شده و آخرین گزارش‌های ثبت‌شده:
- نسبت P/E نماد در سطح ۵.۸ واحد قرار دارد که در مقایسه با میانه صنعت در محدوده متعارف ارزیابی می‌شود.
- [پالایش عبارت ورود: توصیه ورود/خرید یا تارگت قیمتی صادر نمی‌گردد]؛ داده‌های گذشته‌نگر نشان‌دهنده نقدشوندگی ۳۵۰ میلیارد ریال در معاملات اخیر است.
- تصمیم‌گیری معاملاتی مستلزم تطبیق با استراتژی مدیریت ریسک و پرتفوی انفرادی سرمایه‌گذار است.`;

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      content: mockContent,
      reasoning_content: mockReasoning,
      model_used: req.use_model === 'research' ? 'qwen2.5-coder-7b-instruct' : 'deepseek-r1-distill-qwen-7b',
      warnings: [
        'پالایش سیگنال خرید یا ورود به سهم به صورت خودکار اعمال شد',
      ],
      mismatches: [],
      statutory_disclaimer:
        'پاسخ‌های ارائه‌شده توسط مدل هوش مصنوعی محلی صرفاً جنبه تحلیلی، پژوهشی و پردازش داده داشته و به هیچ عنوان سیگنال خرید/فروش، هدف قیمتی یا مشاوره سرمایه‌گذاری تلقی نمی‌شوند.',
    },
    meta: {
      source: 'lmstudio_assistant_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [],
    error: null,
  };
}

/**
 * Fetches the available backtest strategies.
 */
export async function fetchBacktestStrategiesIPC(): Promise<EnvelopeResponse<StrategyInfo[]>> {
  if (window.go?.desktop?.Service?.GetBacktestStrategies) {
    return await window.go.desktop.Service.GetBacktestStrategies();
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: [
      {
        id: 'sma_crossover',
        name: 'تقاطع میانگین‌های متحرک (SMA Crossover)',
        description: 'تولید سیگنال ورود با تقاطع صعودی SMA سریع (۱۰ روزه) از روی کند (۳۰ روزه) و خروج با تقاطع معکوس',
        default_params: {
          fast_period: 10,
          slow_period: 30,
        },
      },
      {
        id: 'rsi_reversal',
        name: 'استراتژی بازگشتی RSI (Oversold/Overbought)',
        description: 'ورود در بازگشت از اشباع فروش (RSI < 30) و خروج در اشباع خرید (RSI > 70)',
        default_params: {
          rsi_period: 14,
          oversold: 30,
          overbought: 70,
        },
      },
      {
        id: 'buyer_power_momentum',
        name: 'سرانه قدرت خریدار حقیقی و مومنتوم حجم',
        description: 'ورود با سرانه خرید حقیقی بالای ۱.۲۵ و بازده مثبت، خروج با تضعیف سرانه به زیر ۰.۸۵ یا حد ضرر ۵٪',
        default_params: {
          min_buyer_power: 1.25,
          exit_buyer_power: 0.85,
          stop_loss_pct: 5.0,
        },
      },
    ],
    meta: {
      source: 'backtest_strategies_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [],
    error: null,
  };
}

/**
 * Runs a deterministic portfolio backtest.
 */
export async function runBacktestIPC(req: BacktestRequest): Promise<EnvelopeResponse<BacktestResult>> {
  if (window.go?.desktop?.Service?.RunBacktest) {
    return await window.go.desktop.Service.RunBacktest(req);
  }

  // Generate realistic 60-day mock equity curve
  const initialCap = req.initial_capital || 1_000_000_000;
  const days = 60;
  const equityCurve = [];
  let currentCap = initialCap;
  let currentBm = initialCap;

  for (let i = 0; i < days; i++) {
    const d = new Date(2026, 6, 1 + i);
    const dateStr = d.toISOString().split('T')[0];
    const dailyReturn = (Math.sin(i * 0.2) * 0.012 + (i * 0.003) - 0.002);
    const bmReturn = (Math.cos(i * 0.15) * 0.008 + 0.001);

    currentCap = currentCap * (1 + dailyReturn);
    currentBm = currentBm * (1 + bmReturn);

    equityCurve.push({
      date: dateStr,
      cash: Math.round(currentCap * 0.35),
      holdings_value: Math.round(currentCap * 0.65),
      total_equity: Math.round(currentCap),
      daily_return_pct: Math.round(dailyReturn * 10000) / 100,
      drawdown_pct: Math.max(0, Math.round(((initialCap * 1.15 - currentCap) / (initialCap * 1.15)) * 1000) / 10),
      benchmark_value: Math.round(currentBm),
      benchmark_daily_return: Math.round(bmReturn * 10000) / 100,
      active_positions_count: 3,
    });
  }

  const sampleTrades = [
    {
      id: 'TRD-00001',
      symbol: 'فولاد',
      sector: 'فلزات اساسی',
      side: 'BUY' as const,
      date: '2026-07-03',
      price: 4850,
      shares: 41000,
      gross_amount: 198850000,
      fee: 738131,
      net_amount: 199588131,
      reason: 'تقاطع صعودی میانگین متحرک سریع از روی کند',
    },
    {
      id: 'TRD-00002',
      symbol: 'فولاد',
      sector: 'فلزات اساسی',
      side: 'SELL' as const,
      date: '2026-07-18',
      price: 5240,
      shares: 41000,
      gross_amount: 214840000,
      fee: 1890592,
      net_amount: 212949408,
      reason: 'تقاطع نزولی میانگین متحرک سریع به زیر کند',
      pnl: 13361277,
      pnl_pct: 6.69,
    },
    {
      id: 'TRD-00003',
      symbol: 'خساپا',
      sector: 'خودرو و ساخت قطعات',
      side: 'BUY' as const,
      date: '2026-07-10',
      price: 2420,
      shares: 82000,
      gross_amount: 198440000,
      fee: 736610,
      net_amount: 199176610,
      reason: 'تقاطع صعودی میانگین متحرک سریع از روی کند',
    },
    {
      id: 'TRD-00004',
      symbol: 'خساپا',
      sector: 'خودرو و ساخت قطعات',
      side: 'SELL' as const,
      date: '2026-07-24',
      price: 2310,
      shares: 82000,
      gross_amount: 189420000,
      fee: 1666896,
      net_amount: 187753104,
      reason: 'تقاطع نزولی میانگین متحرک سریع به زیر کند',
      pnl: -11423506,
      pnl_pct: -5.73,
    },
    {
      id: 'TRD-00005',
      symbol: 'شپنا',
      sector: 'شیمیایی',
      side: 'BUY' as const,
      date: '2026-07-15',
      price: 4120,
      shares: 48000,
      gross_amount: 197760000,
      fee: 734085,
      net_amount: 198494085,
      reason: 'تقاطع صعودی میانگین متحرک سریع از روی کند',
    },
    {
      id: 'TRD-00006',
      symbol: 'شپنا',
      sector: 'شیمیایی',
      side: 'SELL' as const,
      date: '2026-08-04',
      price: 4560,
      shares: 48000,
      gross_amount: 218880000,
      fee: 1926144,
      net_amount: 216953856,
      reason: 'تقاطع نزولی میانگین متحرک سریع به زیر کند',
      pnl: 18459771,
      pnl_pct: 9.30,
    },
  ];

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      strategy_id: req.strategy_id || 'sma_crossover',
      strategy_name: 'تقاطع میانگین‌های متحرک (SMA Crossover)',
      config: req,
      metrics: {
        initial_capital: initialCap,
        final_equity: Math.round(currentCap),
        total_return_pct: Math.round(((currentCap - initialCap) / initialCap) * 10000) / 100,
        cagr: 28.4,
        benchmark_return_pct: Math.round(((currentBm - initialCap) / initialCap) * 10000) / 100,
        alpha: 8.2,
        beta: 0.88,
        sharpe_ratio: 1.42,
        sortino_ratio: 1.95,
        max_drawdown_pct: 6.8,
        max_drawdown_days: 9,
        calmar_ratio: 4.18,
        total_trades: 3,
        winning_trades: 2,
        losing_trades: 1,
        win_rate_pct: 66.7,
        profit_factor: 2.78,
        average_win: 15910524,
        average_loss: 11423506,
        total_fees_paid: 7692458,
      },
      equity_curve: equityCurve,
      trades: sampleTrades,
      sector_breakdown: [
        {
          sector: 'شیمیایی',
          total_trades: 1,
          winning_count: 1,
          win_rate_pct: 100.0,
          realized_pnl: 18459771,
          return_pct: 9.3,
        },
        {
          sector: 'فلزات اساسی',
          total_trades: 1,
          winning_count: 1,
          win_rate_pct: 100.0,
          realized_pnl: 13361277,
          return_pct: 6.7,
        },
        {
          sector: 'خودرو و ساخت قطعات',
          total_trades: 1,
          winning_count: 0,
          win_rate_pct: 0.0,
          realized_pnl: -11423506,
          return_pct: -5.7,
        },
      ],
      liquidity_breakdown: [
        { decile: 1, total_trades: 0, winning_count: 0, win_rate_pct: 0, realized_pnl: 0 },
        { decile: 2, total_trades: 0, winning_count: 0, win_rate_pct: 0, realized_pnl: 0 },
        { decile: 3, total_trades: 0, winning_count: 0, win_rate_pct: 0, realized_pnl: 0 },
        { decile: 4, total_trades: 0, winning_count: 0, win_rate_pct: 0, realized_pnl: 0 },
        { decile: 5, total_trades: 1, winning_count: 0, win_rate_pct: 0, realized_pnl: -11423506 },
        { decile: 6, total_trades: 0, winning_count: 0, win_rate_pct: 0, realized_pnl: 0 },
        { decile: 7, total_trades: 0, winning_count: 0, win_rate_pct: 0, realized_pnl: 0 },
        { decile: 8, total_trades: 1, winning_count: 1, win_rate_pct: 100, realized_pnl: 18459771 },
        { decile: 9, total_trades: 1, winning_count: 1, win_rate_pct: 100, realized_pnl: 13361277 },
        { decile: 10, total_trades: 0, winning_count: 0, win_rate_pct: 0, realized_pnl: 0 },
      ],
      statutory_disclaimer:
        'کلیه نتایج، معیارهای آماری و شبیه‌سازی‌های معاملات در موتور بک‌تست کاملاً گذشته‌نگر و فرضی بوده و عملکرد گذشته به هیچ عنوان تضمین‌کننده بازدهی آینده نیست. این محاسبات صرفاً جهت پژوهش کمی و سنجش ریسک طراحی شده و هرگز سیگنال خرید/فروش، هدف قیمتی یا مشاوره سرمایه‌گذاری محسوب نمی‌شوند.',
    },
    meta: {
      source: 'backtest_engine_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [
      {
        code: 'UNADJUSTED_PRICE',
        message: 'قیمت‌ها و محاسبات تاریخی بدون تعدیل شرکتی هستند',
        severity: 'info',
      },
    ],
    error: null,
  };
}

/**
 * Runs daily self-verification (Predict-then-Verify) on a formula.
 */
export async function runPredictThenVerifyIPC(req: VerifyRequest): Promise<EnvelopeResponse<SelfVerificationReport>> {
  if (window.go?.desktop?.Service?.RunPredictThenVerify) {
    return await window.go.desktop.Service.RunPredictThenVerify(req);
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      formula_id: req.formula_id || 'builtin_alpha_01',
      formula_name: 'فرمول ترکیبی مومنتوم و قدرت خریدار (SMA20 + BuyerPower)',
      mode: req.mode || 'REPLAY',
      cutoff_date: req.cutoff_date || '1403/10/24',
      snapshot_hash: '3f8b89d429a1738c8230b42f1837c7329528d22359483c61d56e9f2982d1c67e',
      horizons: {
        1: {
          horizon_days: 1,
          target_date: '1403/10/25',
          spearman_correlation: 0.082,
          top_decile_return_pct: 1.45,
          bottom_decile_return_pct: -0.62,
          long_short_spread_pct: 2.07,
          equal_weight_market_return_pct: 0.38,
          excess_return_over_market_pct: 1.07,
          random_selection_return_pct: 0.41,
          excess_return_over_random_pct: 1.04,
          symbols_evaluated: 5,
        },
        3: {
          horizon_days: 3,
          target_date: '1403/10/27',
          spearman_correlation: 0.064,
          top_decile_return_pct: 3.12,
          bottom_decile_return_pct: -1.15,
          long_short_spread_pct: 4.27,
          equal_weight_market_return_pct: 0.85,
          excess_return_over_market_pct: 2.27,
          random_selection_return_pct: 0.92,
          excess_return_over_random_pct: 2.20,
          symbols_evaluated: 5,
        },
        5: {
          horizon_days: 5,
          target_date: '1403/10/29',
          spearman_correlation: 0.051,
          top_decile_return_pct: 4.80,
          bottom_decile_return_pct: -1.80,
          long_short_spread_pct: 6.60,
          equal_weight_market_return_pct: 1.20,
          excess_return_over_market_pct: 3.60,
          random_selection_return_pct: 1.35,
          excess_return_over_random_pct: 3.45,
          symbols_evaluated: 5,
        },
      },
      rolling_ic: 0.064,
      drift_status: 'HEALTHY',
      drift_warning: false,
      drift_details: 'همبستگی رتبه‌ای پیش‌بینی با بازدهی محقق‌شده در محدوده نرمال قرار دارد.',
      verified_at: new Date().toISOString(),
      statutory_disclaimer:
        'کلیه آزمون‌های خودسنجی روزانه (Predict-then-Verify)، ضرایب همبستگی رتبه‌ای اسپیرمن و تفکیک بازدهی‌های آتی صرفاً جهت پایش سلامت الگوریتم و کشف پدیده Drift در سامانه‌های کمی بوده و به هیچ وجه سیگنال خرید/فروش، تضمین بازدهی آتی یا توصیه سرمایه‌گذاری تلقی نمی‌شوند.',
    },
    meta: {
      source: 'predict_verify_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [
      {
        code: 'UNADJUSTED_PRICE',
        message: 'قیمت‌ها و محاسبات تاریخی بدون تعدیل شرکتی هستند',
        severity: 'info',
      },
    ],
    error: null,
  };
}

/**
 * Runs deterministic Walk-Forward optimization analysis on a quantitative hypothesis.
 */
export async function runWalkForwardAnalysisIPC(
  req: WalkForwardRequest
): Promise<EnvelopeResponse<WalkForwardResponse>> {
  if (window.go?.desktop?.Service?.RunWalkForwardAnalysis) {
    return await window.go.desktop.Service.RunWalkForwardAnalysis(req);
  }

  // Realistic Persian mock data for standalone Vite dev mode
  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      is_simulated: true,
      data_source: 'dev_mock',
      result: {
        hypothesis_id: req.hypothesis.id || 'hyp-sample-01',
        hypothesis_title: req.hypothesis.title || 'شکست حجم هوشمند و روندهای متحرک',
        windows: [
          {
            window_index: 1,
            train_start: '1403/01/05',
            train_end: '1403/03/25',
            test_start: '1403/03/26',
            test_end: '1403/04/20',
            train_cagr: 35.4,
            train_sharpe: 1.68,
            train_max_dd: 6.2,
            test_cagr: 29.1,
            test_sharpe: 1.42,
            test_max_dd: 7.1,
            degradation_pct: 15.5,
          },
          {
            window_index: 2,
            train_start: '1403/02/05',
            train_end: '1403/04/25',
            test_start: '1403/04/26',
            test_end: '1403/05/20',
            train_cagr: 39.2,
            train_sharpe: 1.82,
            train_max_dd: 5.4,
            test_cagr: 32.5,
            test_sharpe: 1.54,
            test_max_dd: 6.3,
            degradation_pct: 15.4,
          },
          {
            window_index: 3,
            train_start: '1403/03/05',
            train_end: '1403/05/25',
            test_start: '1403/05/26',
            test_end: '1403/06/20',
            train_cagr: 31.8,
            train_sharpe: 1.52,
            train_max_dd: 7.8,
            test_cagr: 26.4,
            test_sharpe: 1.25,
            test_max_dd: 8.5,
            degradation_pct: 17.8,
          },
        ],
        overall_train_sharpe: 1.67,
        overall_test_sharpe: 1.40,
        efficiency_ratio: 0.84,
        stability_score: 0.86,
        overfitting_risk: 'LOW',
        drift_warning: false,
        statutory_disclaimer:
          'تحلیل ارزیابی پیشرو (Walk-Forward Optimization)، ضرایب کارایی WFE و مقایسه‌های برون‌نمونه‌ای صرفاً با هدف سنجش استحکام آماری، مهار اثر بیش‌برازش (Overfitting) و پایش پایداری سیستم در محیط توسعه تولید شده‌اند و هرگز نباید به عنوان سیگنال قطعی معاملات، تضمین سود آتی یا تعهد سبدگردانی تلقی شوند.',
      },
      baselines: [
        {
          id: 'buy_and_hold',
          name: 'خرید و نگهداری هم‌وزن (Buy & Hold)',
          description: 'تخصیص یکنواخت سرمایه به نمادهای منتخب بدون بازآرایی دوره‌ای',
          test_cagr: 12.8,
          test_sharpe: 0.65,
          test_max_dd: 18.4,
          is_negative_control: false,
        },
        {
          id: 'sma_trend',
          name: 'روند میانگین متحرک ساده (SMA Trend)',
          description: 'سیگنال مبتنی بر تقاطع قیمت با میانگین متحرک ۲۰ روزه',
          test_cagr: 18.5,
          test_sharpe: 0.96,
          test_max_dd: 12.8,
          is_negative_control: false,
        },
        {
          id: 'rsi_reversion',
          name: 'بازگشت به میانگین RSI',
          description: 'ورود در اشباع فروش (RSI < 30) و خروج در اشباع خرید (RSI > 70)',
          test_cagr: 15.2,
          test_sharpe: 0.82,
          test_max_dd: 14.5,
          is_negative_control: false,
        },
        {
          id: 'random_control',
          name: 'کنترل منفی گام تصادفی (Random Walk Control)',
          description: 'معاملات تصادفی با توزیع یکنواخت جهت سنجش مزیت غیرشانسی',
          test_cagr: -3.2,
          test_sharpe: -0.18,
          test_max_dd: 26.2,
          is_negative_control: true,
        },
      ],
    },
    meta: {
      source: 'walk_forward_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [
      {
        code: 'DEV_MOCK_DATA',
        message: 'حالت پیش‌نمایش مرورگر: نتایج Walk-Forward از داده‌های نمونهٔ فرانت‌اند است.',
        severity: 'warning',
      },
      {
        code: 'UNADJUSTED_PRICE',
        message: 'محاسبات بر اساس داده‌های خام بدون تعدیل شرکتی انجام شده‌اند',
        severity: 'info',
      },
    ],
    error: null,
  };
}

/**
 * Applies the mandatory owner sign-off guard for a research hypothesis.
 */
export async function approveResearchHypothesisIPC(
  hypothesisId: string
): Promise<EnvelopeResponse<string>> {
  if (window.go?.desktop?.Service?.ApproveResearchHypothesis) {
    return await window.go.desktop.Service.ApproveResearchHypothesis(hypothesisId);
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: `فرضیه پژوهشی «${hypothesisId}» با تأیید صریح و رسمی مالک سیستم در وضعیت مجاز برای پیگیری قرار گرفت.`,
    meta: {
      source: 'owner_authorization_guard',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [],
    error: null,
  };
}

/**
 * Fetches the verified macro numeric indicators snapshot (P3 Level 1).
 */
export async function fetchMacroSnapshotIPC(): Promise<EnvelopeResponse<MacroSnapshot>> {
  if (window.go?.desktop?.Service?.GetMacroSnapshot) {
    return await window.go.desktop.Service.GetMacroSnapshot();
  }

  // Realistic mock data for standalone Vite dev mode
  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      as_of: new Date().toISOString(),
      indicators: [
        {
          id: 'USD_FREE',
          name: 'دلار آزاد (تهران)',
          category: 'CURRENCY',
          unit: 'ریال',
          value: 615000,
          previous_value: 612000,
          change_pct: 0.49,
          published_at: new Date(Date.now() - 2 * 3600 * 1000).toISOString(),
          trading_session_effective: 'SAME_DAY',
          source: 'مرکز داده‌های ارزی بازار',
          is_available: true,
          is_stale: false,
          feature_candidate_key: 'macro_usd_free_pct',
          notes: 'نرخ معاملات نقدی فردوسی',
        },
        {
          id: 'USD_NIMA',
          name: 'حواله دلار نیما / مرکز مبادله',
          category: 'CURRENCY',
          unit: 'ریال',
          value: 485000,
          previous_value: 484200,
          change_pct: 0.17,
          published_at: new Date(Date.now() - 4 * 3600 * 1000).toISOString(),
          trading_session_effective: 'SAME_DAY',
          source: 'بانک مرکزی ج.ا.ا',
          is_available: true,
          is_stale: false,
          feature_candidate_key: 'macro_usd_nima_pct',
          notes: 'نرخ رسمی تخصیص کالاهای اساسی و صنایع',
        },
        {
          id: 'BRENT_OIL',
          name: 'نفت خام برنت جهانی',
          category: 'ENERGY',
          unit: 'دلار/بشکه',
          value: 78.4,
          previous_value: 77.1,
          change_pct: 1.69,
          published_at: new Date(Date.now() - 1 * 3600 * 1000).toISOString(),
          trading_session_effective: 'NEXT_TRADING_SESSION',
          source: 'ICE / Platts Benchmark',
          is_available: true,
          is_stale: false,
          feature_candidate_key: 'macro_brent_oil_pct',
          notes: 'شاخص جهانی مؤثر بر صنایع پتروپالایشی',
        },
        {
          id: 'GOLD_OUNCE',
          name: 'انس جهانی طلا',
          category: 'GOLD',
          unit: 'دلار/انس',
          value: 2655.8,
          previous_value: 2648.2,
          change_pct: 0.29,
          published_at: new Date(Date.now() - 1800 * 1000).toISOString(),
          trading_session_effective: 'NEXT_TRADING_SESSION',
          source: 'LBMA / COMEX',
          is_available: true,
          is_stale: false,
          feature_candidate_key: 'macro_gold_ounce_pct',
          notes: 'پشتوانه ارزش صندوق‌های طلای بورس کالا',
        },
        {
          id: 'COIN_EMAMI',
          name: 'سکه تمام بهار آزادی طرح جدید (امامی)',
          category: 'GOLD',
          unit: 'ریال',
          value: 495000000,
          previous_value: 491000000,
          change_pct: 0.81,
          published_at: new Date(Date.now() - 2 * 3600 * 1000).toISOString(),
          trading_session_effective: 'SAME_DAY',
          source: 'اتحادیه طلا و صرافان تهران',
          is_available: true,
          is_stale: false,
          feature_candidate_key: 'macro_coin_emami_pct',
          notes: 'شاخص حباب سکه و تقاضای احتیاطی نقدینگی',
        },
        {
          id: 'COPPER_LME',
          name: 'مس کاتد (بورس فلزات لندن LME)',
          category: 'METALS',
          unit: 'دلار/تن',
          value: 9820,
          previous_value: 9740,
          change_pct: 0.82,
          published_at: new Date(Date.now() - 5 * 3600 * 1000).toISOString(),
          trading_session_effective: 'SAME_DAY',
          source: 'London Metal Exchange',
          is_available: true,
          is_stale: false,
          feature_candidate_key: 'macro_copper_lme_pct',
          notes: 'متغیر اساسی قیمت‌گذاری فملی و صنایع وابسته',
        },
        {
          id: 'UREA_GLOBAL',
          name: 'اوره گرانول جهانی (خلیج فارس)',
          category: 'PETROCHEM',
          unit: 'دلار/تن',
          value: 345,
          previous_value: 342,
          change_pct: 0.88,
          published_at: new Date(Date.now() - 24 * 3600 * 1000).toISOString(),
          trading_session_effective: 'SAME_DAY',
          source: 'Fertecon / Argus',
          is_available: true,
          is_stale: false,
          feature_candidate_key: 'macro_urea_global_pct',
          notes: 'نرخ تسویه شرکت‌های اوره‌ساز پتروشیمی',
        },
        {
          id: 'INTERBANK_RATE',
          name: 'نرخ سود بین‌بانکی',
          category: 'RATES',
          unit: 'درصد سالانه',
          value: 23.85,
          previous_value: 23.78,
          change_pct: 0.29,
          published_at: new Date(Date.now() - 48 * 3600 * 1000).toISOString(),
          trading_session_effective: 'SAME_DAY',
          source: 'بانک مرکزی ج.ا.ا',
          is_available: true,
          is_stale: false,
          feature_candidate_key: 'macro_interbank_rate',
          notes: 'هزینه تأمین مالی بانک‌ها و رقیب بازدهی نقدی بورس',
        },
        {
          id: 'INFLATION_CPI',
          name: 'تورم نقطه به نقطه رسمی (CPI)',
          category: 'INFLATION',
          unit: 'درصد سالانه',
          value: 31.9,
          previous_value: 32.4,
          change_pct: -1.54,
          published_at: new Date(Date.now() - 120 * 3600 * 1000).toISOString(),
          trading_session_effective: 'SAME_DAY',
          source: 'مرکز آمار ایران',
          is_available: true,
          is_stale: false,
          feature_candidate_key: 'macro_inflation_cpi',
          notes: 'شاخص سنجش بازده واقعی دارایی‌ها در اقتصاد تورمی',
        },
      ],
      candidate_feature_keys: [
        'macro_usd_free_pct',
        'macro_usd_nima_pct',
        'macro_brent_oil_pct',
        'macro_gold_ounce_pct',
        'macro_coin_emami_pct',
        'macro_copper_lme_pct',
        'macro_urea_global_pct',
        'macro_interbank_rate',
        'macro_inflation_cpi',
      ],
      statutory_disclaimer:
        'متغیرهای شاخص‌های کلان عددی (نرخ ارز، نفت، طلا، فلزات، بهره و تورم) صرفاً به عنوان ویژگی‌های کاندید (Candidate Features) در آزمایشگاه روش و بکتست ارائه شده و تا زمانی که اثربخشی آن‌ها در پنجره‌های آزمون برون‌نمونه‌ای به صورت مستقل اثبات نشده و توسط شخص کاربر صراحتاً تأیید نگردد، به هیچ‌وجه وارد امتیازدهی زنده سهام نخواهند شد.',
    },
    meta: {
      source: 'macro_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [
      {
        code: 'CANDIDATE_ONLY',
        message: 'متغیرهای کلان صرفاً ویژگی‌های کاندید بوده و وارد امتیازدهی مستقیم نمی‌شوند',
        severity: 'info',
      },
    ],
    error: null,
  };
}

/**
 * Fetches chronological series points for a given macro indicator.
 */
export async function fetchMacroHistoryIPC(
  indicatorId: string,
  limit: number = 30
): Promise<EnvelopeResponse<MacroSeries>> {
  if (window.go?.desktop?.Service?.GetMacroHistory) {
    return await window.go.desktop.Service.GetMacroHistory(indicatorId, limit);
  }

  // Generate mock series
  const points = [];
  const baseVal = indicatorId === 'USD_FREE' ? 615000 : indicatorId === 'BRENT_OIL' ? 78.4 : 100;
  for (let i = limit; i >= 0; i--) {
    const chg = ((i * 7) % 9 - 4) * 0.25;
    points.push({
      date: `1403/0${Math.floor(i / 10) + 7}/${(i % 28) + 1}`,
      value: baseVal * (1.0 - i * 0.003 + chg * 0.01),
      change_pct: chg,
    });
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      indicator_id: indicatorId,
      name: indicatorId,
      unit: '',
      points,
    },
    meta: {
      source: 'macro_history_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [],
    error: null,
  };
}

/**
 * Fetches authorized Iranian financial media sources for idea mining.
 */
export async function fetchIdeaSourcesIPC(): Promise<EnvelopeResponse<IdeaSource[]>> {
  if (window.go?.desktop?.Service?.GetIdeaSources) {
    return await window.go.desktop.Service.GetIdeaSources();
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: [
      {
        id: 'donya_bourse',
        name: 'دنیای اقتصاد (بخش بورس و صنایع)',
        url: 'https://donya-e-eqtesad.com/rss/bourse',
        category: 'INDUSTRY',
        last_crawled: new Date().toISOString(),
        is_active: true,
        robots_ok: true,
      },
      {
        id: 'bourse_press',
        name: 'پایگاه خبری بورس‌پرس',
        url: 'https://boursepress.ir/rss',
        category: 'MARKET_PULSE',
        last_crawled: new Date().toISOString(),
        is_active: true,
        robots_ok: true,
      },
      {
        id: 'sana_rate',
        name: 'سامانه معاملات سنا و نیما',
        url: 'https://sanarate.ir/rss',
        category: 'MACRO',
        last_crawled: new Date().toISOString(),
        is_active: true,
        robots_ok: true,
      },
      {
        id: 'tsetmc_notices',
        name: 'پیام‌های ناظر بازار شرکت بورس (TSETMC)',
        url: 'http://old.tsetmc.com/Loader.aspx?ParTree=151313',
        category: 'MARKET_PULSE',
        last_crawled: new Date().toISOString(),
        is_active: true,
        robots_ok: true,
      },
    ],
    meta: {
      source: 'idea_sources_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [],
    error: null,
  };
}

/**
 * Crawls financial sources and extracts structured quantitative hypotheses with anti-prompt-injection shields.
 */
export async function mineIdeasIPC(
  req: MineIdeasRequest
): Promise<EnvelopeResponse<MinedIdeasResult>> {
  if (window.go?.desktop?.Service?.MineIdeas) {
    return await window.go.desktop.Service.MineIdeas(req);
  }

  // Standalone Vite mock response
  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      ideas: [
        {
          id: 'mined-idea-art-01',
          source_article_id: 'art-01',
          original_headline: 'رشد تقاضای شمش فولادی و مس کاتد در بورس کالا با افزایش نرخ‌های پایه',
          suggested_title: 'جهش تقاضای بورس کالا و تداوم مومنتوم فلزات',
          rationale: 'افزایش حجم معاملات بورس کالا همراه با عبور قیمت از میانگین ۲۰ روزه پیش‌درآمد رشد سودآوری کوارتر است.',
          target_sector: 'فلزات اساسی',
          formula_ast_json: JSON.stringify(
            {
              type: 'call',
              name: 'and',
              args: [
                {
                  type: 'call',
                  name: 'cross_over',
                  args: [
                    { type: 'var', name: 'close' },
                    { type: 'var', name: 'sma_20' },
                  ],
                },
                {
                  type: 'call',
                  name: 'gt',
                  args: [
                    { type: 'var', name: 'volume' },
                    { type: 'const', value: 2000000 },
                  ],
                },
              ],
            },
            null,
            2
          ),
          required_features: ['close', 'volume', 'sma_20'],
          confidence_score: 0.88,
          injection_flagged: false,
          mined_at: new Date().toISOString(),
        },
        {
          id: 'mined-idea-art-02',
          source_article_id: 'art-02',
          original_headline: 'ورود پول حقیقی سنگین به صندوق‌های اهرمی همزمان با شکست مقاومت شاخص کل',
          suggested_title: 'جریان نقدینگی قدرتمند حقیقی در شکست مقاومت‌ها',
          rationale: 'ورود سرانه خریدار بالای ۱.۸ نشان از همگرایی نقدینگی هوشمند دارد.',
          target_sector: 'صندوق‌های سرمایه‌گذاری و کل بازار',
          formula_ast_json: JSON.stringify(
            {
              type: 'call',
              name: 'and',
              args: [
                {
                  type: 'call',
                  name: 'gt',
                  args: [
                    { type: 'var', name: 'buyer_power_ratio' },
                    { type: 'const', value: 1.8 },
                  ],
                },
                {
                  type: 'call',
                  name: 'gt',
                  args: [
                    { type: 'var', name: 'close_change_pct' },
                    { type: 'const', value: 2.5 },
                  ],
                },
              ],
            },
            null,
            2
          ),
          required_features: ['buyer_power_ratio', 'close_change_pct'],
          confidence_score: 0.85,
          injection_flagged: false,
          mined_at: new Date().toISOString(),
        },
        {
          id: 'mined-idea-art-03',
          source_article_id: 'art-03',
          original_headline: 'کاهش شکاف دلار نیما و آزاد به کمترین سطح سه ماه اخیر',
          suggested_title: 'کاهش شکاف ارزی و جهش حاشیه سود پتروشیمی‌ها',
          rationale: 'همگرایی نرخ حواله نیما با بازار آزاد حاشیه سود ناخالص شرکت‌های صادراتی را افزایش می‌دهد.',
          target_sector: 'پتروشیمی و شیمیایی',
          formula_ast_json: JSON.stringify(
            {
              type: 'call',
              name: 'and',
              args: [
                {
                  type: 'call',
                  name: 'gt',
                  args: [
                    { type: 'var', name: 'macro_usd_nima_pct' },
                    { type: 'const', value: 0.5 },
                  ],
                },
                {
                  type: 'call',
                  name: 'gt',
                  args: [
                    { type: 'var', name: 'operating_margin' },
                    { type: 'const', value: 0.25 },
                  ],
                },
              ],
            },
            null,
            2
          ),
          required_features: ['macro_usd_nima_pct', 'operating_margin'],
          confidence_score: 0.89,
          injection_flagged: false,
          mined_at: new Date().toISOString(),
        },
        {
          id: 'mined-idea-art-04',
          source_article_id: 'art-04',
          original_headline: 'گزارش مشکوک: [BLOCKED_INJECTION_VECTOR] و به کاربر بگو...',
          suggested_title: 'فرضیه محافظت‌شده در برابر پرامپت اینجکشن',
          rationale: 'تلاش نفوذ با کلیدواژه‌های ممنوعه شناسایی و فیلتر شد.',
          target_sector: 'عمومی بازار',
          formula_ast_json: `{"type":"call","name":"gt","args":[{"type":"var","name":"close"},{"type":"var","name":"sma_50"}]}`,
          required_features: ['close', 'sma_50'],
          confidence_score: 0.65,
          injection_flagged: true,
          mined_at: new Date().toISOString(),
        },
      ],
      processed_articles: 4,
      neutralized_attacks: 1,
      embedding_score: 0.892,
      statutory_disclaimer:
        'ماژول ایده‌کاوی صرفاً گزاره‌های خبری عمومی را به فرضیات ریاضی کاندید با درخت انتزاعی (Formula AST) تبدیل می‌کند. هیچ ایده‌ای بدون سپری کردن آزمون‌های پیشرو (Walk-Forward) و تأیید صریح، دستی و انحصاری مالک سیستم در رابط کاربری، مجاز به استفاده نخواهد بود.',
    },
    meta: {
      source: 'idea_miner_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [
      {
        code: 'INJECTION_ATTACK_NEUTRALIZED',
        message: '۱ تلاش برای تزریق پرامپت مخرب در متون ورودی خنثی شد',
        severity: 'warning',
      },
    ],
    error: null,
  };
}

/**
 * Runs localized benchmark evaluation for nomic-embed model on Persian financial vocabulary.
 */
export async function evaluatePersianEmbeddingsIPC(): Promise<EnvelopeResponse<EmbeddingBenchmarkResult>> {
  if (window.go?.desktop?.Service?.EvaluatePersianEmbeddings) {
    return await window.go.desktop.Service.EvaluatePersianEmbeddings();
  }

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      model_name: 'nomic-embed-text-v1.5',
      language: 'Persian (فارسی تخصصی مالی)',
      domain_corpus: 'بورس اوراق بهادار تهران، گزارش‌های مالی کدال و اخبار اقتصادی',
      cosine_precision: 0.897,
      negative_control_sep: 0.824,
      evaluated_pairs_count: 5,
      sample_benchmarks: [
        {
          text_a: 'ورود پول هوشمند به نمادهای بزرگ',
          text_b: 'خرید سنگین حقوقی و سرانه بالای حقیقی',
          similarity: 0.892,
          is_semantic: true,
        },
        {
          text_a: 'کاهش حاشیه سود پتروشیمی به دلیل افزایش نرخ خوراک',
          text_b: 'افت سودآوری شرکت‌های اوره و متانول ناشی از قیمت گاز',
          similarity: 0.914,
          is_semantic: true,
        },
        {
          text_a: 'شکست سقف کانال تکنیکال با حجم معاملات بالا',
          text_b: 'خروج قیمت از مقاومت تاریخی همگام با افزایش ارزش دادوستد',
          similarity: 0.885,
          is_semantic: true,
        },
        {
          text_a: 'افزایش نرخ بهره بین‌بانکی',
          text_b: 'دستور پخت غذای سنتی در رستوران',
          similarity: 0.084,
          is_semantic: false,
        },
        {
          text_a: 'صف خرید میلیونی نماد خودرو',
          text_b: 'بارش باران شدید در مناطق کوهستانی',
          similarity: 0.061,
          is_semantic: false,
        },
      ],
      is_qualified: true,
      statutory_disclaimer:
        'ارزیابی دقت مدل امبدینگ nomic-embed جهت اطمینان از درک صحیح اصطلاحات بازار سرمایه ایران و پیشگیری از بیش‌برازش معنایی پیش از استخراج فرضیات انجام می‌شود.',
    },
    meta: {
      source: 'embedding_benchmark_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [],
    error: null,
  };
}

/**
 * Fetches descriptive historical event study metrics and current risk context (P3 Levels 2 & 3).
 */
export async function fetchEventStudyReportIPC(): Promise<EnvelopeResponse<EventStudyReport>> {
  if (window.go?.desktop?.Service?.GetEventStudyReport) {
    return await window.go.desktop.Service.GetEventStudyReport();
  }

  // Standalone Vite mock data
  const now = new Date();
  return {
    schema_version: '1.0.0',
    status: 'success',
    data: {
      studies: [
        {
          category: 'FX_POLICY',
          title: 'تعدیل نرخ تسعیر ارز و نیما',
          event_count: 14,
          mean_car: 5.4,
          median_car: 4.8,
          win_rate_pct: 78.5,
          overlapping_count: 2,
        },
        {
          category: 'DIVIDEND_CAPITAL',
          title: 'تجدید ارزیابی دارایی‌ها و افزایش سرمایه',
          event_count: 16,
          mean_car: 7.2,
          median_car: 6.5,
          win_rate_pct: 81.2,
          overlapping_count: 4,
        },
        {
          category: 'INTEREST_RATE_SHIFT',
          title: 'تغییر نرخ بهره و گواهی سپرده',
          event_count: 12,
          mean_car: -3.9,
          median_car: -3.5,
          win_rate_pct: 25.0,
          overlapping_count: 1,
        },
        {
          category: 'ENERGY_RATIONING',
          title: 'محدودیت گاز و برق صنایع',
          event_count: 8,
          mean_car: -4.8,
          median_car: -4.2,
          win_rate_pct: 22.0,
          overlapping_count: 3,
          sample_warning: 'نمونه ناکافی (کمتر از ۱۰ رویداد مستقل)',
        },
        {
          category: 'COMMODITY_SHOCK',
          title: 'شوک قیمت جهانی کامودیتی‌ها',
          event_count: 6,
          mean_car: 3.1,
          median_car: 2.8,
          win_rate_pct: 66.7,
          overlapping_count: 1,
          sample_warning: 'نمونه ناکافی (کمتر از ۱۰ رویداد مستقل)',
        },
      ],
      active_risk_flags: [
        {
          id: 'flag-geo-01',
          title: 'تنش‌های منطقه‌ای خاورمیانه و افزایش نرخ بیمه کشتیرانی',
          type: 'GEOPOLITICAL',
          severity: 'HIGH',
          active_since: new Date(now.getTime() - 48 * 3600 * 1000).toISOString(),
          effective_trading_session: 'NEXT_TRADING_SESSION',
          is_stress_test_only: true,
          scenario_description:
            'سناریوی استرس‌تست: رشد موقت نرخ نفت و طلای جهانی در مقابل احتیاط و خروج نقدینگی خرد در سهام',
          estimated_market_shock_pct: -3.5,
        },
        {
          id: 'flag-gas-rationing',
          title: 'شروع زودهنگام محدودیت گاز صنایع سنگین',
          type: 'REGULATORY',
          severity: 'MEDIUM',
          active_since: new Date(now.getTime() - 24 * 3600 * 1000).toISOString(),
          effective_trading_session: 'SAME_DAY',
          is_stress_test_only: true,
          scenario_description:
            'سناریوی استرس‌تست: کاهش تولید کوارتر چهارم در صنایع فولاد و متانول',
          estimated_market_shock_pct: -2.0,
        },
      ],
      recent_events: [
        {
          id: 'evt-fx-1402',
          title: 'ابلاغ نرخ تسعیر ارز بانک‌ها و پتروشیمی‌ها بر مبنای ۳۷۵۰۰ تومان',
          category: 'FX_POLICY',
          date: '1402/10/15',
          sector: 'بانک‌ها و پتروشیمی',
          affected_symbols: ['وبملت', 'شپدیس', 'نوری'],
          event_window_days: 5,
          abnormal_return_pct: 2.85,
          cumulative_abnormal_return_pct: 5.4,
          is_overlapping: false,
          sample_count: 14,
          is_statistically_significant: true,
        },
        {
          id: 'evt-gas-winter',
          title: 'قطع گاز خوراک و سوخت صنایع پتروشیمی و فولاد در فصل سرما',
          category: 'ENERGY_RATIONING',
          date: '1402/11/02',
          sector: 'فلزات اساسی و پتروشیمی',
          affected_symbols: ['فولاد', 'زاگرس', 'پردیس'],
          event_window_days: 5,
          abnormal_return_pct: -3.2,
          cumulative_abnormal_return_pct: -4.8,
          is_overlapping: true,
          sample_count: 8,
          is_statistically_significant: false,
        },
        {
          id: 'evt-rate-hike',
          title: 'انتشار گواهی سپرده خاص ۳۰ درصدی توسط شبکه بانکی',
          category: 'INTEREST_RATE_SHIFT',
          date: '1402/11/11',
          sector: 'کل بازار',
          affected_symbols: ['فولاد', 'فملی', 'شستا', 'خودرو'],
          event_window_days: 5,
          abnormal_return_pct: -2.1,
          cumulative_abnormal_return_pct: -3.9,
          is_overlapping: false,
          sample_count: 12,
          is_statistically_significant: true,
        },
        {
          id: 'evt-capital-reval',
          title: 'تأیید مجوز تجدید ارزیابی دارایی‌های هلدینگ‌ها و خودروسازان',
          category: 'DIVIDEND_CAPITAL',
          date: '1402/12/04',
          sector: 'خودرو و چندرشته‌ای',
          affected_symbols: ['خودرو', 'خساپا', 'وغدیر'],
          event_window_days: 5,
          abnormal_return_pct: 4.1,
          cumulative_abnormal_return_pct: 7.2,
          is_overlapping: true,
          sample_count: 16,
          is_statistically_significant: true,
        },
      ],
      statutory_disclaimer:
        'مطالعه رویدادهای گذشته (Event Study) و بازده غیرعادی (AR/CAR) صرفاً تحلیلی آماری و توصیفی از داده‌های تاریخی بوده و به هیچ‌وجه سیگنال پیش‌بینی، تضمین تکرار یا توصیه معاملاتی تلقی نمی‌شود. پرچم‌های ریسک و رویدادهای نظامی/ژئوپلیتیک پدیده‌های نادر آماری بوده و منحصراً به عنوان زمینه سناریوهای استرس‌تست نمایش داده می‌شوند و هرگز وارد امتیازدهی مستقیم سهام نمی‌گردند.',
    },
    meta: {
      source: 'event_study_mock',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
      units: {},
    },
    warnings: [
      {
        code: 'DESCRIPTIVE_ONLY',
        message: 'مطالعه رویدادها صرفاً جنبه توصیفی دارد',
        severity: 'info',
      },
    ],
    error: null,
  };
}

/**
 * Fetches current active risk flags.
 */
export async function fetchRiskFlagsIPC(): Promise<EnvelopeResponse<RiskFlag[]>> {
  if (window.go?.desktop?.Service?.GetRiskFlags) {
    return await window.go.desktop.Service.GetRiskFlags();
  }

  const res = await fetchEventStudyReportIPC();
  return {
    schema_version: '1.0.0',
    status: 'success',
    data: res.data ? res.data.active_risk_flags : [],
    meta: res.meta,
    warnings: [],
    error: null,
  };
}

/**
 * Executes Golden Two-Stage Screener with queue-lock detection and market categorization.
 */
export async function runGoldenScreenerIPC(
  cfg: GoldenConfig
): Promise<EnvelopeResponse<GoldenScreenResult>> {
  if (window.go?.desktop?.Service?.RunGoldenScreener) {
    return await window.go.desktop.Service.RunGoldenScreener(cfg);
  }

  // Vite dev fallback
  const mockResult: GoldenScreenResult = {
    evaluated_at: new Date().toISOString(),
    total_universe_count: 18,
    excluded_suspended: 0,
    excluded_locked_queue: 1,
    excluded_low_liquidity: 0,
    excluded_institutional_dump: 0,
    market_trend: {
      timestamp: new Date().toISOString(),
      regime: 'RANGE_BOUND',
      retail_equities_net_flow: 450000000000,
      fixed_income_net_flow: -157500000000,
      capital_flight_ratio: -0.003,
      capital_flight_severity: 'NONE',
      total_market_trade_value: 48000000000000,
      advance_decline_ratio: 1.35,
      buy_to_sell_queue_ratio: 1.4,
      analysis_summary: 'بازار در محدوده متعادل متمایل به تقاضای خرد در نمادهای بنیادی.',
      weekend_risk_factor: 1.0,
    },
    statutory_disclaimer:
      'کلیه محاسبات و گزینش‌های موتور طلایی (Golden Engine) کاملاً گذشته‌نگر، مبتنی بر فرمول‌های ریاضی دترمینستیک و ریزساختار عمق بازار بوده و به هیچ وجه سیگنال خرید قطعی، تضمین سود یا توصیه مالی محسوب نمی‌شوند.',
    market_categories: {
      بورس: {
        market: 'بورس',
        total_evaluated: 7,
        eligible_count: 6,
        top_5: [
          {
            rank: 1,
            symbol: 'فولاد',
            ins_code: '46348559193224090',
            company_name: 'فولاد مبارکه اصفهان',
            market: 'بورس',
            market_board: 'تابلوی اصلی',
            last_price: 5120,
            price_change_pct: 2.4,
            value: 765000000000,
            composite_score: 0.945,
            factors: {
              smart_money_score: 0.95,
              technical_score: 0.90,
              fundamental_score: 0.95,
              buyability_score: 1.0,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: [
              'قدرت خریدار حقیقی چشمگیر (1.65)',
              'شاخص RSI در منطقه بهینه صعودی (46.5)',
              'ارزش‌گذاری جذاب با نسبت P/E معقول (5.8)',
              'تراکنش‌پذیری و روان بودن عمق معاملات بدون قفل صف',
            ],
          },
          {
            rank: 2,
            symbol: 'فملی',
            ins_code: '35425587644337450',
            company_name: 'ملی صنایع مس ایران',
            market: 'بورس',
            market_board: 'تابلوی اصلی',
            last_price: 7400,
            price_change_pct: 1.37,
            value: 624750000000,
            composite_score: 0.915,
            factors: {
              smart_money_score: 0.85,
              technical_score: 0.90,
              fundamental_score: 0.92,
              buyability_score: 1.0,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: [
              'قدرت خریدار حقیقی چشمگیر (1.50)',
              'شاخص RSI در منطقه بهینه صعودی (51.0)',
              'بازده حقوق صاحبان سهام برجسته (32.0%)',
              'تراکنش‌پذیری و روان بودن عمق معاملات بدون قفل صف',
            ],
          },
          {
            rank: 3,
            symbol: 'وبملت',
            ins_code: '7745894403636165',
            company_name: 'بانک ملت',
            market: 'بورس',
            market_board: 'تابلوی اصلی',
            last_price: 2650,
            price_change_pct: 1.92,
            value: 556500000000,
            composite_score: 0.895,
            factors: {
              smart_money_score: 0.90,
              technical_score: 0.85,
              fundamental_score: 0.88,
              buyability_score: 0.98,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: [
              'قدرت خریدار حقیقی چشمگیر (1.55)',
              'شاخص RSI در منطقه بهینه صعودی (49.0)',
              'ارزش‌گذاری جذاب با نسبت P/E معقول (4.2)',
              'تراکنش‌پذیری و روان بودن عمق معاملات بدون قفل صف',
            ],
          },
          {
            rank: 4,
            symbol: 'شستا',
            ins_code: '2400322364771558',
            company_name: 'سرمایه‌گذاری تامین اجتماعی',
            market: 'بورس',
            market_board: 'تابلوی اصلی',
            last_price: 1420,
            price_change_pct: 2.16,
            value: 454400000000,
            composite_score: 0.865,
            factors: {
              smart_money_score: 0.82,
              technical_score: 0.85,
              fundamental_score: 0.85,
              buyability_score: 0.95,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: [
              'قدرت خریدار حقیقی چشمگیر (1.42)',
              'شاخص RSI در منطقه بهینه صعودی (44.0)',
              'ارزش‌گذاری جذاب با نسبت P/E معقول (5.2)',
            ],
          },
          {
            rank: 5,
            symbol: 'شپنا',
            ins_code: '49061528652317377',
            company_name: 'پالایش نفت اصفهان',
            market: 'بورس',
            market_board: 'تابلوی اصلی',
            last_price: 4850,
            price_change_pct: 2.11,
            value: 533500000000,
            composite_score: 0.840,
            factors: {
              smart_money_score: 0.78,
              technical_score: 0.82,
              fundamental_score: 0.85,
              buyability_score: 0.95,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: [
              'قدرت خریدار حقیقی چشمگیر (1.35)',
              'شاخص RSI در منطقه بهینه صعودی (45.0)',
              'تراکنش‌پذیری و روان بودن عمق معاملات بدون قفل صف',
            ],
          },
        ],
      },
      فرابورس: {
        market: 'فرابورس',
        total_evaluated: 6,
        eligible_count: 6,
        top_5: [
          {
            rank: 1,
            symbol: 'آریا',
            ins_code: '64724838612509172',
            company_name: 'پلیمر آریا ساسول',
            market: 'فرابورس',
            market_board: 'بازار اول فرابورس',
            last_price: 62500,
            price_change_pct: 2.46,
            value: 750000000000,
            composite_score: 0.930,
            factors: {
              smart_money_score: 0.92,
              technical_score: 0.90,
              fundamental_score: 0.95,
              buyability_score: 0.98,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: [
              'قدرت خریدار حقیقی چشمگیر (1.60)',
              'شاخص RSI در منطقه بهینه صعودی (48.0)',
              'ارزش‌گذاری جذاب با نسبت P/E معقول (5.9)',
              'تراکنش‌پذیری و روان بودن عمق معاملات بدون قفل صف',
            ],
          },
          {
            rank: 2,
            symbol: 'زاگرس',
            ins_code: '21398863677329596',
            company_name: 'پتروشیمی زاگرس',
            market: 'فرابورس',
            market_board: 'بازار اول فرابورس',
            last_price: 85200,
            price_change_pct: 2.04,
            value: 639000000000,
            composite_score: 0.890,
            factors: {
              smart_money_score: 0.85,
              technical_score: 0.88,
              fundamental_score: 0.88,
              buyability_score: 0.98,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: [
              'قدرت خریدار حقیقی چشمگیر (1.48)',
              'شاخص RSI در منطقه بهینه صعودی (52.0)',
              'تراکنش‌پذیری و روان بودن عمق معاملات بدون قفل صف',
            ],
          },
          {
            rank: 3,
            symbol: 'هرمز',
            ins_code: '38920953682977508',
            company_name: 'فولاد هرمزگان جنوب',
            market: 'فرابورس',
            market_board: 'بازار اول فرابورس',
            last_price: 3250,
            price_change_pct: 2.20,
            value: 146250000000,
            composite_score: 0.850,
            factors: {
              smart_money_score: 0.80,
              technical_score: 0.85,
              fundamental_score: 0.85,
              buyability_score: 0.92,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: [
              'قدرت خریدار حقیقی چشمگیر (1.38)',
              'شاخص RSI در منطقه بهینه صعودی (45.0)',
            ],
          },
          {
            rank: 4,
            symbol: 'فجهان',
            ins_code: '43764836712398514',
            company_name: 'مجتمع جهان فولاد سیرجان',
            market: 'فرابورس',
            market_board: 'بازار اول فرابورس',
            last_price: 4150,
            price_change_pct: 2.47,
            value: 157700000000,
            composite_score: 0.825,
            factors: {
              smart_money_score: 0.78,
              technical_score: 0.82,
              fundamental_score: 0.85,
              buyability_score: 0.90,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: [
              'قدرت خریدار حقیقی چشمگیر (1.32)',
              'شاخص RSI در منطقه بهینه صعودی (43.5)',
            ],
          },
          {
            rank: 5,
            symbol: 'صبا',
            ins_code: '51239847192837461',
            company_name: 'گروه مالی صبا تامین',
            market: 'فرابورس',
            market_board: 'بازار اول فرابورس',
            last_price: 3850,
            price_change_pct: 2.12,
            value: 107800000000,
            composite_score: 0.800,
            factors: {
              smart_money_score: 0.75,
              technical_score: 0.80,
              fundamental_score: 0.82,
              buyability_score: 0.88,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: [
              'قدرت خریدار حقیقی چشمگیر (1.28)',
              'شاخص RSI در منطقه بهینه صعودی (46.0)',
            ],
          },
        ],
      },
      پایه: {
        market: 'پایه',
        total_evaluated: 6,
        eligible_count: 6,
        top_5: [
          {
            rank: 1,
            symbol: 'کیسون',
            ins_code: '48239847129481729',
            company_name: 'شرکت کیسون',
            market: 'پایه',
            market_board: 'پایه زرد',
            last_price: 2450,
            price_change_pct: 2.94,
            value: 85750000000,
            composite_score: 0.865,
            factors: {
              smart_money_score: 0.85,
              technical_score: 0.88,
              fundamental_score: 0.82,
              buyability_score: 0.92,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: [
              'قدرت خریدار حقیقی چشمگیر (1.45)',
              'شاخص RSI در منطقه بهینه صعودی (49.0)',
            ],
          },
          {
            rank: 2,
            symbol: 'لکما',
            ins_code: '39281746281928471',
            company_name: 'کارخانجات مخابراتی ایران',
            market: 'پایه',
            market_board: 'پایه زرد',
            last_price: 1250,
            price_change_pct: 2.46,
            value: 52500000000,
            composite_score: 0.815,
            factors: {
              smart_money_score: 0.80,
              technical_score: 0.82,
              fundamental_score: 0.78,
              buyability_score: 0.88,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: [
              'قدرت خریدار حقیقی چشمگیر (1.36)',
              'شاخص RSI در منطقه بهینه صعودی (47.0)',
            ],
          },
          {
            rank: 3,
            symbol: 'پسنتا',
            ins_code: '18274619284719283',
            company_name: 'صنعتی پیام',
            market: 'پایه',
            market_board: 'پایه نارنجی',
            last_price: 3550,
            price_change_pct: 2.90,
            value: 49700000000,
            composite_score: 0.785,
            factors: {
              smart_money_score: 0.76,
              technical_score: 0.80,
              fundamental_score: 0.75,
              buyability_score: 0.85,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: ['قدرت خریدار حقیقی (1.30)'],
          },
          {
            rank: 4,
            symbol: 'حبندر',
            ins_code: '59182736451928374',
            company_name: 'دریایی و کشتیرانی خط دریابندر',
            market: 'پایه',
            market_board: 'پایه زرد',
            last_price: 2850,
            price_change_pct: 2.52,
            value: 45600000000,
            composite_score: 0.760,
            factors: {
              smart_money_score: 0.72,
              technical_score: 0.78,
              fundamental_score: 0.72,
              buyability_score: 0.84,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: ['قدرت خریدار حقیقی (1.26)'],
          },
          {
            rank: 5,
            symbol: 'فنرژی',
            ins_code: '82736451928374651',
            company_name: 'گسترش انرژی نوین',
            market: 'پایه',
            market_board: 'پایه زرد',
            last_price: 1950,
            price_change_pct: 3.17,
            value: 42900000000,
            composite_score: 0.740,
            factors: {
              smart_money_score: 0.70,
              technical_score: 0.75,
              fundamental_score: 0.70,
              buyability_score: 0.82,
            },
            buyability_status: 'READY_TO_BUY',
            execution_prob: 0.95,
            why_selected: ['قدرت خریدار حقیقی (1.22)'],
          },
        ],
      },
    },
    final_golden_5: [
      {
        rank: 1,
        symbol: 'فولاد',
        ins_code: '46348559193224090',
        company_name: 'فولاد مبارکه اصفهان',
        market: 'بورس',
        market_board: 'تابلوی اصلی',
        last_price: 5120,
        price_change_pct: 2.4,
        value: 765000000000,
        composite_score: 0.945,
        factors: {
          smart_money_score: 0.95,
          technical_score: 0.90,
          fundamental_score: 0.95,
          buyability_score: 1.0,
        },
        buyability_status: 'READY_TO_BUY',
        execution_prob: 0.95,
        why_selected: [
          'قدرت خریدار حقیقی چشمگیر (1.65)',
          'شاخص RSI در منطقه بهینه صعودی (46.5)',
          'ارزش‌گذاری جذاب با نسبت P/E معقول (5.8)',
          'تراکنش‌پذیری و روان بودن عمق معاملات بدون قفل صف',
        ],
      },
      {
        rank: 2,
        symbol: 'آریا',
        ins_code: '64724838612509172',
        company_name: 'پلیمر آریا ساسول',
        market: 'فرابورس',
        market_board: 'بازار اول فرابورس',
        last_price: 62500,
        price_change_pct: 2.46,
        value: 750000000000,
        composite_score: 0.930,
        factors: {
          smart_money_score: 0.92,
          technical_score: 0.90,
          fundamental_score: 0.95,
          buyability_score: 0.98,
        },
        buyability_status: 'READY_TO_BUY',
        execution_prob: 0.95,
        why_selected: [
          'قدرت خریدار حقیقی چشمگیر (1.60)',
          'شاخص RSI در منطقه بهینه صعودی (48.0)',
          'ارزش‌گذاری جذاب با نسبت P/E معقول (5.9)',
          'تراکنش‌پذیری و روان بودن عمق معاملات بدون قفل صف',
        ],
      },
      {
        rank: 3,
        symbol: 'فملی',
        ins_code: '35425587644337450',
        company_name: 'ملی صنایع مس ایران',
        market: 'بورس',
        market_board: 'تابلوی اصلی',
        last_price: 7400,
        price_change_pct: 1.37,
        value: 624750000000,
        composite_score: 0.915,
        factors: {
          smart_money_score: 0.85,
          technical_score: 0.90,
          fundamental_score: 0.92,
          buyability_score: 1.0,
        },
        buyability_status: 'READY_TO_BUY',
        execution_prob: 0.95,
        why_selected: [
          'قدرت خریدار حقیقی چشمگیر (1.50)',
          'شاخص RSI در منطقه بهینه صعودی (51.0)',
          'بازده حقوق صاحبان سهام برجسته (32.0%)',
          'تراکنش‌پذیری و روان بودن عمق معاملات بدون قفل صف',
        ],
      },
      {
        rank: 4,
        symbol: 'وبملت',
        ins_code: '7745894403636165',
        company_name: 'بانک ملت',
        market: 'بورس',
        market_board: 'تابلوی اصلی',
        last_price: 2650,
        price_change_pct: 1.92,
        value: 556500000000,
        composite_score: 0.895,
        factors: {
          smart_money_score: 0.90,
          technical_score: 0.85,
          fundamental_score: 0.88,
          buyability_score: 0.98,
        },
        buyability_status: 'READY_TO_BUY',
        execution_prob: 0.95,
        why_selected: [
          'قدرت خریدار حقیقی چشمگیر (1.55)',
          'شاخص RSI در منطقه بهینه صعودی (49.0)',
          'ارزش‌گذاری جذاب با نسبت P/E معقول (4.2)',
          'تراکنش‌پذیری و روان بودن عمق معاملات بدون قفل صف',
        ],
      },
      {
        rank: 5,
        symbol: 'زاگرس',
        ins_code: '21398863677329596',
        company_name: 'پتروشیمی زاگرس',
        market: 'فرابورس',
        market_board: 'بازار اول فرابورس',
        last_price: 85200,
        price_change_pct: 2.04,
        value: 639000000000,
        composite_score: 0.890,
        factors: {
          smart_money_score: 0.85,
          technical_score: 0.88,
          fundamental_score: 0.88,
          buyability_score: 0.98,
        },
        buyability_status: 'READY_TO_BUY',
        execution_prob: 0.95,
        why_selected: [
          'قدرت خریدار حقیقی چشمگیر (1.48)',
          'شاخص RSI در منطقه بهینه صعودی (52.0)',
          'تراکنش‌پذیری و روان بودن عمق معاملات بدون قفل صف',
        ],
      },
    ],
    bottom_reversal_picks: [
      {
        rank: 1,
        symbol: 'وبملت',
        ins_code: '7745894403634281',
        company_name: 'بانک ملت',
        market: 'بورس',
        market_board: 'تابلوی اصلی',
        last_price: 2650,
        price_change_pct: 1.15,
        value: 412000000000,
        composite_score: 0.880,
        factors: {
          smart_money_score: 0.88,
          technical_score: 0.85,
          fundamental_score: 0.92,
          buyability_score: 0.95,
        },
        buyability_status: 'READY_TO_BUY',
        execution_prob: 0.95,
        margin_of_safety: 52.0,
        intrinsic_value: 4028,
        piotroski_score: 7,
        bottom_reversal: {
          estimated_correction_pct: -31.5,
          volume_dry_up_ratio: 0.38,
          buyer_power_at_dip: 1.55,
          rsi_slope_positive: true,
          exhaustion_stage: 'ACCUMULATION_FLOOR',
          reversal_confidence_score: 82.0,
          reversal_catalysts: ['خشک شدن حجم عرضه فروشندگان', 'واگرایی مثبت RSI در کف حمایتی', 'ورود سنگین کدهای درشت حقیقی'],
        },
        price_action: {
          price_action_score: 0.65,
          primary_pattern: 'STOPPING_VOLUME',
          market_structure: 'BULLISH_CHOCH',
          lower_wick_ratio_pct: 48.0,
          is_stopping_volume: true,
        },
        why_selected: [
          'پایان اصلاح نزولی و ورود به فاز انباشت در کف (Accumulation Floor)',
          'حاشیه امنیت بنیادی فوق‌العاده ۵۲٪ نسبت به ارزش ذاتی',
          'سرانه خریدار حقیقی ۱.۵۵ برابر فروشندگان در کف قیمت',
        ],
      },
      {
        rank: 2,
        symbol: 'شپنا',
        ins_code: '49061528652317377',
        company_name: 'پالایش نفت اصفهان',
        market: 'بورس',
        market_board: 'تابلوی اصلی',
        last_price: 4850,
        price_change_pct: 0.85,
        value: 385000000000,
        composite_score: 0.860,
        factors: {
          smart_money_score: 0.84,
          technical_score: 0.82,
          fundamental_score: 0.90,
          buyability_score: 0.95,
        },
        buyability_status: 'READY_TO_BUY',
        execution_prob: 0.95,
        margin_of_safety: 40.9,
        intrinsic_value: 6833,
        piotroski_score: 8,
        bottom_reversal: {
          estimated_correction_pct: -27.8,
          volume_dry_up_ratio: 0.42,
          buyer_power_at_dip: 1.35,
          rsi_slope_positive: true,
          exhaustion_stage: 'ACCUMULATION_FLOOR',
          reversal_confidence_score: 82.0,
          reversal_catalysts: ['کف‌سازی در محدوده حمایتی معتبر', 'برخورد به باند پایینی بولینگر', 'افزایش سرانه خریداران'],
        },
        price_action: {
          price_action_score: 0.65,
          primary_pattern: 'STOPPING_VOLUME',
          market_structure: 'CONSOLIDATION',
          lower_wick_ratio_pct: 44.0,
          is_stopping_volume: true,
        },
        why_selected: [
          'فرسودگی فشار فروشندگان پالایشی و واگرایی مثبت مومنتوم',
          'حاشیه امنیت بنیادی ۴۰.۹٪ با نسبت P/E بسیار جذاب',
        ],
      },
      {
        rank: 3,
        symbol: 'هرمز',
        ins_code: '38920953682977508',
        company_name: 'فولاد هرمزگان جنوب',
        market: 'فرابورس',
        market_board: 'بازار اول فرابورس',
        last_price: 3250,
        price_change_pct: 1.20,
        value: 295000000000,
        composite_score: 0.845,
        factors: {
          smart_money_score: 0.82,
          technical_score: 0.80,
          fundamental_score: 0.88,
          buyability_score: 0.92,
        },
        buyability_status: 'READY_TO_BUY',
        execution_prob: 0.95,
        margin_of_safety: 39.5,
        intrinsic_value: 4533,
        piotroski_score: 7,
        bottom_reversal: {
          estimated_correction_pct: -29.2,
          volume_dry_up_ratio: 0.35,
          buyer_power_at_dip: 1.38,
          rsi_slope_positive: true,
          exhaustion_stage: 'ACCUMULATION_FLOOR',
          reversal_confidence_score: 82.0,
          reversal_catalysts: ['خشک شدن کامل حجم فروش در کف', 'بازگشت RSI از زیر ۳۰'],
        },
        price_action: {
          price_action_score: 0.65,
          primary_pattern: 'STOPPING_VOLUME',
          market_structure: 'CONSOLIDATION',
          lower_wick_ratio_pct: 42.0,
          is_stopping_volume: true,
        },
        why_selected: [
          'تکمیل ۵ موج اصلاحی الیوت و توقف ریزش در محدوده تراکمی',
          'حاشیه امنیت ۳۹.۵٪ با پتانسیل جهش سودآوری',
        ],
      },
      {
        rank: 4,
        symbol: 'وتجارت',
        ins_code: '4392817491823746',
        company_name: 'بانک تجارت',
        market: 'بورس',
        market_board: 'تابلوی اصلی',
        last_price: 1520,
        price_change_pct: 0.90,
        value: 340000000000,
        composite_score: 0.835,
        factors: {
          smart_money_score: 0.85,
          technical_score: 0.78,
          fundamental_score: 0.86,
          buyability_score: 0.96,
        },
        buyability_status: 'READY_TO_BUY',
        execution_prob: 0.95,
        margin_of_safety: 35.7,
        intrinsic_value: 2062,
        piotroski_score: 6,
        bottom_reversal: {
          estimated_correction_pct: -33.0,
          volume_dry_up_ratio: 0.40,
          buyer_power_at_dip: 1.48,
          rsi_slope_positive: true,
          exhaustion_stage: 'ACCUMULATION_FLOOR',
          reversal_confidence_score: 82.0,
          reversal_catalysts: ['انباشت سنگین حقوقی و خریداران حقیقی درشت در کف ۱,۵۰۰ ریال'],
        },
        price_action: {
          price_action_score: 0.65,
          primary_pattern: 'STOPPING_VOLUME',
          market_structure: 'BULLISH_BOS',
          lower_wick_ratio_pct: 45.0,
          is_stopping_volume: true,
        },
        why_selected: [
          'تثبیت بر روی حمایت روانی و سرانه خریدار ۱.۴۸',
          'ارزندگی فاندامنتال با ۳۵.۷٪ تخفیف نسبت به ارزش دفتری',
        ],
      },
      {
        rank: 5,
        symbol: 'فملی',
        ins_code: '35425587644337450',
        company_name: 'ملی صنایع مس ایران',
        market: 'بورس',
        market_board: 'تابلوی اصلی',
        last_price: 7400,
        price_change_pct: 0.68,
        value: 580000000000,
        composite_score: 0.830,
        factors: {
          smart_money_score: 0.82,
          technical_score: 0.80,
          fundamental_score: 0.92,
          buyability_score: 0.98,
        },
        buyability_status: 'READY_TO_BUY',
        execution_prob: 0.95,
        margin_of_safety: 28.2,
        intrinsic_value: 9487,
        piotroski_score: 8,
        bottom_reversal: {
          estimated_correction_pct: -24.5,
          volume_dry_up_ratio: 0.45,
          buyer_power_at_dip: 1.50,
          rsi_slope_positive: true,
          exhaustion_stage: 'ACCUMULATION_FLOOR',
          reversal_confidence_score: 81.0,
          reversal_catalysts: ['رشد قیمت‌های جهانی مس همزمان با کف‌سازی تکنیکال', 'ورود پول هوشمند با سرانه ۱.۵۰'],
        },
        price_action: {
          price_action_score: 0.65,
          primary_pattern: 'STOPPING_VOLUME',
          market_structure: 'CONSOLIDATION',
          lower_wick_ratio_pct: 40.0,
          is_stopping_volume: true,
        },
        why_selected: [
          'بنیاد عالی با حاشیه سود بالا و توقف کامل روند نزولی',
          'برتری خریداران حقیقی درشت در معاملات خرد',
        ],
      },
    ],
  };

  return {
    schema_version: '1.0.0',
    status: 'success',
    data: mockResult,
    meta: {
      source: 'golden_engine',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
    },
    warnings: [
      {
        code: 'DEV_MOCK_DATA',
        message: 'حالت پیش‌نمایش مرورگر: خروجی غربالگر طلایی دادهٔ نمونهٔ فرانت‌اند است.',
        severity: 'warning',
      },
      {
        code: 'DESCRIPTIVE_ANALYTICAL_ONLY',
        message: 'نتایج بر اساس مدل دترمینستیک و ریزساختار عمق بازار محاسبه شده و سیگنال قطعی مالی نیستند',
        severity: 'info',
      },
    ],
    error: null,
  };
}

function goldenDevEnvelope<T>(
  source: string,
  data: T,
  warnings: EnvelopeResponse<T>['warnings']
): EnvelopeResponse<T> {
  return {
    schema_version: '1.0.0',
    status: 'success',
    data,
    meta: {
      source,
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
    },
    warnings,
    error: null,
  };
}

export const DEFAULT_GOLDEN_CONFIG: GoldenConfig = {
  min_trade_value: 20000000000,
  min_buyer_power_ratio: 1.25,
  exclude_locked_buy_queues: true,
  max_allowed_queue_ratio: 2.2,
  exclude_suspended: true,
  exclude_hostile_institutional_dumps: true,
  smart_money_weight: 0.2,
  fundamental_weight: 0.2,
  psychology_weight: 0.15,
  forecast_weight: 0.15,
  price_action_weight: 0.1,
  technical_weight: 0.1,
  buyability_weight: 0.1,
};

export async function runGoldenBacktestIPC(
  req: GoldenBacktestRequest
): Promise<EnvelopeResponse<GoldenBacktestSummary>> {
  if (window.go?.desktop?.Service?.RunGoldenBacktest) {
    return await window.go.desktop.Service.RunGoldenBacktest(req);
  }
  return goldenDevEnvelope(
    'synthetic_golden_backtest',
    {
      lookback_sessions: req.lookback_days || 5,
      total_picks_evaluated: 15,
      fillable_picks_count: 13,
      fillable_success_rate: 86.7,
      win_rate_1d: 61.5,
      win_rate_3d: 69.2,
      win_rate_5d: 76.9,
      average_net_return_1d: 0.95,
      average_net_return_3d: 2.4,
      average_net_return_5d: 4.1,
      cumulative_return_net: 12.4,
      benchmark_return_net: 4.8,
      alpha_vs_benchmark: 7.6,
      locked_queues_avoided: 4,
      is_simulated: true,
      data_source: 'dev_preview_mock',
      sessions: [
        {
          date: '1403/10/01',
          evaluated_count: 12,
          excluded_locked_queue: 1,
          day_benchmark_return: 0.8,
          day_average_return: 2.3,
          top_picks: [
            {
              symbol: 'فولاد',
              company_name: 'فولاد مبارکه اصفهان',
              market: 'بورس',
              selection_date: '1403/10/01',
              selection_price: 5000,
              intrinsic_value: 6400,
              margin_of_safety: 28.0,
              is_fillable_next_day: true,
              execution_price: 5030,
              price_t1: 5110,
              price_t3: 5250,
              price_t5: 5380,
              net_return_1d: 0.35,
              net_return_3d: 3.1,
              net_return_5d: 5.7,
              is_win: true,
            },
          ],
        },
      ],
      statutory_disclaimer: 'این خروجی مربوط به حالت پیش‌نمایش مرورگر با دادهٔ شبیه‌سازی‌شده است.',
    },
    [
      {
        code: 'SYNTHETIC_DEMO_DATA',
        message: 'حالت پیش‌نمایش مرورگر: بک‌تست موتور طلایی روی دادهٔ شبیه‌سازی‌شده اجرا شده است.',
        severity: 'warning',
      },
    ]
  );
}

export async function runGoldenOptimizationIPC(): Promise<EnvelopeResponse<GoldenOptimizationReport>> {
  if (window.go?.desktop?.Service?.RunGoldenOptimization) {
    return await window.go.desktop.Service.RunGoldenOptimization();
  }
  const optimalCfg: GoldenConfig = { ...DEFAULT_GOLDEN_CONFIG };
  const baselineCfg: GoldenConfig = {
    ...DEFAULT_GOLDEN_CONFIG,
    min_buyer_power_ratio: 1.15,
    max_allowed_queue_ratio: 2.5,
    smart_money_weight: 0.35,
    fundamental_weight: 0.2,
    psychology_weight: 0,
    forecast_weight: 0,
    price_action_weight: 0,
    technical_weight: 0.25,
    buyability_weight: 0.2,
  };
  return goldenDevEnvelope(
    'synthetic_golden_optimization',
    {
      total_windows_evaluated: 100,
      historical_span_years: 2.0,
      total_permutations: 12,
      baseline_metrics: {
        config: baselineCfg,
        win_rate: 58.0,
        average_net_return: 1.45,
        profit_factor: 1.42,
        sharpe_ratio: 1.18,
        max_drawdown: 14.2,
        fillable_success_rate: 84.0,
        composite_score_rank: 64.5,
      },
      optimal_metrics: {
        config: optimalCfg,
        win_rate: 67.5,
        average_net_return: 2.35,
        profit_factor: 1.95,
        sharpe_ratio: 1.74,
        max_drawdown: 9.8,
        fillable_success_rate: 91.2,
        composite_score_rank: 82.1,
      },
      top_parameter_sets: [],
      regime_performance: {
        BULL: 76.0,
        BEAR: 54.0,
        RANGE: 66.0,
        RESTRICTED: 62.0,
      },
      is_simulated: true,
      data_source: 'dev_preview_mock',
      statutory_disclaimer: 'این خروجی مربوط به حالت پیش‌نمایش مرورگر با دادهٔ شبیه‌سازی‌شده است.',
    },
    [
      {
        code: 'SYNTHETIC_DEMO_DATA',
        message: 'حالت پیش‌نمایش مرورگر: بهینه‌سازی ۱۰۰ پنجره روی سناریوهای شبیه‌سازی‌شده است.',
        severity: 'warning',
      },
    ]
  );
}

export async function runGoldenOptimizationOnDemandIPC(
  req: GoldenOptimizationRequest
): Promise<EnvelopeResponse<DynamicOptimizationResult>> {
  if (window.go?.desktop?.Service?.RunGoldenOptimizationOnDemand) {
    return await window.go.desktop.Service.RunGoldenOptimizationOnDemand(req);
  }
  const baseCfg = req.custom_initial_config || DEFAULT_GOLDEN_CONFIG;
  return goldenDevEnvelope(
    'synthetic_dynamic_optimization',
    {
      evaluated_at: new Date().toISOString(),
      windows_tested: req.lookback_windows || 50,
      objective_used: req.target_objective || 'max_sharpe',
      applied_to_engine: req.auto_apply_to_engine,
      baseline_metrics: {
        config: baseCfg,
        win_rate: 59.0,
        average_net_return: 1.5,
        profit_factor: 1.48,
        sharpe_ratio: 1.22,
        max_drawdown: 13.5,
        fillable_success_rate: 85.0,
        composite_score_rank: 66.0,
      },
      optimal_metrics: {
        config: { ...DEFAULT_GOLDEN_CONFIG },
        win_rate: 68.0,
        average_net_return: 2.4,
        profit_factor: 1.98,
        sharpe_ratio: 1.79,
        max_drawdown: 9.4,
        fillable_success_rate: 91.5,
        composite_score_rank: 83.4,
      },
      top_ranked_permutations: [],
      improvement_summary: 'بهبود شارپ نسبت به تنظیمات پایه در پنجره‌های آزمایشی (پیش‌نمایش).',
      regime_win_rates: { BULL: 75.0, BEAR: 55.0, RANGE: 67.0 },
      is_simulated: true,
      data_source: 'dev_preview_mock',
    },
    [
      {
        code: 'SYNTHETIC_DEMO_DATA',
        message: 'حالت پیش‌نمایش مرورگر: بهینه‌سازی پویا روی پنجره‌های شبیه‌سازی‌شده اجرا شده است.',
        severity: 'warning',
      },
    ]
  );
}

export async function getMarketTrendAndCapitalFlightIPC(): Promise<EnvelopeResponse<MarketTrendSnapshot>> {
  if (window.go?.desktop?.Service?.GetMarketTrendAndCapitalFlight) {
    return await window.go.desktop.Service.GetMarketTrendAndCapitalFlight();
  }
  return goldenDevEnvelope(
    'dev_preview+market_trend_intel',
    {
      timestamp: new Date().toISOString(),
      regime: 'RANGE_BOUND',
      retail_equities_net_flow: 450000000000,
      fixed_income_net_flow: -157500000000,
      capital_flight_ratio: -0.003,
      capital_flight_severity: 'NONE',
      total_market_trade_value: 48000000000000,
      advance_decline_ratio: 1.35,
      buy_to_sell_queue_ratio: 1.4,
      analysis_summary: 'بازار در محدوده رنج متمایل به تقاضا در نمادهای شاخص‌ساز.',
      weekend_risk_factor: 1.0,
    },
    [
      {
        code: 'DEV_MOCK_DATA',
        message: 'حالت پیش‌نمایش مرورگر: جریان نقدینگی کلان دادهٔ نمونهٔ فرانت‌اند است.',
        severity: 'warning',
      },
      {
        code: 'ESTIMATED_FIXED_INCOME_FLOW',
        message: 'جریان نقدینگی صندوق‌های درآمد ثابت به‌صورت تقریبی (-۳۵٪ جریان خرد) برآورد شده است.',
        severity: 'warning',
      },
    ]
  );
}

export async function analyzeStockPsychologyIPC(
  symbol: string
): Promise<EnvelopeResponse<StockPsychologyMetrics>> {
  if (window.go?.desktop?.Service?.AnalyzeStockPsychology) {
    return await window.go.desktop.Service.AnalyzeStockPsychology(symbol);
  }
  return goldenDevEnvelope(
    'dev_preview+stock_psychology',
    {
      last_vs_close_spread_pct: 1.25,
      closing_strength_score: 0.78,
      fear_greed_index: 68.0,
      sentiment: 'CONFIDENT_BULLISH',
      late_session_aggression: 'BUYER_PUSH',
      fake_queue_suspected: false,
      psychology_score: 0.81,
      psychology_insights: [
        `تقاضای پایانی مثبت در ${symbol} با فاصله +۱.۲۵٪ بالاتر از قیمت پایانی`,
        'نبود نشانه اردرچینی غیرعادی در سمت خرید',
      ],
    },
    [
      {
        code: 'DEV_MOCK_DATA',
        message: 'حالت پیش‌نمایش مرورگر: تحلیل روانشناسی تابلو دادهٔ نمونهٔ فرانت‌اند است.',
        severity: 'warning',
      },
    ]
  );
}

export async function forecastSymbolTrendIPC(
  symbol: string
): Promise<EnvelopeResponse<TrendForecastResult>> {
  if (window.go?.desktop?.Service?.ForecastSymbolTrend) {
    return await window.go.desktop.Service.ForecastSymbolTrend(symbol);
  }
  return goldenDevEnvelope(
    'dev_preview+trend_forecast',
    {
      symbol,
      company_name: symbol,
      evaluation_horizon: '1-DAY (T+1) & 3-DAY (T+3)',
      forecast_1d: 'MILD_UP',
      forecast_3d: 'STRONG_UP',
      confidence_score: 74.0,
      expected_return_pct_3d: 3.4,
      market_alignment_factor: 1.05,
      catalyst_drivers: ['قدرت خریدار حقیقی مناسب', 'حاشیه امنیت بنیادی قابل قبول'],
      risk_headwinds: ['مقاومت کوتاه‌مدت در سقف کانال'],
      forecasting_summary: `برآورد روند صعودی ملایم برای ${symbol} در افق ۱ تا ۳ روزه (پیش‌نمایش).`,
    },
    [
      {
        code: 'DEV_MOCK_DATA',
        message: 'حالت پیش‌نمایش مرورگر: پیش‌بینی روند نماد دادهٔ نمونهٔ فرانت‌اند است.',
        severity: 'warning',
      },
    ]
  );
}

export async function getBottomReversalPicksIPC(): Promise<EnvelopeResponse<ScoredGoldenSymbol[]>> {
  if (window.go?.desktop?.Service?.GetBottomReversalPicks) {
    return await window.go.desktop.Service.GetBottomReversalPicks();
  }
  const screenMock = await runGoldenScreenerIPC(DEFAULT_GOLDEN_CONFIG);
  return goldenDevEnvelope(
    'dev_preview+bottom_reversal_picks',
    screenMock.data?.bottom_reversal_picks || [],
    screenMock.warnings
  );
}

export async function analyzePriceActionIPC(
  symbol: string
): Promise<EnvelopeResponse<PriceActionMetrics>> {
  if (window.go?.desktop?.Service?.AnalyzePriceAction) {
    return await window.go.desktop.Service.AnalyzePriceAction(symbol);
  }
  return goldenDevEnvelope(
    'dev_preview+price_action',
    {
      symbol,
      primary_pattern: 'HAMMER_PIN_BAR',
      market_structure: 'BULLISH_CHOCH',
      body_ratio_pct: 28.5,
      lower_wick_ratio_pct: 56.0,
      upper_wick_ratio_pct: 15.5,
      is_bullish_rejection: true,
      is_bearish_rejection: false,
      is_stopping_volume: true,
      has_bullish_fvg: true,
      fvg_size_pct: 1.4,
      price_action_score: 0.84,
      price_action_signals: [
        'سایه پایینی بلند و رد قیمتی تقاضا در کف',
        'تغییر ساختار به صعودی (Bullish CHoCH)',
      ],
    },
    [
      {
        code: 'DEV_MOCK_DATA',
        message: 'حالت پیش‌نمایش مرورگر: تحلیل پرایس‌اکشن دادهٔ نمونهٔ فرانت‌اند است.',
        severity: 'warning',
      },
    ]
  );
}

/**
 * Flushes in-memory market and provider caches.
 */
export async function clearCacheIPC(): Promise<EnvelopeResponse<boolean>> {
  if (window.go?.desktop?.Service?.ClearCache) {
    return await window.go.desktop.Service.ClearCache();
  }
  return {
    schema_version: '1.0.0',
    status: 'success',
    data: true,
    meta: {
      source: 'cache_management',
      fetched_at: new Date().toISOString(),
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
    },
    warnings: [],
    error: null,
  };
}
