import React, { useEffect, useState } from 'react';
import { fetchTechnicalAnalysisIPC } from '../services/wailsBridge';
import { IndicatorConfig, TechnicalAnalysisResult } from '../types/envelope';

interface TechnicalAnalysisViewProps {
  initialSymbol?: string;
  onNavigateToSymbol?: (symbol: string) => void;
}

export const TechnicalAnalysisView: React.FC<TechnicalAnalysisViewProps> = ({
  initialSymbol = 'فولاد',
  onNavigateToSymbol,
}) => {
  const [symbol, setSymbol] = useState<string>(initialSymbol);
  const [symbolInput, setSymbolInput] = useState<string>(initialSymbol);
  const [loading, setLoading] = useState<boolean>(false);
  const [data, setData] = useState<TechnicalAnalysisResult | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [showConfig, setShowConfig] = useState<boolean>(false);

  // Indicator Configuration
  const [config, setConfig] = useState<IndicatorConfig>({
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
  });

  const loadAnalysis = async (sym: string, cfg: IndicatorConfig = config) => {
    const trimmed = sym.trim();
    if (!trimmed) return;
    setLoading(true);
    setErrorMsg(null);
    try {
      const res = await fetchTechnicalAnalysisIPC(trimmed, cfg);
      if (res.status === 'success' && res.data) {
        setData(res.data);
        setSymbol(res.data.symbol || trimmed);
        setSymbolInput(res.data.symbol || trimmed);
      } else {
        setErrorMsg(res.error?.message || `محاسبه اندیکاتورها برای نماد «${trimmed}» ناموفق بود`);
        setData(null);
      }
    } catch (e) {
      setErrorMsg(String(e));
      setData(null);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadAnalysis(initialSymbol, config);
  }, [initialSymbol]);

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault();
    if (symbolInput.trim()) {
      loadAnalysis(symbolInput.trim(), config);
    }
  };

  const handleApplyConfig = (e: React.FormEvent) => {
    e.preventDefault();
    loadAnalysis(symbol, config);
    setShowConfig(false);
  };

  // Formatters
  const formatVal = (val?: number | null, decimals: number = 2) => {
    if (val === null || val === undefined) return <span style={{ color: 'var(--text-muted)' }}>— (null)</span>;
    return val.toLocaleString(undefined, { minimumFractionDigits: decimals, maximumFractionDigits: decimals });
  };

  const formatPrice = (val?: number | null) => {
    if (val === null || val === undefined) return <span style={{ color: 'var(--text-muted)' }}>— (null)</span>;
    return `${Math.round(val).toLocaleString()} ریال`;
  };

  const formatPct = (val?: number | null) => {
    if (val === null || val === undefined) return <span style={{ color: 'var(--text-muted)' }}>—</span>;
    const sign = val > 0 ? '+' : '';
    const color = val > 0 ? '#4ade80' : val < 0 ? '#f87171' : 'var(--text-secondary)';
    return <span style={{ color, direction: 'ltr', display: 'inline-block', fontWeight: 600 }}>{sign}{val.toFixed(2)}%</span>;
  };

  const latest = data?.latest;

  return (
    <div className="card">
      {/* Header and Controls */}
      <div className="card-header" style={{ flexWrap: 'wrap', gap: '0.75rem' }}>
        <div>
          <h2 className="card-title">📈 پنل تحلیل تکنیکال قطعی (Technical Analysis - Phase 7 Stage 5)</h2>
          <p className="card-description">
            محاسبه ریاضی SMA, EMA, RSI, MACD, Bollinger Bands و ATR در موتور قطعی Go بدون نشت آینده و با مدیریت صریح null در دوره گرم‌شدن
          </p>
        </div>

        {/* Search & Config Toggle */}
        <div style={{ display: 'flex', gap: '0.5rem', alignItems: 'center' }}>
          <form onSubmit={handleSearch} style={{ display: 'flex', gap: '0.5rem', alignItems: 'center' }}>
            <input
              type="text"
              className="input-field"
              placeholder="نماد (فولاد، خودرو)..."
              value={symbolInput}
              onChange={(e) => setSymbolInput(e.target.value)}
              style={{ width: '150px', padding: '6px 10px', fontSize: '13px' }}
            />
            <button type="submit" className="btn btn-primary" style={{ padding: '6px 12px', fontSize: '13px' }} disabled={loading}>
              {loading ? 'در حال محاسبه...' : 'محاسبه'}
            </button>
          </form>

          <button
            className={`btn ${showConfig ? 'btn-primary' : 'btn-secondary'}`}
            style={{ padding: '6px 12px', fontSize: '13px' }}
            onClick={() => setShowConfig(!showConfig)}
          >
            ⚙️ تنظیم پارامترها
          </button>

          {onNavigateToSymbol && (
            <button
              className="btn btn-secondary"
              style={{ padding: '6px 12px', fontSize: '13px' }}
              onClick={() => onNavigateToSymbol(symbol)}
              title="مشاهده شناسنامه و تابلوی نماد"
            >
              🔍 تابلوی نماد
            </button>
          )}
        </div>
      </div>

      {/* Quick symbol chips */}
      <div style={{ display: 'flex', gap: '0.5rem', marginBottom: '1rem', flexWrap: 'wrap' }}>
        <span style={{ fontSize: '12px', color: 'var(--text-muted)' }}>نمادهای منتخب:</span>
        {['فولاد', 'فملی', 'شستا', 'خودرو', 'شپنا', 'وبملت', 'خساپا'].map((s) => (
          <button
            key={s}
            className="btn btn-secondary"
            style={{ padding: '2px 8px', fontSize: '11px', borderRadius: '4px' }}
            onClick={() => {
              setSymbolInput(s);
              loadAnalysis(s, config);
            }}
          >
            {s}
          </button>
        ))}
      </div>

      {/* Collapsible Parameter Config Form */}
      {showConfig && (
        <form
          onSubmit={handleApplyConfig}
          style={{
            backgroundColor: 'var(--bg-secondary)',
            border: '1px solid var(--border-color)',
            borderRadius: '8px',
            padding: '16px',
            marginBottom: '1.25rem',
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))',
            gap: '12px',
          }}
        >
          <div>
            <label style={{ fontSize: '12px', color: 'var(--text-secondary)', display: 'block', marginBottom: '4px' }}>
              دوره RSI:
            </label>
            <input
              type="number"
              className="input-field"
              value={config.rsi_period || 14}
              onChange={(e) => setConfig({ ...config, rsi_period: parseInt(e.target.value) || 14 })}
              style={{ width: '100%', padding: '6px 10px', fontSize: '13px' }}
              min={2}
              max={100}
            />
          </div>

          <div>
            <label style={{ fontSize: '12px', color: 'var(--text-secondary)', display: 'block', marginBottom: '4px' }}>
              MACD Fast / Slow / Signal:
            </label>
            <div style={{ display: 'flex', gap: '4px' }}>
              <input
                type="number"
                className="input-field"
                value={config.macd_fast || 12}
                onChange={(e) => setConfig({ ...config, macd_fast: parseInt(e.target.value) || 12 })}
                style={{ width: '33%', padding: '6px 6px', fontSize: '12px' }}
              />
              <input
                type="number"
                className="input-field"
                value={config.macd_slow || 26}
                onChange={(e) => setConfig({ ...config, macd_slow: parseInt(e.target.value) || 26 })}
                style={{ width: '33%', padding: '6px 6px', fontSize: '12px' }}
              />
              <input
                type="number"
                className="input-field"
                value={config.macd_signal || 9}
                onChange={(e) => setConfig({ ...config, macd_signal: parseInt(e.target.value) || 9 })}
                style={{ width: '33%', padding: '6px 6px', fontSize: '12px' }}
              />
            </div>
          </div>

          <div>
            <label style={{ fontSize: '12px', color: 'var(--text-secondary)', display: 'block', marginBottom: '4px' }}>
              دوره و ضریب بولینگر (BB):
            </label>
            <div style={{ display: 'flex', gap: '6px' }}>
              <input
                type="number"
                className="input-field"
                value={config.bb_period || 20}
                onChange={(e) => setConfig({ ...config, bb_period: parseInt(e.target.value) || 20 })}
                style={{ width: '50%', padding: '6px 8px', fontSize: '12px' }}
              />
              <input
                type="number"
                step="0.1"
                className="input-field"
                value={config.bb_std_dev_mult || 2.0}
                onChange={(e) => setConfig({ ...config, bb_std_dev_mult: parseFloat(e.target.value) || 2.0 })}
                style={{ width: '50%', padding: '6px 8px', fontSize: '12px' }}
              />
            </div>
          </div>

          <div>
            <label style={{ fontSize: '12px', color: 'var(--text-secondary)', display: 'block', marginBottom: '4px' }}>
              دوره ATR / حجم:
            </label>
            <div style={{ display: 'flex', gap: '6px' }}>
              <input
                type="number"
                className="input-field"
                value={config.atr_period || 14}
                onChange={(e) => setConfig({ ...config, atr_period: parseInt(e.target.value) || 14 })}
                style={{ width: '50%', padding: '6px 8px', fontSize: '12px' }}
              />
              <input
                type="number"
                className="input-field"
                value={config.volume_sma_period || 20}
                onChange={(e) => setConfig({ ...config, volume_sma_period: parseInt(e.target.value) || 20 })}
                style={{ width: '50%', padding: '6px 8px', fontSize: '12px' }}
              />
            </div>
          </div>

          <div>
            <label style={{ fontSize: '12px', color: 'var(--text-secondary)', display: 'block', marginBottom: '4px' }}>
              مبنای قیمت:
            </label>
            <select
              className="input-field"
              value={config.price_source || 'closing'}
              onChange={(e) => setConfig({ ...config, price_source: e.target.value as 'closing' | 'last_trade' })}
              style={{ width: '100%', padding: '6px 8px', fontSize: '13px' }}
            >
              <option value="closing">قیمت پایانی (Closing)</option>
              <option value="last_trade">آخرین معامله (Last Trade)</option>
            </select>
          </div>

          <div style={{ display: 'flex', alignItems: 'flex-end' }}>
            <button type="submit" className="btn btn-primary" style={{ width: '100%', padding: '8px 14px', fontSize: '13px' }}>
              اعمال تنظیمات و محاسبه مجدد
            </button>
          </div>
        </form>
      )}

      {/* Statutory Disclaimer & Warnings */}
      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          flexWrap: 'wrap',
          gap: '0.5rem',
          padding: '8px 12px',
          borderRadius: '6px',
          backgroundColor: 'var(--bg-secondary)',
          border: '1px solid var(--border-color)',
          fontSize: '12px',
          marginBottom: '1.25rem',
        }}
      >
        <div>
          <span className="badge badge-outline" style={{ marginLeft: '8px' }}>
            UNADJUSTED_PRICE
          </span>
          محاسبات تکنیکال صرفاً آماری و بدون تعدیل شرکتی هستند و سیگنال معاملاتی یا هدف قیمتی به شمار نمی‌روند.
        </div>
        <div style={{ color: 'var(--text-muted)' }}>
          تعداد کندل‌های مبنای تحلیل: <strong>{data?.candle_count || 0} کندل روزانه</strong>
        </div>
      </div>

      {/* Warmup Notes Banner */}
      {data?.warmup_notes && data.warmup_notes.length > 0 && (
        <div
          style={{
            padding: '10px 14px',
            borderRadius: '6px',
            backgroundColor: 'rgba(56, 189, 248, 0.1)',
            border: '1px solid rgba(56, 189, 248, 0.25)',
            color: '#7dd3fc',
            marginBottom: '1.25rem',
            fontSize: '13px',
          }}
        >
          <strong>ℹ️ یادداشت‌های دوره گرم‌شدن (Warm-up):</strong>
          <ul style={{ marginRight: '1.25rem', marginTop: '4px' }}>
            {data.warmup_notes.map((note, idx) => (
              <li key={idx}>{note}</li>
            ))}
          </ul>
        </div>
      )}

      {/* Error Banner */}
      {errorMsg && (
        <div
          style={{
            padding: '10px 14px',
            borderRadius: '6px',
            backgroundColor: 'rgba(239, 68, 68, 0.15)',
            border: '1px solid rgba(239, 68, 68, 0.3)',
            color: '#f87171',
            marginBottom: '1rem',
            fontSize: '13px',
          }}
        >
          ⚠️ {errorMsg}
        </div>
      )}

      {/* Loading Spinner */}
      {loading && (
        <div className="loading-state">
          <div className="spinner"></div>
          <span>در حال اجرای موتور قطعی تحلیل تکنیکال برای نماد {symbol}...</span>
        </div>
      )}

      {/* Main Content Dashboard */}
      {!loading && data && latest && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: '1.25rem' }}>
          {/* Section 1: Latest Summary Indicator Cards */}
          <div className="grid grid-4">
            {/* RSI Card */}
            <div className="metric-box">
              <div className="metric-label">شاخص قدرت نسبی (RSI {config.rsi_period})</div>
              <div className="metric-value" style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                <span>{formatVal(latest.rsi, 2)}</span>
                {latest.rsi !== null && latest.rsi !== undefined && (
                  <span
                    className="status-pill"
                    style={{
                      fontSize: '11px',
                      backgroundColor:
                        latest.rsi > 70
                          ? 'rgba(245, 158, 11, 0.2)'
                          : latest.rsi < 30
                          ? 'rgba(56, 189, 248, 0.2)'
                          : 'rgba(255, 255, 255, 0.05)',
                      color:
                        latest.rsi > 70
                          ? '#f59e0b'
                          : latest.rsi < 30
                          ? '#38bdf8'
                          : 'var(--text-secondary)',
                    }}
                  >
                    {latest.rsi > 70 ? 'اشباع خرید (>70)' : latest.rsi < 30 ? 'اشباع فروش (<30)' : 'محدوده خنثی'}
                  </span>
                )}
              </div>
            </div>

            {/* MACD Card */}
            <div className="metric-box">
              <div className="metric-label">مکدی (MACD {config.macd_fast},{config.macd_slow},{config.macd_signal})</div>
              <div className="metric-value" style={{ fontSize: '15px' }}>
                خط: {formatVal(latest.macd?.macd, 1)} | سیگنال: {formatVal(latest.macd?.signal, 1)}
              </div>
              <div style={{ fontSize: '12px', marginTop: '4px' }}>
                هیستوگرام: {formatPct(latest.macd?.histogram)}
              </div>
            </div>

            {/* Bollinger Bands Card */}
            <div className="metric-box">
              <div className="metric-label">باندهای بولینگر (BB {config.bb_period}, {config.bb_std_dev_mult})</div>
              <div className="metric-value" style={{ fontSize: '14px' }}>
                بالا: {formatPrice(latest.bollinger_bands?.upper)}
              </div>
              <div style={{ fontSize: '12px', color: 'var(--text-secondary)', marginTop: '2px' }}>
                میانه: {formatPrice(latest.bollinger_bands?.middle)} | پایین: {formatPrice(latest.bollinger_bands?.lower)}
              </div>
              <div style={{ fontSize: '11px', color: 'var(--text-muted)', marginTop: '2px' }}>
                پهنای باند: {formatVal(latest.bollinger_bands?.bandwidth, 2)}% | موقعیت %B: {formatVal(latest.bollinger_bands?.percent_b, 2)}
              </div>
            </div>

            {/* ATR Card */}
            <div className="metric-box">
              <div className="metric-label">میانگین دامنه نوسان واقعی (ATR {config.atr_period})</div>
              <div className="metric-value">{formatPrice(latest.atr)}</div>
              <div style={{ fontSize: '12px', color: 'var(--text-secondary)', marginTop: '4px' }}>
                آخرین قیمت: {formatPrice(latest.close)} ({formatPct(latest.price_change_percent)})
              </div>
            </div>
          </div>

          {/* Section 2: Moving Averages and Volume Analysis */}
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))', gap: '1.25rem' }}>
            {/* Moving Averages Card */}
            <div
              style={{
                backgroundColor: 'var(--bg-secondary)',
                border: '1px solid var(--border-color)',
                borderRadius: '8px',
                padding: '16px',
              }}
            >
              <h3 style={{ fontSize: '15px', fontWeight: 700, marginBottom: '12px' }}>
                📐 میانگین‌های متحرک ساده و نمایی (SMA & EMA)
              </h3>
              <table style={{ width: '100%', fontSize: '13px', borderCollapse: 'collapse', textAlign: 'right' }}>
                <thead>
                  <tr style={{ color: 'var(--text-muted)', borderBottom: '1px solid var(--border-color)' }}>
                    <th style={{ padding: '6px' }}>اندیکاتور</th>
                    <th style={{ padding: '6px' }}>مقدار ریالی</th>
                    <th style={{ padding: '6px' }}>فاصله تا قیمت پایانی</th>
                    <th style={{ padding: '6px' }}>وضعیت</th>
                  </tr>
                </thead>
                <tbody>
                  {Object.entries(latest.sma).map(([k, v]) => {
                    const diffPct = v && latest.close ? ((latest.close - v) / v) * 100 : null;
                    return (
                      <tr key={k} style={{ borderBottom: '1px solid rgba(255,255,255,0.05)' }}>
                        <td style={{ padding: '8px 6px', fontWeight: 600 }}>{k.toUpperCase()}</td>
                        <td style={{ padding: '8px 6px' }}>{formatPrice(v)}</td>
                        <td style={{ padding: '8px 6px' }}>{formatPct(diffPct)}</td>
                        <td style={{ padding: '8px 6px' }}>
                          {v === null ? (
                            <span className="badge badge-outline">Warm-up (null)</span>
                          ) : diffPct && diffPct > 0 ? (
                            <span style={{ color: '#4ade80', fontSize: '12px' }}>بالاتر از میانگین</span>
                          ) : (
                            <span style={{ color: '#f87171', fontSize: '12px' }}>پایین‌تر از میانگین</span>
                          )}
                        </td>
                      </tr>
                    );
                  })}
                  {Object.entries(latest.ema).map(([k, v]) => {
                    const diffPct = v && latest.close ? ((latest.close - v) / v) * 100 : null;
                    return (
                      <tr key={k} style={{ borderBottom: '1px solid rgba(255,255,255,0.05)' }}>
                        <td style={{ padding: '8px 6px', fontWeight: 600 }}>{k.toUpperCase()}</td>
                        <td style={{ padding: '8px 6px' }}>{formatPrice(v)}</td>
                        <td style={{ padding: '8px 6px' }}>{formatPct(diffPct)}</td>
                        <td style={{ padding: '8px 6px' }}>
                          {v === null ? (
                            <span className="badge badge-outline">Warm-up (null)</span>
                          ) : diffPct && diffPct > 0 ? (
                            <span style={{ color: '#4ade80', fontSize: '12px' }}>بالاتر از میانگین</span>
                          ) : (
                            <span style={{ color: '#f87171', fontSize: '12px' }}>پایین‌تر از میانگین</span>
                          )}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>

            {/* Volume Analysis Card */}
            <div
              style={{
                backgroundColor: 'var(--bg-secondary)',
                border: '1px solid var(--border-color)',
                borderRadius: '8px',
                padding: '16px',
              }}
            >
              <h3 style={{ fontSize: '15px', fontWeight: 700, marginBottom: '12px' }}>
                📊 تحلیل حجم معاملات نسبت به میانگین (Volume Analysis)
              </h3>
              <div style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
                <div className="metric-box">
                  <div className="metric-label">حجم آخرین روز معاملاتی</div>
                  <div className="metric-value">
                    {latest.volume?.current_volume.toLocaleString() || '-'}{' '}
                    <span style={{ fontSize: '12px', fontWeight: 400, color: 'var(--text-muted)' }}>برگ سهم</span>
                  </div>
                </div>

                <div className="metric-box">
                  <div className="metric-label">میانگین حجم معاملات ({config.volume_sma_period} روزه)</div>
                  <div className="metric-value">
                    {latest.volume?.average_volume ? Math.round(latest.volume.average_volume).toLocaleString() : '-'}{' '}
                    <span style={{ fontSize: '12px', fontWeight: 400, color: 'var(--text-muted)' }}>برگ سهم</span>
                  </div>
                </div>

                <div className="metric-box">
                  <div className="metric-label">ضریب حجم نسبت به میانگین (Volume Ratio)</div>
                  <div className="metric-value">
                    {latest.volume?.volume_ratio ? (
                      <span
                        style={{
                          color:
                            latest.volume.volume_ratio > 1.5
                              ? '#4ade80'
                              : latest.volume.volume_ratio < 0.6
                              ? '#f87171'
                              : 'inherit',
                        }}
                      >
                        {latest.volume.volume_ratio.toFixed(2)}x
                      </span>
                    ) : (
                      '-'
                    )}
                  </div>
                </div>
              </div>
            </div>
          </div>

          {/* Section 3: Recent Series Indicator Table */}
          <div
            style={{
              backgroundColor: 'var(--bg-secondary)',
              border: '1px solid var(--border-color)',
              borderRadius: '8px',
              padding: '16px',
            }}
          >
            <h3 style={{ fontSize: '15px', fontWeight: 700, marginBottom: '12px' }}>
              📅 تاریخچه محاسبات اندیکاتورها (Recent Series - {data.recent_series.length} روز اخیر)
            </h3>
            <div className="table-responsive">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>تاریخ شمسی</th>
                    <th>قیمت پایانی</th>
                    <th>تغییر (%)</th>
                    <th>RSI ({config.rsi_period})</th>
                    <th>MACD</th>
                    <th>سیگنال</th>
                    <th>هیستوگرام</th>
                    <th>بولینگر میانه</th>
                    <th>پهنای باند (%)</th>
                    <th>ATR</th>
                  </tr>
                </thead>
                <tbody>
                  {data.recent_series.map((row, idx) => (
                    <tr key={idx}>
                      <td style={{ fontWeight: 600 }}>{row.date_shamsi}</td>
                      <td style={{ fontWeight: 600 }}>{formatPrice(row.close)}</td>
                      <td>{formatPct(row.price_change_percent)}</td>
                      <td>{formatVal(row.rsi, 2)}</td>
                      <td>{formatVal(row.macd?.macd, 1)}</td>
                      <td>{formatVal(row.macd?.signal, 1)}</td>
                      <td>{formatPct(row.macd?.histogram)}</td>
                      <td>{formatPrice(row.bollinger_bands?.middle)}</td>
                      <td>{formatVal(row.bollinger_bands?.bandwidth, 2)}%</td>
                      <td>{formatPrice(row.atr)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
