import React, { useEffect, useState } from 'react';
import {
  analyzePriceActionIPC,
  analyzeStockPsychologyIPC,
  DEFAULT_GOLDEN_CONFIG,
  forecastSymbolTrendIPC,
  getBottomReversalPicksIPC,
  getMarketTrendAndCapitalFlightIPC,
  runGoldenBacktestIPC,
  runGoldenOptimizationIPC,
  runGoldenOptimizationOnDemandIPC,
  runGoldenScreenerIPC,
} from '../services/wailsBridge';
import {
  DynamicOptimizationResult,
  EnvelopeWarning,
  GoldenBacktestSummary,
  GoldenConfig,
  GoldenOptimizationReport,
  GoldenScreenResult,
  MarketCategory,
  MarketTrendSnapshot,
  PriceActionMetrics,
  ScoredGoldenSymbol,
  StockPsychologyMetrics,
  TrendForecastResult,
} from '../types/envelope';
import { WarningsBanner } from './WarningsBanner';

interface GoldenViewProps {
  onNavigateToSymbol?: (symbol: string) => void;
}

const WEIGHT_FIELDS: { key: keyof GoldenConfig; label: string }[] = [
  { key: 'smart_money_weight', label: 'پول هوشمند' },
  { key: 'fundamental_weight', label: 'بنیادی و کدال' },
  { key: 'psychology_weight', label: 'روانشناسی تابلو' },
  { key: 'forecast_weight', label: 'پیش‌بینی روند' },
  { key: 'price_action_weight', label: 'پرایس‌اکشن' },
  { key: 'technical_weight', label: 'تکنیکال' },
  { key: 'buyability_weight', label: 'قابلیت خرید' },
];

