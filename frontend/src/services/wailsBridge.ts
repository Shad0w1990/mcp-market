import { EnvelopeResponse, HealthData, SearchSymbolsOutput } from '../types/envelope';

// Type definition for Wails window runtime bindings
declare global {
  interface Window {
    go?: {
      desktop?: {
        Service?: {
          GetHealth: () => Promise<EnvelopeResponse<HealthData>>;
          SearchSymbols: (query: string) => Promise<EnvelopeResponse<SearchSymbolsOutput>>;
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
