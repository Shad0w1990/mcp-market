import {
  Candidate,
  EnvelopeResponse,
  FeatureDef,
  FundamentalsSummary,
  HealthData,
  ManagedFormula,
  SearchSymbolsOutput,
  Watchlist,
  WatchlistItemData,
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
