import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  DEFAULT_GOLDEN_CONFIG,
  analyzePriceActionIPC,
  analyzeStockPsychologyIPC,
  clearCacheIPC,
  forecastSymbolTrendIPC,
  getBottomReversalPicksIPC,
  getMarketTrendAndCapitalFlightIPC,
  runGoldenBacktestIPC,
  runGoldenOptimizationIPC,
  runGoldenOptimizationOnDemandIPC,
  runGoldenScreenerIPC,
} from './wailsBridge';
import type { EnvelopeResponse, GoldenBacktestRequest, GoldenConfig } from '../types/envelope';

function makeEnvelope<T>(source: string, data: T): EnvelopeResponse<T> {
  return {
    schema_version: '1.0.0',
    status: 'success',
    data,
    meta: {
      source,
      fetched_at: '2026-12-17T10:00:00Z',
      timezone: 'Asia/Tehran',
      calendar: 'solar_hijri',
      is_cached: false,
      cache_age_seconds: 0,
    },
    warnings: [],
    error: null,
  };
}

const sampleBacktestReq: GoldenBacktestRequest = {
  lookback_days: 10,
  horizon_days: 5,
  initial_capital: 1_000_000_000,
  fee_model: {
    buy_fee_rate: 0.00369,
    sell_fee_rate: 0.00889,
    slippage_rate: 0.001,
    daily_price_limit_pct: 5,
  },
};

describe('DEFAULT_GOLDEN_CONFIG', () => {
  it('defines all 13 Go-aligned fields with 7 factor weights summing to 1.0', () => {
    const weightSum =
      DEFAULT_GOLDEN_CONFIG.smart_money_weight +
      DEFAULT_GOLDEN_CONFIG.fundamental_weight +
      DEFAULT_GOLDEN_CONFIG.psychology_weight +
      DEFAULT_GOLDEN_CONFIG.forecast_weight +
      DEFAULT_GOLDEN_CONFIG.price_action_weight +
      DEFAULT_GOLDEN_CONFIG.technical_weight +
      DEFAULT_GOLDEN_CONFIG.buyability_weight;

    expect(weightSum).toBeCloseTo(1.0, 6);
    expect(DEFAULT_GOLDEN_CONFIG.exclude_hostile_institutional_dumps).toBe(true);
    expect(DEFAULT_GOLDEN_CONFIG.exclude_locked_buy_queues).toBe(true);
    expect(DEFAULT_GOLDEN_CONFIG.exclude_suspended).toBe(true);
    expect(DEFAULT_GOLDEN_CONFIG.max_allowed_queue_ratio).toBeGreaterThan(0);
  });
});