export const GoldenView: React.FC<GoldenViewProps> = ({ onNavigateToSymbol }) => {
  const [config, setConfig] = useState<GoldenConfig>({ ...DEFAULT_GOLDEN_CONFIG });
  const [showAdvancedWeights, setShowAdvancedWeights] = useState<boolean>(false);
  const [activeSection, setActiveSection] = useState<'screener' | 'symbol_intel' | 'lab'>('screener');

  const [loading, setLoading] = useState<boolean>(false);
  const [result, setResult] = useState<GoldenScreenResult | null>(null);
  const [warnings, setWarnings] = useState<EnvelopeWarning[]>([]);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [viewGrouping, setViewGrouping] = useState<'sector' | 'market'>('sector');
  const [activeMarketTab, setActiveMarketTab] = useState<MarketCategory>('بورس');
  const [activeSectorTab, setActiveSectorTab] = useState<string>('فلزات اساسی');
  const [activeStrategyMode, setActiveStrategyMode] = useState<'golden5' | 'bottom_reversal'>('golden5');

  // Macro market trend state
  const [marketTrend, setMarketTrend] = useState<MarketTrendSnapshot | null>(null);
  const [trendWarnings, setTrendWarnings] = useState<EnvelopeWarning[]>([]);
  const [loadingTrend, setLoadingTrend] = useState<boolean>(false);

  // Bottom reversal standalone refresh
  const [standaloneReversals, setStandaloneReversals] = useState<ScoredGoldenSymbol[] | null>(null);
  const [loadingReversals, setLoadingReversals] = useState<boolean>(false);

  // Symbol Deep-Dive (Psychology + Forecast + Price Action)
  const [intelSymbol, setIntelSymbol] = useState<string>('فولاد');
  const [intelLoading, setIntelLoading] = useState<boolean>(false);
  const [intelError, setIntelError] = useState<string | null>(null);
  const [intelWarnings, setIntelWarnings] = useState<EnvelopeWarning[]>([]);
  const [psychologyData, setPsychologyData] = useState<StockPsychologyMetrics | null>(null);
  const [forecastData, setForecastData] = useState<TrendForecastResult | null>(null);
  const [priceActionData, setPriceActionData] = useState<PriceActionMetrics | null>(null);

  // Golden Backtest & Optimization Lab
  const [btLookbackDays, setBtLookbackDays] = useState<number>(5);
  const [btHorizonDays, setBtHorizonDays] = useState<number>(3);
  const [btInitialCapital, setBtInitialCapital] = useState<number>(1000000000);
  const [btLoading, setBtLoading] = useState<boolean>(false);
  const [btSummary, setBtSummary] = useState<GoldenBacktestSummary | null>(null);
  const [btWarnings, setBtWarnings] = useState<EnvelopeWarning[]>([]);

  const [optLoading, setOptLoading] = useState<boolean>(false);
  const [optReport, setOptReport] = useState<GoldenOptimizationReport | null>(null);
  const [optWarnings, setOptWarnings] = useState<EnvelopeWarning[]>([]);

  const [dynOptWindows, setDynOptWindows] = useState<number>(50);
  const [dynOptObjective, setDynOptObjective] = useState<'max_sharpe' | 'max_winrate' | 'min_drawdown' | 'balanced'>('max_sharpe');
  const [dynOptAutoApply, setDynOptAutoApply] = useState<boolean>(true);
  const [dynOptLoading, setDynOptLoading] = useState<boolean>(false);
  const [dynOptResult, setDynOptResult] = useState<DynamicOptimizationResult | null>(null);
  const [dynOptWarnings, setDynOptWarnings] = useState<EnvelopeWarning[]>([]);
  const [labError, setLabError] = useState<string | null>(null);

  const getSortedSectors = (cats?: Record<string, { top_5?: unknown[]; eligible_count?: number; total_evaluated?: number }>) => {
    if (!cats) return [];
    return Object.keys(cats)
      .filter((sec) => (cats[sec]?.top_5?.length || 0) > 0)
      .sort((a, b) => {
        const eligDiff = (cats[b]?.eligible_count || 0) - (cats[a]?.eligible_count || 0);
        if (eligDiff !== 0) return eligDiff;
        return (cats[b]?.total_evaluated || 0) - (cats[a]?.total_evaluated || 0);
      });
  };

  const executeGoldenScreen = async () => {
    setLoading(true);
    setErrorMsg(null);
    try {
      const res = await runGoldenScreenerIPC(config);
      setWarnings(res.warnings || []);
      if (res.status === 'success' && res.data) {
        setResult(res.data);
        setStandaloneReversals(null);
        if (res.data.market_trend) {
          setMarketTrend(res.data.market_trend);
        }
        const sortedSectors = getSortedSectors(res.data.sector_categories);
        if (sortedSectors.length > 0 && !sortedSectors.includes(activeSectorTab)) {
          setActiveSectorTab(sortedSectors[0]);
        }
      } else {
        setErrorMsg(res.error?.message || 'خطا در اجرای الگوریتم طلایی');
      }
    } catch (err: any) {
      setErrorMsg(err.message || 'خطای غیرمنتظره در ارتباط با سرور');
    } finally {
      setLoading(false);
    }
  };

  const refreshMarketTrend = async () => {
    setLoadingTrend(true);
    try {
      const res = await getMarketTrendAndCapitalFlightIPC();
      setTrendWarnings(res.warnings || []);
      if (res.status === 'success' && res.data) {
        setMarketTrend(res.data);
      }
    } finally {
      setLoadingTrend(false);
    }
  };

  const refreshBottomReversals = async () => {
    setLoadingReversals(true);
    try {
      const res = await getBottomReversalPicksIPC();
      if (res.warnings?.length) setWarnings(res.warnings);
      if (res.status === 'success' && res.data) {
        setStandaloneReversals(res.data);
      } else {
        setErrorMsg(res.error?.message || 'خطا در دریافت کاندیدهای بازگشت از کف');
      }
    } finally {
      setLoadingReversals(false);
    }
  };

  const runSymbolDeepIntel = async (symInput?: string) => {
    const target = (symInput ?? intelSymbol).trim();
    if (!target) return;
    setIntelSymbol(target);
    setActiveSection('symbol_intel');
    setIntelLoading(true);
    setIntelError(null);
    try {
      const [psychRes, fcRes, paRes] = await Promise.all([
        analyzeStockPsychologyIPC(target),
        forecastSymbolTrendIPC(target),
        analyzePriceActionIPC(target),
      ]);
      const combinedWarnings = [
        ...(psychRes.warnings || []),
        ...(fcRes.warnings || []),
        ...(paRes.warnings || []),
      ];
      const deduped = combinedWarnings.filter(
        (w, i, arr) => arr.findIndex((x) => x.code === w.code && x.message === w.message) === i
      );
      setIntelWarnings(deduped);

      if (psychRes.status === 'success' && psychRes.data) setPsychologyData(psychRes.data);
      else setPsychologyData(null);

      if (fcRes.status === 'success' && fcRes.data) setForecastData(fcRes.data);
      else setForecastData(null);

      if (paRes.status === 'success' && paRes.data) setPriceActionData(paRes.data);
      else setPriceActionData(null);

      const firstErr = psychRes.error || fcRes.error || paRes.error;
      if (firstErr && !psychRes.data && !fcRes.data && !paRes.data) {
        setIntelError(firstErr.message);
      }
    } catch (err: any) {
      setIntelError(err.message || 'خطا در تحلیل عمق نماد');
    } finally {
      setIntelLoading(false);
    }
  };

  const executeGoldenBacktest = async () => {
    setBtLoading(true);
    setLabError(null);
    try {
      const res = await runGoldenBacktestIPC({
        lookback_days: btLookbackDays,
        horizon_days: btHorizonDays,
        initial_capital: btInitialCapital,
        fee_model: {
          buy_fee_rate: 0.003712,
          sell_fee_rate: 0.0088,
          slippage_rate: 0.001,
          daily_price_limit_pct: 0.05,
        },
      });
      setBtWarnings(res.warnings || []);
      if (res.status === 'success' && res.data) {
        setBtSummary(res.data);
      } else {
        setLabError(res.error?.message || 'خطا در اجرای بک‌تست موتور طلایی');
      }
    } catch (err: any) {
      setLabError(err.message || 'خطا در اجرای بک‌تست');
    } finally {
      setBtLoading(false);
    }
  };

  const execute100WindowOptimization = async () => {
    setOptLoading(true);
    setLabError(null);
    try {
      const res = await runGoldenOptimizationIPC();
      setOptWarnings(res.warnings || []);
      if (res.status === 'success' && res.data) {
        setOptReport(res.data);
      } else {
        setLabError(res.error?.message || 'خطا در بهینه‌سازی ۱۰۰ پنجره');
      }
    } catch (err: any) {
      setLabError(err.message || 'خطا در بهینه‌سازی ۱۰۰ پنجره');
    } finally {
      setOptLoading(false);
    }
  };

  const executeDynamicOptimization = async () => {
    setDynOptLoading(true);
    setLabError(null);
    try {
      const res = await runGoldenOptimizationOnDemandIPC({
        lookback_windows: dynOptWindows,
        target_objective: dynOptObjective,
        custom_initial_config: config,
        auto_apply_to_engine: dynOptAutoApply,
      });
      setDynOptWarnings(res.warnings || []);
      if (res.status === 'success' && res.data) {
        setDynOptResult(res.data);
      } else {
        setLabError(res.error?.message || 'خطا در بهینه‌سازی پویا');
      }
    } catch (err: any) {
      setLabError(err.message || 'خطا در بهینه‌سازی پویا');
    } finally {
      setDynOptLoading(false);
    }
  };

  const totalWeightSum = WEIGHT_FIELDS.reduce((acc, f) => acc + (Number(config[f.key]) || 0), 0);
  const displayedReversals = standaloneReversals ?? result?.bottom_reversal_picks ?? [];
  const eligibleCount = result
    ? Math.max(
        0,
        result.total_universe_count -
          result.excluded_locked_queue -
          result.excluded_suspended -
          result.excluded_low_liquidity -
          (result.excluded_institutional_dump || 0)
      )
    : 0;

  useEffect(() => {
    executeGoldenScreen();
  }, []);

  const formatRials = (val: number) => {
    if (val >= 1e12) {
      return (val / 1e12).toFixed(2) + ' هـ.م ریال';
    }
    if (val >= 1e9) {
      return (val / 1e9).toFixed(1) + ' م.م ریال';
    }
    return val.toLocaleString('fa-IR') + ' ریال';
  };

  return (
    <div style={{ padding: '24px', maxWidth: '1400px', margin: '0 auto', color: '#f3f4f6', direction: 'rtl' }}>
      {/* Header Banner */}
      <div
        style={{
          background: 'linear-gradient(135deg, rgba(245, 158, 11, 0.15) 0%, rgba(17, 24, 39, 0.8) 100%)',
          border: '1px solid rgba(245, 158, 11, 0.3)',
          borderRadius: '16px',
          padding: '24px',
          marginBottom: '24px',
          boxShadow: '0 8px 32px rgba(0, 0, 0, 0.3)',
        }}
      >
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', flexWrap: 'wrap', gap: '16px' }}>
          <div>
            <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
              <span style={{ fontSize: '28px' }}>🏆</span>
              <h1 style={{ margin: 0, fontSize: '24px', fontWeight: 700, color: '#fbbf24' }}>
                موتور گزینش طلایی (Golden Selector)
              </h1>
              <span
                style={{
                  background: 'rgba(245, 158, 11, 0.2)',
                  color: '#f59e0b',
                  fontSize: '12px',
                  fontWeight: 600,
                  padding: '4px 10px',
                  borderRadius: '20px',
                  border: '1px solid rgba(245, 158, 11, 0.4)',
                }}
              >
                ۲ مرحله‌ای + سنجش صف قفل
              </span>
            </div>
            <p style={{ margin: '8px 0 0 0', color: '#9ca3af', fontSize: '14px', maxWidth: '800px', lineHeight: '1.6' }}>
              الگوریتم چندبعدی (جریان نقدینگی، پول هوشمند، تکنیکال و فاندامنتال). نمادها بر اساس نوع بازار تفکیک شده، از هر بازار ۵ سهم برتر جدا شده و در نهایت <b>۵ سهم طلایی نهایی</b> با لحاظ دقیق <b>قابلیت خرید و عدم قفل بودن در صف</b> استخراج می‌شوند.
            </p>
          </div>

          <button
            onClick={executeGoldenScreen}
            disabled={loading}
            style={{
              background: loading ? '#4b5563' : 'linear-gradient(135deg, #f59e0b 0%, #d97706 100%)',
              color: '#111827',
              fontWeight: 700,
              fontSize: '15px',
              padding: '12px 28px',
              borderRadius: '10px',
              border: 'none',
              cursor: loading ? 'not-allowed' : 'pointer',
              boxShadow: '0 4px 14px rgba(245, 158, 11, 0.4)',
              transition: 'all 0.2s ease',
              display: 'flex',
              alignItems: 'center',
              gap: '8px',
            }}
          >
            {loading ? 'در حال اجرای غربالگری...' : '⚡ اجرای مجدد الگوریتم طلایی'}
          </button>
        </div>

        {/* Sub-view Navigation Tabs */}
        <div style={{ display: 'flex', gap: '8px', marginTop: '16px', flexWrap: 'wrap' }}>
          {[
            { id: 'screener' as const, label: '🏆 غربالگری و رتبه‌بندی ۷ عاملی' },
            { id: 'symbol_intel' as const, label: '🧠 تحلیل عمق نماد (روانشناسی، پیش‌بینی، پرایس‌اکشن)' },
            { id: 'lab' as const, label: '🧪 بک‌تست و بهینه‌سازی پارامترها' },
          ].map((tab) => (
            <button
              key={tab.id}
              onClick={() => setActiveSection(tab.id)}
              style={{
                padding: '8px 16px',
                borderRadius: '8px',
                border: activeSection === tab.id ? '1px solid #f59e0b' : '1px solid #374151',
                background: activeSection === tab.id ? 'rgba(245, 158, 11, 0.2)' : '#111827',
                color: activeSection === tab.id ? '#fbbf24' : '#9ca3af',
                fontWeight: 700,
                fontSize: '13px',
                cursor: 'pointer',
              }}
            >
              {tab.label}
            </button>
          ))}
        </div>

        {/* Filters Controls */}
        <div
          style={{
            marginTop: '16px',
            paddingTop: '16px',
            borderTop: '1px solid rgba(255, 255, 255, 0.1)',
            display: 'flex',
            flexWrap: 'wrap',
            gap: '16px',
            alignItems: 'center',
            fontSize: '13px',
          }}
        >
          <label style={{ display: 'flex', alignItems: 'center', gap: '8px', cursor: 'pointer' }}>
            <input
              type="checkbox"
              checked={config.exclude_locked_buy_queues}
              onChange={(e) => setConfig({ ...config, exclude_locked_buy_queues: e.target.checked })}
              style={{ accentColor: '#f59e0b', width: '16px', height: '16px', cursor: 'pointer' }}
            />
            <span style={{ color: '#e5e7eb', fontWeight: 600 }}>
              🛡️ حذف صف خرید سنگینِ قفل
            </span>
          </label>

          <label style={{ display: 'flex', alignItems: 'center', gap: '8px', cursor: 'pointer' }}>
            <input
              type="checkbox"
              checked={config.exclude_hostile_institutional_dumps}
              onChange={(e) => setConfig({ ...config, exclude_hostile_institutional_dumps: e.target.checked })}
              style={{ accentColor: '#f59e0b', width: '16px', height: '16px', cursor: 'pointer' }}
            />
            <span style={{ color: '#e5e7eb', fontWeight: 600 }}>
              🏦 حذف عرضه آبشاری حقوقی در سقف
            </span>
          </label>

          <label style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <span style={{ color: '#9ca3af' }}>حداقل سرانه خرید حقیقی:</span>
            <input
              type="number"
              step="0.05"
              min="1.0"
              max="3.0"
              value={config.min_buyer_power_ratio}
              onChange={(e) => setConfig({ ...config, min_buyer_power_ratio: parseFloat(e.target.value) || 1.25 })}
              style={{
                background: '#1f2937',
                border: '1px solid #374151',
                borderRadius: '6px',
                color: '#fff',
                padding: '4px 8px',
                width: '70px',
                textAlign: 'center',
              }}
            />
          </label>

          <label style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <span style={{ color: '#9ca3af' }}>حداکثر نسبت صف:</span>
            <input
              type="number"
              step="0.1"
              min="0.5"
              max="10.0"
              value={config.max_allowed_queue_ratio}
              onChange={(e) => setConfig({ ...config, max_allowed_queue_ratio: parseFloat(e.target.value) || 2.2 })}
              style={{
                background: '#1f2937',
                border: '1px solid #374151',
                borderRadius: '6px',
                color: '#fff',
                padding: '4px 8px',
                width: '65px',
                textAlign: 'center',
              }}
            />
          </label>

          <label style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <span style={{ color: '#9ca3af' }}>حداقل ارزش معاملات (میلیارد ریال):</span>
            <input
              type="number"
              step="5"
              min="5"
              value={config.min_trade_value / 1e9}
              onChange={(e) => setConfig({ ...config, min_trade_value: (parseFloat(e.target.value) || 20) * 1e9 })}
              style={{
                background: '#1f2937',
                border: '1px solid #374151',
                borderRadius: '6px',
                color: '#fff',
                padding: '4px 8px',
                width: '80px',
                textAlign: 'center',
              }}
            />
          </label>

          <button
            type="button"
            onClick={() => setShowAdvancedWeights(!showAdvancedWeights)}
            style={{
              background: '#1f2937',
              border: '1px solid #374151',
              borderRadius: '6px',
              color: '#fbbf24',
              padding: '5px 10px',
              fontSize: '12px',
              cursor: 'pointer',
            }}
          >
            {showAdvancedWeights ? '▲ بستن وزن‌های ۷ عامل' : '⚙️ تنظیم وزن‌های ۷ عامل'}
          </button>
        </div>

        {showAdvancedWeights && (
          <div style={{ marginTop: '14px', padding: '14px', background: 'rgba(17, 24, 39, 0.7)', borderRadius: '10px', border: '1px solid #374151' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '10px', fontSize: '12px' }}>
              <span style={{ color: '#d1d5db', fontWeight: 600 }}>
                وزن‌های امتیازدهی ترکیبی (جمع فعلی: <b style={{ color: Math.abs(totalWeightSum - 1) < 0.02 ? '#34d399' : '#fbbf24' }}>{totalWeightSum.toFixed(2)}</b> — در موتور نرمال‌سازی می‌شود)
              </span>
              <button
                type="button"
                onClick={() => setConfig({ ...DEFAULT_GOLDEN_CONFIG })}
                style={{ background: '#374151', color: '#e5e7eb', border: 'none', borderRadius: '6px', padding: '4px 10px', fontSize: '11px', cursor: 'pointer' }}
              >
                بازنشانی به پیش‌فرض استاندارد
              </button>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(150px, 1fr))', gap: '10px' }}>
              {WEIGHT_FIELDS.map((wf) => (
                <label key={wf.key} style={{ display: 'flex', flexDirection: 'column', gap: '4px', fontSize: '12px' }}>
                  <span style={{ color: '#9ca3af' }}>{wf.label}</span>
                  <input
                    type="number"
                    step="0.05"
                    min="0"
                    max="1"
                    value={Number(config[wf.key])}
                    onChange={(e) => setConfig({ ...config, [wf.key]: Math.max(0, parseFloat(e.target.value) || 0) })}
                    style={{ background: '#1f2937', border: '1px solid #374151', borderRadius: '6px', color: '#fff', padding: '4px 8px' }}
                  />
                </label>
              ))}
            </div>
          </div>
        )}
      </div>

      {activeSection === 'screener' && (
        <>
          <WarningsBanner warnings={[...warnings, ...trendWarnings.filter((tw) => !warnings.some((w) => w.code === tw.code))]} />

          {errorMsg && (
            <div style={{ background: 'rgba(239, 68, 68, 0.2)', border: '1px solid #ef4444', borderRadius: '8px', padding: '12px 16px', marginBottom: '20px', color: '#fca5a5' }}>
              {errorMsg}
            </div>
          )}

          {/* Market Trend & Capital Flight Bar */}
          {marketTrend && (
            <div style={{ background: '#111827', border: '1px solid #334155', borderRadius: '12px', padding: '14px 18px', marginBottom: '18px' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: '12px' }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: '10px', flexWrap: 'wrap' }}>
                  <span style={{ fontWeight: 700, color: '#fbbf24', fontSize: '14px' }}>📡 نبض کلان و خروج پول:</span>
                  <span style={{ background: 'rgba(59, 130, 246, 0.2)', color: '#93c5fd', padding: '2px 10px', borderRadius: '8px', fontSize: '12px', fontWeight: 700 }}>
                    {marketTrend.regime}
                  </span>
                  <span style={{ fontSize: '12px', color: '#d1d5db' }}>
                    خالص خرد: <b style={{ color: marketTrend.retail_equities_net_flow >= 0 ? '#34d399' : '#f87171' }}>{formatRials(marketTrend.retail_equities_net_flow)}</b>
                  </span>
                  <span style={{ fontSize: '12px', color: '#9ca3af' }}>
                    صعودی/نزولی: <b style={{ color: '#e5e7eb' }}>{marketTrend.advance_decline_ratio.toFixed(2)}</b> | صف خرید/فروش: <b style={{ color: '#e5e7eb' }}>{marketTrend.buy_to_sell_queue_ratio.toFixed(2)}</b>
                  </span>
                </div>
                <button
                  onClick={refreshMarketTrend}
                  disabled={loadingTrend}
                  style={{ background: '#1f2937', color: '#93c5fd', border: '1px solid #3b82f6', borderRadius: '6px', padding: '4px 10px', fontSize: '12px', cursor: 'pointer' }}
                >
                  {loadingTrend ? 'در حال بروزرسانی...' : '🔄 بروزرسانی نبض بازار'}
                </button>
              </div>
              <div style={{ marginTop: '6px', fontSize: '12px', color: '#9ca3af' }}>{marketTrend.analysis_summary}</div>
            </div>
          )}

          {/* Metrics Exclusion Bar */}
          {result && (
            <div
              style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))',
                gap: '12px',
                marginBottom: '24px',
              }}
            >
              <div style={{ background: '#111827', border: '1px solid #1f2937', borderRadius: '10px', padding: '12px 16px' }}>
                <div style={{ color: '#9ca3af', fontSize: '12px' }}>کل یونیورس ارزیابی‌شده</div>
                <div style={{ fontSize: '20px', fontWeight: 700, color: '#f3f4f6', marginTop: '4px' }}>
                  {result.total_universe_count} نماد
                </div>
              </div>
              <div style={{ background: '#111827', border: '1px solid rgba(239, 68, 68, 0.3)', borderRadius: '10px', padding: '12px 16px' }}>
                <div style={{ color: '#f87171', fontSize: '12px' }}>🚫 فیلتر صف قفل / کم‌نقدشونده / حقوقی</div>
                <div style={{ fontSize: '15px', fontWeight: 700, color: '#fca5a5', marginTop: '6px' }}>
                  صف: {result.excluded_locked_queue} | ارزش: {result.excluded_low_liquidity} | حقوقی: {result.excluded_institutional_dump || 0}
                </div>
              </div>
              <div style={{ background: '#111827', border: '1px solid rgba(16, 185, 129, 0.3)', borderRadius: '10px', padding: '12px 16px' }}>
                <div style={{ color: '#34d399', fontSize: '12px' }}>✅ واجدین شرایط معامله روان</div>
                <div style={{ fontSize: '20px', fontWeight: 700, color: '#6ee7b7', marginTop: '4px' }}>
                  {eligibleCount} نماد
                </div>
              </div>
              <div style={{ background: '#111827', border: '1px solid #1f2937', borderRadius: '10px', padding: '12px 16px' }}>
                <div style={{ color: '#9ca3af', fontSize: '12px' }}>وضعیت زمان ارزیابی</div>
                <div style={{ fontSize: '13px', fontWeight: 600, color: '#d1d5db', marginTop: '8px' }}>
                  {new Date(result.evaluated_at).toLocaleString('fa-IR')}
                </div>
              </div>
            </div>
          )}

      {/* SECTION 1: TOP PICKS (FINAL GOLDEN 5 vs BOTTOM REVERSAL HUNTER) */}
      {result && (
        <div style={{ marginBottom: '40px' }}>
          {/* Strategy Mode Switcher Tabs */}
          <div style={{ display: 'flex', gap: '12px', marginBottom: '20px', flexWrap: 'wrap', alignItems: 'center' }}>
            <button
              onClick={() => setActiveStrategyMode('golden5')}
              style={{
                padding: '10px 22px',
                borderRadius: '12px',
                border: 'none',
                cursor: 'pointer',
                fontWeight: 700,
                fontSize: '14px',
                background: activeStrategyMode === 'golden5' ? 'linear-gradient(135deg, #f59e0b 0%, #d97706 100%)' : '#1f2937',
                color: activeStrategyMode === 'golden5' ? '#111827' : '#9ca3af',
                boxShadow: activeStrategyMode === 'golden5' ? '0 4px 14px rgba(245, 158, 11, 0.4)' : 'none',
                display: 'flex',
                alignItems: 'center',
                gap: '8px',
                transition: 'all 0.2s ease',
              }}
            >
              <span>🌟</span> ۵ سهم طلایی نهایی (Final Golden 5)
              <span
                style={{
                  background: activeStrategyMode === 'golden5' ? 'rgba(0,0,0,0.2)' : '#374151',
                  color: activeStrategyMode === 'golden5' ? '#111827' : '#d1d5db',
                  padding: '2px 8px',
                  borderRadius: '10px',
                  fontSize: '11px',
                  fontWeight: 800,
                }}
              >
                {result.final_golden_5.length}
              </span>
            </button>

            <button
              onClick={() => setActiveStrategyMode('bottom_reversal')}
              style={{
                padding: '10px 22px',
                borderRadius: '12px',
                border: 'none',
                cursor: 'pointer',
                fontWeight: 700,
                fontSize: '14px',
                background: activeStrategyMode === 'bottom_reversal' ? 'linear-gradient(135deg, #10b981 0%, #059669 100%)' : '#1f2937',
                color: activeStrategyMode === 'bottom_reversal' ? '#ffffff' : '#9ca3af',
                boxShadow: activeStrategyMode === 'bottom_reversal' ? '0 4px 14px rgba(16, 185, 129, 0.4)' : 'none',
                display: 'flex',
                alignItems: 'center',
                gap: '8px',
                transition: 'all 0.2s ease',
              }}
            >
              <span>🎯</span> شکارچی پایان اصلاح نزولی (Bottom Reversal Hunter)
              <span
                style={{
                  background: activeStrategyMode === 'bottom_reversal' ? 'rgba(255,255,255,0.25)' : '#374151',
                  color: '#ffffff',
                  padding: '2px 8px',
                  borderRadius: '10px',
                  fontSize: '11px',
                  fontWeight: 800,
                }}
              >
                {displayedReversals.length}
              </span>
            </button>
          </div>

          {/* Mode 1: Final Golden 5 Cards */}
          {activeStrategyMode === 'golden5' && result.final_golden_5.length > 0 && (
            <div>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: '16px' }}>
                <h2 style={{ margin: 0, fontSize: '18px', fontWeight: 700, color: '#fbbf24', display: 'flex', alignItems: 'center', gap: '8px' }}>
                  <span>🌟</span> برترین فرصت‌های همگرایی ۴ عاملی بازار
                </h2>
                <span style={{ fontSize: '13px', color: '#10b981', fontWeight: 600 }}>
                  ✓ تاییدشده برای قابلیت معامله روان و عدم گیرایی در صف قفل
                </span>
              </div>

              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(260px, 1fr))', gap: '16px' }}>
                {result.final_golden_5.map((sym) => (
                  <div
                    key={sym.ins_code}
                    style={{
                      background: 'linear-gradient(145deg, #182234 0%, #0f172a 100%)',
                      border: sym.rank === 1 ? '2px solid #f59e0b' : '1px solid #334155',
                      borderRadius: '16px',
                      padding: '20px',
                      boxShadow: sym.rank === 1 ? '0 10px 25px rgba(245, 158, 11, 0.25)' : '0 4px 12px rgba(0,0,0,0.3)',
                      display: 'flex',
                      flexDirection: 'column',
                      justifyContent: 'space-between',
                      position: 'relative',
                      overflow: 'hidden',
                    }}
                  >
                    <div
                      style={{
                        position: 'absolute',
                        top: '12px',
                        left: '12px',
                        background: sym.rank === 1 ? '#f59e0b' : '#374151',
                        color: sym.rank === 1 ? '#111827' : '#f3f4f6',
                        fontWeight: 800,
                        fontSize: '12px',
                        padding: '3px 10px',
                        borderRadius: '12px',
                      }}
                    >
                      رتبه #{sym.rank}
                    </div>

                    <div>
                      <div style={{ display: 'flex', alignItems: 'baseline', gap: '8px', marginTop: '4px' }}>
                        <span
                          onClick={() => onNavigateToSymbol && onNavigateToSymbol(sym.symbol)}
                          style={{
                            fontSize: '22px',
                            fontWeight: 800,
                            color: '#60a5fa',
                            cursor: 'pointer',
                            textDecoration: 'underline',
                          }}
                        >
                          {sym.symbol}
                        </span>
                        <span style={{ fontSize: '12px', color: '#9ca3af' }}>({sym.market})</span>
                        {sym.regime && (
                          <span
                            style={{
                              fontSize: '11px',
                              padding: '2px 8px',
                              borderRadius: '6px',
                              fontWeight: 600,
                              background: sym.regime.asset_class === 'صندوق اهرمی' ? 'rgba(168, 85, 247, 0.2)' : 'rgba(59, 130, 246, 0.2)',
                              color: sym.regime.asset_class === 'صندوق اهرمی' ? '#c084fc' : '#93c5fd',
                              border: sym.regime.asset_class === 'صندوق اهرمی' ? '1px solid rgba(168, 85, 247, 0.4)' : '1px solid rgba(59, 130, 246, 0.3)',
                            }}
                          >
                            {sym.regime.asset_class} (±{sym.regime.detected_limit_pct}٪)
                          </span>
                        )}
                      </div>
                      <div style={{ fontSize: '13px', color: '#d1d5db', marginTop: '2px', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
                        {sym.company_name}
                      </div>

                      {/* Price and Return */}
                      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: '14px', paddingBottom: '12px', borderBottom: '1px solid #1e293b' }}>
                        <div>
                          <span style={{ fontSize: '11px', color: '#9ca3af' }}>آخرین قیمت:</span>
                          <div style={{ fontSize: '16px', fontWeight: 700, color: '#f3f4f6' }}>
                            {sym.last_price.toLocaleString('fa-IR')} <span style={{ fontSize: '11px', fontWeight: 400 }}>ریال</span>
                          </div>
                        </div>
                        <div style={{ textAlign: 'left' }}>
                          <span style={{ fontSize: '11px', color: '#9ca3af' }}>تغییر روزانه:</span>
                          <div style={{ fontSize: '15px', fontWeight: 700, color: sym.price_change_pct >= 0 ? '#10b981' : '#ef4444' }}>
                            {sym.price_change_pct > 0 ? '+' : ''}{sym.price_change_pct.toFixed(2)}%
                          </div>
                        </div>
                      </div>

                      {/* Intrinsic Value & Margin of Safety */}
                      {sym.intrinsic_value && sym.intrinsic_value > 0 ? (
                        <div style={{ marginTop: '10px', background: 'rgba(245, 158, 11, 0.08)', border: '1px solid rgba(245, 158, 11, 0.25)', borderRadius: '8px', padding: '8px 10px', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                          <div>
                            <div style={{ fontSize: '11px', color: '#fbbf24', fontWeight: 600 }}>
                              💎 ارزش ذاتی برآوردی (گراهام / NAV):
                            </div>
                            <div style={{ fontSize: '14px', fontWeight: 700, color: '#fef3c7', marginTop: '2px' }}>
                              {sym.intrinsic_value.toLocaleString('fa-IR')} <span style={{ fontSize: '10px', fontWeight: 400 }}>ریال</span>
                            </div>
                          </div>
                          <div style={{ textAlign: 'left' }}>
                            <div style={{ fontSize: '10px', color: '#9ca3af' }}>حاشیه امنیت:</div>
                            <div style={{ fontSize: '13px', fontWeight: 800, color: (sym.margin_of_safety ?? 0) >= 0 ? '#10b981' : '#f87171' }}>
                              {(sym.margin_of_safety ?? 0) > 0 ? '+' : ''}{(sym.margin_of_safety ?? 0).toFixed(1)}%
                            </div>
                            {sym.piotroski_score !== undefined && sym.piotroski_score > 0 && (
                              <div style={{ fontSize: '10px', color: '#93c5fd', marginTop: '2px' }}>
                                کدال: {sym.piotroski_score}/۹
                              </div>
                            )}
                          </div>
                        </div>
                      ) : null}

                      {/* Buyability Status Pill */}
                      <div style={{ marginTop: '12px', background: 'rgba(16, 185, 129, 0.1)', border: '1px solid rgba(16, 185, 129, 0.3)', borderRadius: '8px', padding: '8px 10px', display: 'flex', alignItems: 'center', gap: '8px' }}>
                        <span style={{ fontSize: '14px' }}>🛡️</span>
                        <div>
                          <div style={{ fontSize: '12px', fontWeight: 700, color: '#34d399' }}>
                            قابلیت معامله: روان (احتمال معامله {(sym.execution_prob * 100).toFixed(0)}٪)
                          </div>
                          <div style={{ fontSize: '11px', color: '#9ca3af' }}>
                            ارزش معاملات: {formatRials(sym.value)}
                          </div>
                        </div>
                      </div>

                      {/* Scores breakdown mini bars */}
                      <div style={{ marginTop: '14px', fontSize: '11px' }}>
                        <div style={{ display: 'flex', justifyContent: 'space-between', color: '#9ca3af', marginBottom: '4px' }}>
                          <span>امتیاز کل ترکیب شده:</span>
                          <span style={{ color: '#fbbf24', fontWeight: 700 }}>{(sym.composite_score * 100).toFixed(1)} / ۱۰۰</span>
                        </div>
                        <div style={{ width: '100%', height: '6px', background: '#1e293b', borderRadius: '3px', overflow: 'hidden' }}>
                          <div style={{ width: `${sym.composite_score * 100}%`, height: '100%', background: 'linear-gradient(90deg, #f59e0b, #10b981)', borderRadius: '3px' }} />
                        </div>
                      </div>

                      {/* Why selected bullet list */}
                      <div style={{ marginTop: '14px', background: 'rgba(0,0,0,0.2)', padding: '10px', borderRadius: '8px' }}>
                        <div style={{ fontSize: '11px', color: '#9ca3af', fontWeight: 600, marginBottom: '6px' }}>دلایل انتخاب الگوریتم:</div>
                        <ul style={{ margin: 0, paddingRight: '16px', fontSize: '11px', color: '#cbd5e1', lineHeight: '1.6' }}>
                          {sym.why_selected.map((w, idx) => (
                            <li key={idx}>{w}</li>
                          ))}
                        </ul>
                      </div>
                    </div>

                    <div style={{ display: 'flex', gap: '8px', marginTop: '16px' }}>
                      <button
                        onClick={() => runSymbolDeepIntel(sym.symbol)}
                        style={{
                          flex: 1,
                          background: '#1e293b',
                          color: '#fbbf24',
                          border: '1px solid #f59e0b',
                          borderRadius: '8px',
                          padding: '8px',
                          fontSize: '12px',
                          fontWeight: 600,
                          cursor: 'pointer',
                        }}
                      >
                        🧠 تحلیل روانشناسی و پرایس‌اکشن
                      </button>
                      {onNavigateToSymbol && (
                        <button
                          onClick={() => onNavigateToSymbol(sym.symbol)}
                          style={{
                            flex: 1,
                            background: '#1e293b',
                            color: '#60a5fa',
                            border: '1px solid #3b82f6',
                            borderRadius: '8px',
                            padding: '8px',
                            fontSize: '12px',
                            fontWeight: 600,
                            cursor: 'pointer',
                            transition: 'background 0.2s',
                          }}
                        >
                          🔍 پرونده نماد
                        </button>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* Mode 2: Bottom Reversal Hunter Cards */}
          {activeStrategyMode === 'bottom_reversal' && (
            <div>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: '16px', flexWrap: 'wrap', gap: '10px' }}>
                <h2 style={{ margin: 0, fontSize: '18px', fontWeight: 700, color: '#34d399', display: 'flex', alignItems: 'center', gap: '8px' }}>
                  <span>🎯</span> سهام مستعد چرخش در پایان اصلاح نزولی (Bottom Reversal Picks)
                </h2>
                <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
                  <span style={{ fontSize: '13px', color: '#93c5fd', fontWeight: 600 }}>
                    کشف خشک شدن فشار فروش + ورود پول هوشمند در کف‌های حمایتی
                  </span>
                  <button
                    onClick={refreshBottomReversals}
                    disabled={loadingReversals}
                    style={{ background: '#065f46', color: '#a7f3d0', border: '1px solid #10b981', borderRadius: '6px', padding: '5px 10px', fontSize: '12px', cursor: 'pointer' }}
                  >
                    {loadingReversals ? 'در حال دریافت...' : '🔄 دریافت مستقیم شکارچی کف'}
                  </button>
                </div>
              </div>

              {displayedReversals.length === 0 ? (
                <div style={{ background: '#1e293b', padding: '24px', borderRadius: '12px', textAlign: 'center', color: '#9ca3af' }}>
                  در تاریخچه اخیر هیچ نمادی در فاز انباشت قطعی پایان اصلاح شناسایی نشد.
                </div>
              ) : (
                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))', gap: '16px' }}>
                  {displayedReversals.map((sym, idx) => (
                    <div
                      key={sym.ins_code || idx}
                      style={{
                        background: 'linear-gradient(145deg, #064e3b 0%, #0f172a 100%)',
                        border: idx === 0 ? '2px solid #10b981' : '1px solid #065f46',
                        borderRadius: '16px',
                        padding: '20px',
                        boxShadow: idx === 0 ? '0 10px 25px rgba(16, 185, 129, 0.25)' : '0 4px 12px rgba(0,0,0,0.3)',
                        display: 'flex',
                        flexDirection: 'column',
                        justifyContent: 'space-between',
                        position: 'relative',
                      }}
                    >
                      <div
                        style={{
                          position: 'absolute',
                          top: '12px',
                          left: '12px',
                          background: idx === 0 ? '#10b981' : '#047857',
                          color: '#ffffff',
                          fontWeight: 800,
                          fontSize: '12px',
                          padding: '3px 10px',
                          borderRadius: '12px',
                        }}
                      >
                        کاندید #{idx + 1}
                      </div>

                      <div>
                        <div style={{ display: 'flex', alignItems: 'baseline', gap: '8px', marginTop: '4px' }}>
                          <span
                            onClick={() => onNavigateToSymbol && onNavigateToSymbol(sym.symbol)}
                            style={{
                              fontSize: '22px',
                              fontWeight: 800,
                              color: '#6ee7b7',
                              cursor: 'pointer',
                              textDecoration: 'underline',
                            }}
                          >
                            {sym.symbol}
                          </span>
                          <span style={{ fontSize: '12px', color: '#a7f3d0' }}>({sym.market})</span>
                          <span
                            style={{
                              fontSize: '11px',
                              padding: '2px 8px',
                              borderRadius: '6px',
                              fontWeight: 600,
                              background: 'rgba(16, 185, 129, 0.25)',
                              color: '#6ee7b7',
                              border: '1px solid rgba(16, 185, 129, 0.4)',
                            }}
                          >
                            {sym.bottom_reversal?.exhaustion_stage === 'ACCUMULATION_FLOOR' ? '🛡️ فاز انباشت در کف' : '⚡ فرسودگی هیجان فروش'}
                          </span>
                        </div>
                        <div style={{ fontSize: '13px', color: '#d1d5db', marginTop: '2px' }}>
                          {sym.company_name}
                        </div>

                        {/* Price and Dip Return */}
                        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: '14px', paddingBottom: '12px', borderBottom: '1px solid rgba(255,255,255,0.1)' }}>
                          <div>
                            <span style={{ fontSize: '11px', color: '#9ca3af' }}>آخرین قیمت:</span>
                            <div style={{ fontSize: '16px', fontWeight: 700, color: '#f3f4f6' }}>
                              {sym.last_price.toLocaleString('fa-IR')} <span style={{ fontSize: '11px', fontWeight: 400 }}>ریال</span>
                            </div>
                          </div>
                          <div style={{ textAlign: 'left' }}>
                            <span style={{ fontSize: '11px', color: '#9ca3af' }}>حاشیه امنیت بنیادی:</span>
                            <div style={{ fontSize: '15px', fontWeight: 800, color: '#34d399' }}>
                              +{(sym.margin_of_safety ?? 0).toFixed(1)}%
                            </div>
                          </div>
                        </div>

                        {/* Reversal Confidence Score Bar */}
                        <div style={{ marginTop: '14px', background: 'rgba(0,0,0,0.25)', padding: '10px', borderRadius: '10px' }}>
                          <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '12px', marginBottom: '6px' }}>
                            <span style={{ color: '#9ca3af' }}>ضریب اطمینان چرخش (Confidence):</span>
                            <span style={{ color: '#34d399', fontWeight: 800 }}>
                              {(sym.bottom_reversal?.reversal_confidence_score ?? 80).toFixed(0)}٪
                            </span>
                          </div>
                          <div style={{ width: '100%', height: '8px', background: '#1f2937', borderRadius: '4px', overflow: 'hidden' }}>
                            <div
                              style={{
                                width: `${sym.bottom_reversal?.reversal_confidence_score ?? 80}%`,
                                height: '100%',
                                background: 'linear-gradient(90deg, #10b981, #34d399)',
                                borderRadius: '4px',
                              }}
                            />
                          </div>
                        </div>

                        {/* Dip Metrics Grid */}
                        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '8px', marginTop: '12px' }}>
                          <div style={{ background: 'rgba(0,0,0,0.2)', padding: '8px', borderRadius: '8px' }}>
                            <div style={{ fontSize: '10px', color: '#9ca3af' }}>قدرت خریدار در کف:</div>
                            <div style={{ fontSize: '13px', fontWeight: 700, color: '#6ee7b7' }}>
                              {(sym.bottom_reversal?.buyer_power_at_dip ?? 1.4).toFixed(2)}x
                            </div>
                          </div>

                          <div style={{ background: 'rgba(0,0,0,0.2)', padding: '8px', borderRadius: '8px' }}>
                            <div style={{ fontSize: '10px', color: '#9ca3af' }}>الگوی پرایس‌اکشن:</div>
                            <div style={{ fontSize: '12px', fontWeight: 700, color: '#fbbf24' }}>
                              {sym.price_action?.primary_pattern || 'STOPPING_VOLUME'}
                            </div>
                          </div>
                        </div>

                        {/* Catalysts badges */}
                        {sym.bottom_reversal?.reversal_catalysts && (
                          <div style={{ marginTop: '12px' }}>
                            <div style={{ fontSize: '11px', color: '#9ca3af', marginBottom: '6px' }}>کاتالیزورهای خستگی فروش:</div>
                            <div style={{ display: 'flex', flexWrap: 'wrap', gap: '6px' }}>
                              {sym.bottom_reversal.reversal_catalysts.map((cat, cIdx) => (
                                <span
                                  key={cIdx}
                                  style={{
                                    fontSize: '11px',
                                    background: 'rgba(16, 185, 129, 0.15)',
                                    color: '#a7f3d0',
                                    border: '1px solid rgba(16, 185, 129, 0.3)',
                                    padding: '3px 8px',
                                    borderRadius: '6px',
                                  }}
                                >
                                  ✓ {cat}
                                </span>
                              ))}
                            </div>
                          </div>
                        )}
                      </div>

                      {onNavigateToSymbol && (
                        <button
                          onClick={() => onNavigateToSymbol(sym.symbol)}
                          style={{
                            marginTop: '16px',
                            background: '#064e3b',
                            color: '#a7f3d0',
                            border: '1px solid #10b981',
                            borderRadius: '8px',
                            padding: '8px',
                            fontSize: '12px',
                            fontWeight: 600,
                            cursor: 'pointer',
                            transition: 'all 0.2s',
                          }}
                        >
                          🔍 رصد نقطه ورود و عمق بازار
                        </button>
                      )}
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}
        </div>
      )}

      {/* SECTION 2: STAGE 1 MARKET CATEGORY BREAKDOWN */}
      {result && (
        <div style={{ background: '#111827', border: '1px solid #1f2937', borderRadius: '16px', padding: '24px' }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: '20px', flexWrap: 'wrap', gap: '16px' }}>
            <div>
              <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
                <h3 style={{ margin: 0, fontSize: '18px', fontWeight: 700, color: '#f3f4f6' }}>
                  {viewGrouping === 'sector' ? '🏭 ۵ سهم برتر به تفکیک صنایع و بخش‌ها' : '🏛️ ۵ سهم برتر به تفکیک بازارهای مالی'}
                </h3>
                {/* Toggle Grouping Mode */}
                <div style={{ display: 'flex', background: '#1f2937', borderRadius: '8px', padding: '2px', border: '1px solid #374151' }}>
                  <button
                    onClick={() => setViewGrouping('sector')}
                    style={{
                      background: viewGrouping === 'sector' ? '#f59e0b' : 'transparent',
                      color: viewGrouping === 'sector' ? '#111827' : '#9ca3af',
                      fontWeight: 700,
                      fontSize: '11px',
                      padding: '4px 10px',
                      borderRadius: '6px',
                      border: 'none',
                      cursor: 'pointer',
                    }}
                  >
                    بر اساس صنعت
                  </button>
                  <button
                    onClick={() => setViewGrouping('market')}
                    style={{
                      background: viewGrouping === 'market' ? '#f59e0b' : 'transparent',
                      color: viewGrouping === 'market' ? '#111827' : '#9ca3af',
                      fontWeight: 700,
                      fontSize: '11px',
                      padding: '4px 10px',
                      borderRadius: '6px',
                      border: 'none',
                      cursor: 'pointer',
                    }}
                  >
                    بر اساس بازار
                  </button>
                </div>
              </div>
              <p style={{ margin: '6px 0 0 0', color: '#9ca3af', fontSize: '13px' }}>
                {viewGrouping === 'sector'
                  ? 'نمادهای واجد شرایط در هر صنعت به‌صورت مجزا ارزیابی شده و ۵ سهم برتر هر صنعت گزینش شده‌اند.'
                  : 'نمادهای واجد شرایط در هر بازار بر پایه امتیازهای ۴گانه مرتب شده‌اند.'}
              </p>
            </div>

            {/* Tabs for Sectors or Markets */}
            {viewGrouping === 'sector' && result.sector_categories ? (
              <div style={{ display: 'flex', gap: '6px', background: '#1f2937', padding: '4px', borderRadius: '10px', flexWrap: 'wrap' }}>
                {getSortedSectors(result.sector_categories).map((sec) => (
                  <button
                    key={sec}
                    onClick={() => setActiveSectorTab(sec)}
                    style={{
                      background: activeSectorTab === sec ? '#f59e0b' : 'transparent',
                      color: activeSectorTab === sec ? '#111827' : '#9ca3af',
                      fontWeight: 700,
                      fontSize: '12px',
                      padding: '6px 12px',
                      borderRadius: '8px',
                      border: 'none',
                      cursor: 'pointer',
                      transition: 'all 0.15s ease',
                    }}
                  >
                    {sec} ({result.sector_categories![sec]?.top_5?.length || 0})
                  </button>
                ))}
              </div>
            ) : (
              <div style={{ display: 'flex', gap: '8px', background: '#1f2937', padding: '4px', borderRadius: '10px' }}>
                {(['بورس', 'فرابورس', 'پایه'] as MarketCategory[]).map((m) => (
                  <button
                    key={m}
                    onClick={() => setActiveMarketTab(m)}
                    style={{
                      background: activeMarketTab === m ? '#f59e0b' : 'transparent',
                      color: activeMarketTab === m ? '#111827' : '#9ca3af',
                      fontWeight: 700,
                      fontSize: '13px',
                      padding: '8px 16px',
                      borderRadius: '8px',
                      border: 'none',
                      cursor: 'pointer',
                      transition: 'all 0.15s ease',
                    }}
                  >
                    {m} ({result.market_categories[m]?.top_5?.length || 0})
                  </button>
                ))}
              </div>
            )}
          </div>

          {/* Table of Top 5 in Selected Sector / Market */}
          {(() => {
            const currentPicks =
              viewGrouping === 'sector'
                ? result.sector_categories?.[activeSectorTab]?.top_5 || []
                : result.market_categories[activeMarketTab]?.top_5 || [];

            return (
              <div style={{ overflowX: 'auto' }}>
                <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: '13px', textAlign: 'right' }}>
                  <thead>
                    <tr style={{ background: '#1f2937', color: '#9ca3af', borderBottom: '1px solid #374151' }}>
                      <th style={{ padding: '12px 14px' }}>رتبه</th>
                      <th style={{ padding: '12px 14px' }}>نماد</th>
                      <th style={{ padding: '12px 14px' }}>شرکت</th>
                      <th style={{ padding: '12px 14px' }}>صنعت / تابلو</th>
                      <th style={{ padding: '12px 14px' }}>آخرین قیمت</th>
                      <th style={{ padding: '12px 14px' }}>تغییر روز</th>
                      <th style={{ padding: '12px 14px' }}>ارزش معاملات</th>
                      <th style={{ padding: '12px 14px' }}>امتیاز کل</th>
                      <th style={{ padding: '12px 14px' }}>وضعیت خرید</th>
                      <th style={{ padding: '12px 14px' }}>اقدام</th>
                    </tr>
                  </thead>
                  <tbody>
                    {currentPicks.map((sym, index) => (
                      <tr
                        key={sym.ins_code}
                        style={{
                          borderBottom: '1px solid #1f2937',
                          background: index % 2 === 0 ? 'rgba(255,255,255,0.01)' : 'transparent',
                        }}
                      >
                        <td style={{ padding: '12px 14px', fontWeight: 700, color: '#fbbf24' }}>#{sym.rank}</td>
                        <td style={{ padding: '12px 14px', fontWeight: 800, color: '#60a5fa' }}>{sym.symbol}</td>
                        <td style={{ padding: '12px 14px', color: '#d1d5db' }}>{sym.company_name}</td>
                        <td style={{ padding: '12px 14px', color: '#9ca3af', fontSize: '12px' }}>
                          {sym.sector_name || sym.market_board}
                        </td>
                        <td style={{ padding: '12px 14px', fontWeight: 600 }}>{sym.last_price.toLocaleString('fa-IR')}</td>
                        <td
                          style={{
                            padding: '12px 14px',
                            fontWeight: 700,
                            color: sym.price_change_pct >= 0 ? '#10b981' : '#ef4444',
                          }}
                        >
                          {sym.price_change_pct > 0 ? '+' : ''}{sym.price_change_pct.toFixed(2)}%
                        </td>
                        <td style={{ padding: '12px 14px', color: '#9ca3af' }}>{formatRials(sym.value)}</td>
                        <td style={{ padding: '12px 14px', fontWeight: 700, color: '#fbbf24' }}>
                          {(sym.composite_score * 100).toFixed(1)}
                        </td>
                        <td style={{ padding: '12px 14px' }}>
                          <span
                            style={{
                              background: 'rgba(16, 185, 129, 0.2)',
                              color: '#34d399',
                              padding: '3px 8px',
                              borderRadius: '4px',
                              fontSize: '11px',
                              fontWeight: 600,
                            }}
                          >
                            ✓ روان و تراکنش‌پذیر
                          </span>
                        </td>
                        <td style={{ padding: '12px 14px', display: 'flex', gap: '6px' }}>
                          <button
                            onClick={() => runSymbolDeepIntel(sym.symbol)}
                            style={{
                              background: '#1e293b',
                              color: '#fbbf24',
                              border: '1px solid #f59e0b',
                              padding: '4px 8px',
                              borderRadius: '6px',
                              cursor: 'pointer',
                              fontSize: '11px',
                            }}
                          >
                            عمق
                          </button>
                          <button
                            onClick={() => onNavigateToSymbol && onNavigateToSymbol(sym.symbol)}
                            style={{
                              background: '#374151',
                              color: '#f3f4f6',
                              border: 'none',
                              padding: '4px 10px',
                              borderRadius: '6px',
                              cursor: 'pointer',
                              fontSize: '11px',
                            }}
                          >
                            تحلیل
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            );
          })()}
        </div>
      )}

      {/* Statutory Disclaimer Footer */}
      {result && (
        <div style={{ marginTop: '24px', padding: '14px 18px', background: 'rgba(31, 41, 55, 0.5)', borderRadius: '10px', border: '1px solid #374151', fontSize: '12px', color: '#9ca3af', lineHeight: '1.6' }}>
          <b>یادداشت حقوقی و سلب مسئولیت:</b> {result.statutory_disclaimer}
        </div>
      )}
        </>
      )}

      {/* TAB 2: SYMBOL DEEP INTEL (Psychology, Trend Forecast, Price Action) */}
      {activeSection === 'symbol_intel' && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
          <div style={{ background: '#111827', border: '1px solid #374151', borderRadius: '12px', padding: '16px', display: 'flex', gap: '12px', alignItems: 'center', flexWrap: 'wrap' }}>
            <span style={{ fontWeight: 700, color: '#fbbf24' }}>تحلیل ۳بعدی نماد در موتور طلایی:</span>
            <input
              type="text"
              value={intelSymbol}
              onChange={(e) => setIntelSymbol(e.target.value)}
              placeholder="نام نماد (مثلاً فولاد)"
              style={{ background: '#1f2937', border: '1px solid #374151', borderRadius: '8px', color: '#fff', padding: '8px 12px', width: '180px' }}
            />
            <button
              onClick={() => runSymbolDeepIntel()}
              disabled={intelLoading}
              style={{ background: '#f59e0b', color: '#111827', fontWeight: 700, border: 'none', borderRadius: '8px', padding: '8px 18px', cursor: 'pointer' }}
            >
              {intelLoading ? 'در حال تحلیل...' : '🔍 اجرای تحلیل روانشناسی، پیش‌بینی و پرایس‌اکشن'}
            </button>
          </div>

          <WarningsBanner warnings={intelWarnings} />

          {intelError && (
            <div style={{ background: 'rgba(239, 68, 68, 0.2)', border: '1px solid #ef4444', borderRadius: '8px', padding: '12px 16px', color: '#fca5a5' }}>
              {intelError}
            </div>
          )}

          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))', gap: '16px' }}>
            {psychologyData && (
              <div style={{ background: '#111827', border: '1px solid #334155', borderRadius: '12px', padding: '16px' }}>
                <h3 style={{ margin: '0 0 10px 0', color: '#fbbf24', fontSize: '16px' }}>🧠 روانشناسی معاملات (Stock Psychology)</h3>
                <div style={{ fontSize: '13px', color: '#d1d5db', display: 'flex', flexDirection: 'column', gap: '6px' }}>
                  <div>وضعیت احساسی: <b>{psychologyData.sentiment}</b></div>
                  <div>شاخص ترس و طمع: <b>{psychologyData.fear_greed_index.toFixed(1)} / 100</b></div>
                  <div>اسپرد آخرین به پایانی: <b>{psychologyData.last_vs_close_spread_pct.toFixed(2)}%</b></div>
                  <div>رفتار ۳۰ دقیقه پایانی: <b>{psychologyData.late_session_aggression}</b></div>
                  <div>امتیاز روانشناسی: <b>{(psychologyData.psychology_score * 100).toFixed(1)}</b></div>
                  {psychologyData.fake_queue_suspected && (
                    <div style={{ color: '#f87171', fontWeight: 700 }}>⚠️ احتمال اردرچینی غیرعادی</div>
                  )}
                  <ul style={{ margin: '6px 0 0 0', paddingRight: '18px', fontSize: '12px', color: '#9ca3af' }}>
                    {psychologyData.psychology_insights?.map((ins, idx) => <li key={idx}>{ins}</li>)}
                  </ul>
                </div>
              </div>
            )}

            {forecastData && (
              <div style={{ background: '#111827', border: '1px solid #334155', borderRadius: '12px', padding: '16px' }}>
                <h3 style={{ margin: '0 0 10px 0', color: '#34d399', fontSize: '16px' }}>📈 پیش‌بینی روند (Trend Forecast)</h3>
                <div style={{ fontSize: '13px', color: '#d1d5db', display: 'flex', flexDirection: 'column', gap: '6px' }}>
                  <div>جهت ۱ روزه / ۳ روزه: <b>{forecastData.forecast_1d}</b> / <b>{forecastData.forecast_3d}</b></div>
                  <div>ضریب اطمینان: <b>{forecastData.confidence_score.toFixed(0)}%</b></div>
                  <div>بازده انتظاری ۳ روزه: <b>{forecastData.expected_return_pct_3d.toFixed(2)}%</b></div>
                  <div style={{ fontSize: '12px', color: '#9ca3af', marginTop: '4px' }}>{forecastData.forecasting_summary}</div>
                  {forecastData.catalyst_drivers?.length > 0 && (
                    <div style={{ fontSize: '12px', color: '#6ee7b7', marginTop: '4px' }}>محرک‌ها: {forecastData.catalyst_drivers.join(' • ')}</div>
                  )}
                  {forecastData.risk_headwinds?.length > 0 && (
                    <div style={{ fontSize: '12px', color: '#fca5a5', marginTop: '2px' }}>ریسک‌ها: {forecastData.risk_headwinds.join(' • ')}</div>
                  )}
                </div>
              </div>
            )}

            {priceActionData && (
              <div style={{ background: '#111827', border: '1px solid #334155', borderRadius: '12px', padding: '16px' }}>
                <h3 style={{ margin: '0 0 10px 0', color: '#60a5fa', fontSize: '16px' }}>🕯️ پرایس‌اکشن و ساختار (Price Action)</h3>
                <div style={{ fontSize: '13px', color: '#d1d5db', display: 'flex', flexDirection: 'column', gap: '6px' }}>
                  <div>الگوی کندلی: <b>{priceActionData.primary_pattern}</b></div>
                  <div>ساختار بازار (SMC): <b>{priceActionData.market_structure || '-'}</b></div>
                  <div>امتیاز پرایس‌اکشن: <b>{(priceActionData.price_action_score * 100).toFixed(1)}</b></div>
                  <div>بدنه / سایه پایین / سایه بالا: <b>{(priceActionData.body_ratio_pct ?? 0).toFixed(1)}% / {(priceActionData.lower_wick_ratio_pct ?? 0).toFixed(1)}% / {(priceActionData.upper_wick_ratio_pct ?? 0).toFixed(1)}%</b></div>
                  <div>Stopping Volume: <b>{priceActionData.is_stopping_volume ? 'بله' : 'خیر'}</b> | FVG صعودی: <b>{priceActionData.has_bullish_fvg ? `بله (${(priceActionData.fvg_size_pct ?? 0).toFixed(2)}%)` : 'خیر'}</b></div>
                  <ul style={{ margin: '6px 0 0 0', paddingRight: '18px', fontSize: '12px', color: '#9ca3af' }}>
                    {priceActionData.price_action_signals?.map((sig, idx) => <li key={idx}>{sig}</li>)}
                  </ul>
                </div>
              </div>
            )}
          </div>
        </div>
      )}

      {/* TAB 3: GOLDEN BACKTEST & OPTIMIZATION LAB */}
      {activeSection === 'lab' && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: '20px' }}>
          {labError && (
            <div style={{ background: 'rgba(239, 68, 68, 0.2)', border: '1px solid #ef4444', borderRadius: '8px', padding: '12px 16px', color: '#fca5a5' }}>
              {labError}
            </div>
          )}

          {/* Backtest Panel */}
          <div style={{ background: '#111827', border: '1px solid #334155', borderRadius: '12px', padding: '18px' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: '12px', marginBottom: '12px' }}>
              <h3 style={{ margin: 0, color: '#fbbf24', fontSize: '16px' }}>⏳ بک‌تست تاریخی موتور طلایی</h3>
              <div style={{ display: 'flex', gap: '10px', flexWrap: 'wrap', alignItems: 'center', fontSize: '12px' }}>
                <label>روزهای بازنگری: <input type="number" min={1} max={30} value={btLookbackDays} onChange={(e) => setBtLookbackDays(Number(e.target.value) || 5)} style={{ background: '#1f2937', border: '1px solid #374151', borderRadius: '6px', color: '#fff', padding: '4px 8px', width: '60px' }} /></label>
                <label>افق (روز): <input type="number" min={1} max={10} value={btHorizonDays} onChange={(e) => setBtHorizonDays(Number(e.target.value) || 3)} style={{ background: '#1f2937', border: '1px solid #374151', borderRadius: '6px', color: '#fff', padding: '4px 8px', width: '60px' }} /></label>
                <label>سرمایه (میلیارد ریال): <input type="number" min={1} value={btInitialCapital / 1e9} onChange={(e) => setBtInitialCapital((Number(e.target.value) || 1) * 1e9)} style={{ background: '#1f2937', border: '1px solid #374151', borderRadius: '6px', color: '#fff', padding: '4px 8px', width: '70px' }} /></label>
                <button onClick={executeGoldenBacktest} disabled={btLoading} style={{ background: '#f59e0b', color: '#111827', fontWeight: 700, border: 'none', borderRadius: '8px', padding: '7px 14px', cursor: 'pointer' }}>
                  {btLoading ? 'در حال اجرا...' : 'اجرای بک‌تست'}
                </button>
              </div>
            </div>
            <WarningsBanner warnings={btWarnings} />
            {btSummary && (
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(160px, 1fr))', gap: '10px', marginTop: '10px', fontSize: '13px' }}>
                <div style={{ background: '#1f2937', padding: '10px', borderRadius: '8px' }}>نرخ پر شدن سفارش: <b>{btSummary.fillable_success_rate.toFixed(1)}%</b></div>
                <div style={{ background: '#1f2937', padding: '10px', borderRadius: '8px' }}>برد ۱ / ۳ / ۵ روزه: <b>{btSummary.win_rate_1d.toFixed(0)}% / {btSummary.win_rate_3d.toFixed(0)}% / {btSummary.win_rate_5d.toFixed(0)}%</b></div>
                <div style={{ background: '#1f2937', padding: '10px', borderRadius: '8px' }}>بازده خالص / شاخص: <b>{btSummary.cumulative_return_net.toFixed(2)}% / {btSummary.benchmark_return_net.toFixed(2)}%</b></div>
                <div style={{ background: '#1f2937', padding: '10px', borderRadius: '8px' }}>آلفا: <b style={{ color: '#34d399' }}>{btSummary.alpha_vs_benchmark.toFixed(2)}%</b></div>
              </div>
            )}
          </div>

          {/* 100-Window Optimization & On-Demand Dynamic Optimization */}
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(340px, 1fr))', gap: '16px' }}>
            <div style={{ background: '#111827', border: '1px solid #334155', borderRadius: '12px', padding: '18px' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '12px' }}>
                <h3 style={{ margin: 0, color: '#60a5fa', fontSize: '16px' }}>📊 بهینه‌سازی ۱۰۰ پنجره تاریخی</h3>
                <button onClick={execute100WindowOptimization} disabled={optLoading} style={{ background: '#3b82f6', color: '#fff', fontWeight: 700, border: 'none', borderRadius: '8px', padding: '7px 14px', cursor: 'pointer' }}>
                  {optLoading ? 'در حال اجرا...' : 'اجرای ۱۰۰ پنجره'}
                </button>
              </div>
              <WarningsBanner warnings={optWarnings} />
              {optReport && (
                <div style={{ fontSize: '13px', color: '#d1d5db', display: 'flex', flexDirection: 'column', gap: '8px' }}>
                  <div>تعداد پنجره‌ها: <b>{optReport.total_windows_evaluated}</b> ({optReport.total_permutations} ترکیب)</div>
                  <div>بهبود شارپ: <b>{optReport.baseline_metrics.sharpe_ratio.toFixed(2)}</b> ← <b style={{ color: '#34d399' }}>{optReport.optimal_metrics.sharpe_ratio.toFixed(2)}</b></div>
                  <div>نرخ برد بهینه: <b>{optReport.optimal_metrics.win_rate.toFixed(1)}%</b> | افت سرمایه: <b>{optReport.optimal_metrics.max_drawdown.toFixed(1)}%</b></div>
                  <button
                    onClick={() => setConfig(optReport.optimal_metrics.config)}
                    style={{ alignSelf: 'flex-start', background: '#1e293b', color: '#fbbf24', border: '1px solid #f59e0b', borderRadius: '6px', padding: '5px 10px', fontSize: '12px', cursor: 'pointer' }}
                  >
                    اعمال وزن‌های بهینه روی فرم غربالگر
                  </button>
                </div>
              )}
            </div>

            <div style={{ background: '#111827', border: '1px solid #334155', borderRadius: '12px', padding: '18px' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '12px', flexWrap: 'wrap', gap: '8px' }}>
                <h3 style={{ margin: 0, color: '#34d399', fontSize: '16px' }}>🎛️ بهینه‌سازی پویا و سفارشی</h3>
                <button onClick={executeDynamicOptimization} disabled={dynOptLoading} style={{ background: '#10b981', color: '#111827', fontWeight: 700, border: 'none', borderRadius: '8px', padding: '7px 14px', cursor: 'pointer' }}>
                  {dynOptLoading ? 'در حال اجرا...' : 'اجرای بهینه‌سازی پویا'}
                </button>
              </div>
              <div style={{ display: 'flex', gap: '10px', flexWrap: 'wrap', alignItems: 'center', fontSize: '12px', marginBottom: '10px' }}>
                <label>پنجره: <input type="number" min={10} max={200} value={dynOptWindows} onChange={(e) => setDynOptWindows(Number(e.target.value) || 50)} style={{ background: '#1f2937', border: '1px solid #374151', borderRadius: '6px', color: '#fff', padding: '4px 8px', width: '65px' }} /></label>
                <label>هدف:
                  <select value={dynOptObjective} onChange={(e) => setDynOptObjective(e.target.value as any)} style={{ background: '#1f2937', border: '1px solid #374151', borderRadius: '6px', color: '#fff', padding: '4px 8px', marginRight: '4px' }}>
                    <option value="max_sharpe">بیشینه شارپ</option>
                    <option value="max_winrate">بیشینه نرخ برد</option>
                    <option value="min_drawdown">کمینه افت سرمایه</option>
                    <option value="balanced">متوازن</option>
                  </select>
                </label>
                <label style={{ display: 'flex', alignItems: 'center', gap: '4px' }}>
                  <input type="checkbox" checked={dynOptAutoApply} onChange={(e) => setDynOptAutoApply(e.target.checked)} />
                  اعمال خودکار روی موتور سرور
                </label>
              </div>
              <WarningsBanner warnings={dynOptWarnings} />
              {dynOptResult && (
                <div style={{ fontSize: '13px', color: '#d1d5db', display: 'flex', flexDirection: 'column', gap: '6px' }}>
                  <div>{dynOptResult.improvement_summary}</div>
                  <div>شارپ بهینه: <b style={{ color: '#34d399' }}>{dynOptResult.optimal_metrics.sharpe_ratio.toFixed(2)}</b> | اعمال‌شده در سرور: <b>{dynOptResult.applied_to_engine ? 'بله' : 'خیر'}</b></div>
                  <button
                    onClick={() => setConfig(dynOptResult.optimal_metrics.config)}
                    style={{ alignSelf: 'flex-start', background: '#1e293b', color: '#fbbf24', border: '1px solid #f59e0b', borderRadius: '6px', padding: '5px 10px', fontSize: '12px', cursor: 'pointer' }}
                  >
                    بارگذاری این تنظیمات در غربالگر
                  </button>
                </div>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
