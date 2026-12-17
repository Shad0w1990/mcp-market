import React, { useState } from 'react';
import { fetchFundamentalsIPC } from '../services/wailsBridge';
import { EnvelopeWarning, FundamentalsSummary } from '../types/envelope';
import { WarningsBanner } from './WarningsBanner';

export const FundamentalsView: React.FC = () => {
  const [symbol, setSymbol] = useState('فولاد');
  const [data, setData] = useState<FundamentalsSummary | null>(null);
  const [warnings, setWarnings] = useState<EnvelopeWarning[]>([]);
  const [loading, setLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const handleLookup = async (sym: string = symbol) => {
    if (!sym.trim()) return;
    setLoading(true);
    setErrorMsg(null);
    setWarnings([]);
    try {
      const res = await fetchFundamentalsIPC(sym.trim());
      setWarnings(res.warnings || []);
      if (res.status === 'success' && res.data) {
        setData(res.data);
      } else {
        setErrorMsg(res.error?.message || 'اطلاعات بنیادی نماد یافت نشد');
        setData(null);
      }
    } catch (e) {
      setErrorMsg(String(e));
      setData(null);
    } finally {
      setLoading(false);
    }
  };

  const formatPct = (val?: number | null) => {
    if (val === null || val === undefined) return 'نامربوط (null)';
    return `${val.toFixed(2)}%`;
  };

  const formatRatio = (val?: number | null) => {
    if (val === null || val === undefined) return 'نامربوط (null)';
    return val.toFixed(2);
  };

  const formatRials = (val?: number | null) => {
    if (val === null || val === undefined) return 'null';
    return `${Math.round(val).toLocaleString()} ریال`;
  };

  return (
    <div className="card">
      <div className="card-header">
        <div>
          <h2 className="card-title">📑 تحلیل بنیادی و صورت‌های مالی کدال (Codal Fundamentals - P6)</h2>
          <p className="card-description">
            پارس قطعی ترازنامه و سود و زیان کدال، ترکیب دارایی‌ها و نسبت‌های مالی با انضباط Point-in-Time
          </p>
        </div>
      </div>

      {/* Symbol Lookup Input */}
      <div style={{ display: 'flex', gap: '0.75rem', marginBottom: '1.25rem', alignItems: 'center' }}>
        <input
          type="text"
          className="search-input"
          style={{ maxWidth: '240px' }}
          placeholder="نماد (مثلاً فولاد، شستا، کگل)..."
          value={symbol}
          onChange={(e) => setSymbol(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && handleLookup()}
        />
        <button className="btn btn-primary" onClick={() => handleLookup()} disabled={loading}>
          {loading ? 'در حال واکشی...' : '🔍 واکشی صورت‌های مالی'}
        </button>
      </div>

      {errorMsg && (
        <div style={{ padding: '0.75rem 1rem', backgroundColor: 'var(--bg-elevated)', borderRadius: '6px', color: 'var(--color-danger)' }}>
          {errorMsg}
        </div>
      )}

      <WarningsBanner warnings={warnings} />

      {data && (
        <div>
          {/* Statutory and Point-in-Time Notice */}
          <div
            style={{
              padding: '0.75rem 1rem',
              backgroundColor: 'var(--bg-elevated)',
              border: '1px solid var(--border-color)',
              borderRadius: '8px',
              marginBottom: '1.25rem',
              display: 'flex',
              flexWrap: 'wrap',
              gap: '1rem',
              justifyContent: 'space-between',
              alignItems: 'center',
            }}
          >
            <div>
              {data.is_demo_fixture && (
                <span className="badge badge-warning" style={{ marginLeft: '0.5rem' }}>DEMO_FIXTURE</span>
              )}
              <span className="badge badge-warning" style={{ marginLeft: '0.5rem' }}>UNADJUSTED_PRICE</span>
              <span style={{ fontSize: '0.85rem', color: 'var(--text-secondary)' }}>
                محاسبات P/B و نسبت‌های دفتری با قیمت تاریخی تعدیل‌نشده انجام شده‌اند.
              </span>
            </div>
            <div style={{ fontSize: '0.8rem', color: 'var(--text-secondary)' }}>
              دوره: {data.ratios.period_months} ماهه | پایان دوره: {data.ratios.period_end_date} | الگوی صنعت: {data.ratios.industry_type}
            </div>
          </div>

          {/* Asset Breakdown Section */}
          <div style={{ marginBottom: '1.5rem' }}>
            <h3 style={{ fontSize: '1.05rem', marginBottom: '0.75rem' }}>📊 ترکیب دارایی‌ها (Asset Breakdown):</h3>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(180px, 1fr))', gap: '0.75rem' }}>
              <div style={{ padding: '0.75rem', backgroundColor: 'var(--bg-elevated)', borderRadius: '6px' }}>
                <div style={{ fontSize: '0.75rem', color: 'var(--text-secondary)' }}>نقد و معادل‌های نقد</div>
                <div style={{ fontSize: '1.1rem', fontWeight: 600, color: 'var(--color-info)' }}>
                  {formatPct(data.asset_breakdown.cash_and_equivalents_pct)}
                </div>
              </div>
              <div style={{ padding: '0.75rem', backgroundColor: 'var(--bg-elevated)', borderRadius: '6px' }}>
                <div style={{ fontSize: '0.75rem', color: 'var(--text-secondary)' }}>سرمایه‌گذاری کوتاه‌مدت</div>
                <div style={{ fontSize: '1.1rem', fontWeight: 600 }}>
                  {formatPct(data.asset_breakdown.short_term_invest_pct)}
                </div>
              </div>
              <div style={{ padding: '0.75rem', backgroundColor: 'var(--bg-elevated)', borderRadius: '6px' }}>
                <div style={{ fontSize: '0.75rem', color: 'var(--text-secondary)' }}>دریافتنی‌ها (مطالبات)</div>
                <div style={{ fontSize: '1.1rem', fontWeight: 600 }}>
                  {formatPct(data.asset_breakdown.receivables_pct)}
                </div>
              </div>
              <div style={{ padding: '0.75rem', backgroundColor: 'var(--bg-elevated)', borderRadius: '6px' }}>
                <div style={{ fontSize: '0.75rem', color: 'var(--text-secondary)' }}>موجودی کالا (انبار)</div>
                <div style={{ fontSize: '1.1rem', fontWeight: 600 }}>
                  {formatPct(data.asset_breakdown.inventory_pct)}
                </div>
              </div>
              <div style={{ padding: '0.75rem', backgroundColor: 'var(--bg-elevated)', borderRadius: '6px' }}>
                <div style={{ fontSize: '0.75rem', color: 'var(--text-secondary)' }}>دارایی‌های ثابت مشهود</div>
                <div style={{ fontSize: '1.1rem', fontWeight: 600 }}>
                  {formatPct(data.asset_breakdown.fixed_assets_pct)}
                </div>
              </div>
              <div style={{ padding: '0.75rem', backgroundColor: 'var(--bg-elevated)', borderRadius: '6px' }}>
                <div style={{ fontSize: '0.75rem', color: 'var(--text-secondary)' }}>سرمایه‌گذاری بلندمدت</div>
                <div style={{ fontSize: '1.1rem', fontWeight: 600 }}>
                  {formatPct(data.asset_breakdown.long_term_invest_pct)}
                </div>
              </div>
            </div>
          </div>

          {/* Financial Ratios Grid */}
          <div>
            <h3 style={{ fontSize: '1.05rem', marginBottom: '0.75rem' }}>📐 نسبت‌های مالی و ارزیابی کیفیت:</h3>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(280px, 1fr))', gap: '1rem' }}>
              {/* Liquidity */}
              <div style={{ padding: '1rem', backgroundColor: 'var(--bg-elevated)', borderRadius: '8px' }}>
                <h4 style={{ margin: '0 0 0.5rem 0', color: 'var(--color-info)', fontSize: '0.9rem' }}>نقدینگی</h4>
                <div style={{ display: 'flex', justifyContent: 'space-between', padding: '0.25rem 0' }}>
                  <span>نسبت جاری:</span> <strong>{formatRatio(data.ratios.current_ratio)}</strong>
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', padding: '0.25rem 0' }}>
                  <span>نسبت آنی:</span> <strong>{formatRatio(data.ratios.quick_ratio)}</strong>
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', padding: '0.25rem 0' }}>
                  <span>نسبت نقد:</span> <strong>{formatRatio(data.ratios.cash_ratio)}</strong>
                </div>
              </div>

              {/* Leverage */}
              <div style={{ padding: '1rem', backgroundColor: 'var(--bg-elevated)', borderRadius: '8px' }}>
                <h4 style={{ margin: '0 0 0.5rem 0', color: 'var(--color-info)', fontSize: '0.9rem' }}>اهرم و بدهی</h4>
                <div style={{ display: 'flex', justifyContent: 'space-between', padding: '0.25rem 0' }}>
                  <span>بدهی به دارایی:</span> <strong>{formatRatio(data.ratios.debt_to_assets)}</strong>
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', padding: '0.25rem 0' }}>
                  <span>بدهی به حقوق صاحبان سهام:</span> <strong>{formatRatio(data.ratios.debt_to_equity)}</strong>
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', padding: '0.25rem 0' }}>
                  <span>پوشش هزینه مالی:</span> <strong>{formatRatio(data.ratios.interest_coverage)}</strong>
                </div>
              </div>

              {/* Profitability */}
              <div style={{ padding: '1rem', backgroundColor: 'var(--bg-elevated)', borderRadius: '8px' }}>
                <h4 style={{ margin: '0 0 0.5rem 0', color: 'var(--color-info)', fontSize: '0.9rem' }}>سودآوری سالانه</h4>
                <div style={{ display: 'flex', justifyContent: 'space-between', padding: '0.25rem 0' }}>
                  <span>بازدهی دارایی‌ها (ROA):</span> <strong>{formatPct(data.ratios.roa)}</strong>
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', padding: '0.25rem 0' }}>
                  <span>بازدهی سهامداران (ROE):</span> <strong>{formatPct(data.ratios.roe)}</strong>
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', padding: '0.25rem 0' }}>
                  <span>حاشیه سود خالص:</span> <strong>{formatPct(data.ratios.net_margin)}</strong>
                </div>
              </div>

              {/* Valuation & Quality */}
              <div style={{ padding: '1rem', backgroundColor: 'var(--bg-elevated)', borderRadius: '8px' }}>
                <h4 style={{ margin: '0 0 0.5rem 0', color: 'var(--color-info)', fontSize: '0.9rem' }}>ارزش‌گذاری و کیفیت</h4>
                <div style={{ display: 'flex', justifyContent: 'space-between', padding: '0.25rem 0' }}>
                  <span>ارزش دفتری هر سهم:</span> <strong>{formatRials(data.ratios.book_value_per_share)}</strong>
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', padding: '0.25rem 0' }}>
                  <span>سود هر سهم سالانه:</span> <strong>{formatRials(data.ratios.eps)}</strong>
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', padding: '0.25rem 0' }}>
                  <span>نسبت قیمت به دفتری (P/B):</span> <strong>{formatRatio(data.ratios.price_to_book)}</strong>
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', padding: '0.25rem 0' }}>
                  <span>کیفیت نقد به سود (CFO/NI):</span> <strong>{formatRatio(data.ratios.cash_to_net_income)}</strong>
                </div>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