describe('wailsBridge Golden IPC & preview fallbacks', () => {
  const globalHolder = globalThis as unknown as { window?: unknown };
  const originalWindow = globalHolder.window;

  beforeEach(() => {
    globalHolder.window = {};
  });

  afterEach(() => {
    if (originalWindow === undefined) {
      delete globalHolder.window;
    } else {
      globalHolder.window = originalWindow;
    }
    vi.restoreAllMocks();
  });

  it('forwards Golden IPC calls to window.go.desktop.Service when available', async () => {
    const customCfg: GoldenConfig = { ...DEFAULT_GOLDEN_CONFIG, min_trade_value: 50_000_000_000 };
    const screenerSpy = vi.fn().mockResolvedValue(makeEnvelope('go_screener', { total_universe_count: 42 }));
    const backtestSpy = vi.fn().mockResolvedValue(makeEnvelope('go_backtest', { lookback_sessions: 10 }));
    const optSpy = vi.fn().mockResolvedValue(makeEnvelope('go_opt', { total_windows_evaluated: 20 }));
    const optDemandSpy = vi.fn().mockResolvedValue(makeEnvelope('go_opt_demand', { windows_tested: 15 }));
    const trendSpy = vi.fn().mockResolvedValue(makeEnvelope('go_trend', { regime: 'BULL_MARKET' }));
    const psychSpy = vi.fn().mockResolvedValue(makeEnvelope('go_psych', { sentiment: 'CONFIDENT_BULLISH' }));
    const forecastSpy = vi.fn().mockResolvedValue(makeEnvelope('go_forecast', { symbol: 'فولاد' }));
    const reversalSpy = vi.fn().mockResolvedValue(makeEnvelope('go_reversal', []));
    const paSpy = vi.fn().mockResolvedValue(makeEnvelope('go_pa', { symbol: 'فملی' }));
    const clearSpy = vi.fn().mockResolvedValue(makeEnvelope('go_clear', true));

    globalHolder.window = {
      go: {
        desktop: {
          Service: {
            RunGoldenScreener: screenerSpy,
            RunGoldenBacktest: backtestSpy,
            RunGoldenOptimization: optSpy,
            RunGoldenOptimizationOnDemand: optDemandSpy,
            GetMarketTrendAndCapitalFlight: trendSpy,
            AnalyzeStockPsychology: psychSpy,
            ForecastSymbolTrend: forecastSpy,
            GetBottomReversalPicks: reversalSpy,
            AnalyzePriceAction: paSpy,
            ClearCache: clearSpy,
          },
        },
      },
    };

    const sRes = await runGoldenScreenerIPC(customCfg);
    expect(screenerSpy).toHaveBeenCalledWith(customCfg);
    expect(sRes.meta?.source).toBe('go_screener');

    expect((await runGoldenBacktestIPC(sampleBacktestReq)).meta?.source).toBe('go_backtest');
    expect(backtestSpy).toHaveBeenCalledWith(sampleBacktestReq);

    expect((await runGoldenOptimizationIPC()).meta?.source).toBe('go_opt');
    expect(optSpy).toHaveBeenCalledTimes(1);

    const dReq = { lookback_windows: 15, target_objective: 'max_sharpe' as const, auto_apply_to_engine: false };
    expect((await runGoldenOptimizationOnDemandIPC(dReq)).meta?.source).toBe('go_opt_demand');
    expect(optDemandSpy).toHaveBeenCalledWith(dReq);

    expect((await getMarketTrendAndCapitalFlightIPC()).meta?.source).toBe('go_trend');
    expect((await analyzeStockPsychologyIPC('فولاد')).meta?.source).toBe('go_psych');
    expect(psychSpy).toHaveBeenCalledWith('فولاد');
    expect((await forecastSymbolTrendIPC('فولاد')).meta?.source).toBe('go_forecast');
    expect((await getBottomReversalPicksIPC()).meta?.source).toBe('go_reversal');
    expect((await analyzePriceActionIPC('فملی')).meta?.source).toBe('go_pa');
    expect((await clearCacheIPC()).data).toBe(true);
  });

  it('marks preview fallback responses explicitly as simulated/dev-mock with Tehran metadata', async () => {
    const bt = await runGoldenBacktestIPC(sampleBacktestReq);
    expect(bt.status).toBe('success');
    expect(bt.meta?.timezone).toBe('Asia/Tehran');
    expect(bt.meta?.calendar).toBe('solar_hijri');
    expect(bt.data?.is_simulated).toBe(true);
    expect(bt.warnings.some((w) => w.code === 'SYNTHETIC_DEMO_DATA')).toBe(true);

    const opt = await runGoldenOptimizationIPC();
    expect(opt.data?.is_simulated).toBe(true);
    expect(opt.warnings.some((w) => w.code === 'SYNTHETIC_DEMO_DATA')).toBe(true);

    const dynOpt = await runGoldenOptimizationOnDemandIPC({
      lookback_windows: 30,
      target_objective: 'balanced',
      auto_apply_to_engine: false,
    });
    expect(dynOpt.data?.is_simulated).toBe(true);

    const trend = await getMarketTrendAndCapitalFlightIPC();
    expect(trend.warnings.some((w) => w.code === 'DEV_MOCK_DATA')).toBe(true);

    const psych = await analyzeStockPsychologyIPC('شستا');
    expect(psych.warnings.some((w) => w.code === 'DEV_MOCK_DATA')).toBe(true);
    expect(psych.data?.psychology_insights.some((line) => line.includes('شستا'))).toBe(true);

    const forecast = await forecastSymbolTrendIPC('وبملت');
    expect(forecast.data?.symbol).toBe('وبملت');
    expect(forecast.warnings.some((w) => w.code === 'DEV_MOCK_DATA')).toBe(true);

    const pa = await analyzePriceActionIPC('خودرو');
    expect(pa.data?.symbol).toBe('خودرو');
    expect(pa.warnings.some((w) => w.code === 'DEV_MOCK_DATA')).toBe(true);

    const rev = await getBottomReversalPicksIPC();
    expect(rev.status).toBe('success');
    expect(Array.isArray(rev.data)).toBe(true);
  });
});
