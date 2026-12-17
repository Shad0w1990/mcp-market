import React, { useEffect, useState } from 'react';
import { fetchSymbolDetailsIPC } from '../services/wailsBridge';
import { SymbolDetailsData } from '../types/envelope';

interface SymbolDetailViewProps {
  initialSymbol?: string;
  onBack?: () => void;
  onNavigateToTechnical?: (symbol: string) => void;
  onNavigateToCodal?: (symbol: string) => void;
}

export const SymbolDetailView: React.FC<SymbolDetailViewProps> = ({
  initialSymbol = 'فولاد',
  onBack,
  onNavigateToTechnical,
  onNavigateToCodal,
}) => {
  const [symbol, setSymbol] = useState<string>(initialSymbol);
  const [queryInput, setQueryInput] = useState<string>(initialSymbol);
  const [data, setData] = useState<SymbolDetailsData | null>(null);
  const [loading, setLoading] = useState<boolean>(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const loadSymbolData = async (sym: string) => {
    const trimmed = sym.trim();
    if (!trimmed) return;
    setLoading(true);
    setErrorMsg(null);
    try {
      const res = await fetchSymbolDetailsIPC(trimmed);
      if (res.status === 'success' && res.data) {
        setData(res.data);
        setSymbol(res.data.symbol || trimmed);
        setQueryInput(res.data.symbol || trimmed);
      } else {
        setErrorMsg(res.error?.message || `اطلاعات نماد «${trimmed}» یافت نشد`);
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
    loadSymbolData(initialSymbol);
  }, [initialSymbol]);

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault();
    if (queryInput.trim()) {
      loadSymbolData(queryInput.trim());
    }
  };

  // Helper formatters
  const formatPrice = (val?: number | null) => {
    if (val === null || val === undefined) return '-';
    return val.toLocaleString();
  };

  const formatPct = (val?: number | null) => {
    if (val === null || val === undefined) return '-';
    const sign = val > 0 ? '+' : '';
    const color = val > 0 ? '#4ade80' : val < 0 ? '#f87171' : 'var(--text-secondary)';
    return <span style={{ color, direction: 'ltr', display: 'inline-block', fontWeight: 600 }}>{sign}{val.toFixed(2)}%</span>;
  };

  const formatValue = (val?: number | null) => {
    if (val === null || val === undefined) return '-';
    if (val >= 1e12) return `${(val / 1e12).toFixed(2)} همت`;
    if (val >= 1e9) return `${(val / 1e9).toFixed(1)} م.تومان`;
    return val.toLocaleString();
  };

  const info = data?.info;
  const price = data?.price;
  const orderBook = data?.order_book;
  const clientType = data?.client_type;
  const history = data?.history || [];

  // Max volume in orderbook for bar scaling
  const maxBidVol = orderBook?.bids ? Math.max(...orderBook.bids.map((b) => b.volume), 1) : 1;
  const maxAskVol = orderBook?.asks ? Math.max(...orderBook.asks.map((a) => a.volume), 1) : 1;
  const maxBookVol = Math.max(maxBidVol, maxAskVol);

  return (
    <div className="card">
      {/* Top Header & Search Control */}
      <div className="card-header" style={{ flexWrap: 'wrap', gap: '0.75rem' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem' }}>
          {onBack && (
            <button className="btn btn-secondary" onClick={onBack} style={{ padding: '6px 12px', fontSize: '13px' }}>
              ⬅️ بازگشت
            </button>
          )}
          <div>
            <h2 className="card-title">🔍 صفحه اختصاصی نماد و تابلوی معاملات (Symbol Details - Phase 7 Stage 4)</h2>
            <p className="card-description">
              شناسنامه شرکت، مظنه‌های عمق ۵ تایی بازار، آمار سهامداران حقیقی/حقوقی و تاریخچه معاملات روزانه
            </p>
          </div>
        </div>

        {/* Symbol Quick Switcher */}
        <form onSubmit={handleSearch} style={{ display: 'flex', gap: '0.5rem', alignItems: 'center' }}>
          <input
            type="text"
            className="input-field"
            placeholder="جستجوی نماد (فولاد، فملی، خودرو)..."
            value={queryInput}
            onChange={(e) => setQueryInput(e.target.value)}
            style={{ width: '180px', padding: '6px 10px', fontSize: '13px' }}
          />
          <button type="submit" className="btn btn-primary" style={{ padding: '6px 12px', fontSize: '13px' }} disabled={loading}>
            {loading ? 'در حال دریافت...' : 'نمایش'}
          </button>
          {onNavigateToTechnical && (
            <button
              type="button"
              className="btn btn-secondary"
              style={{ padding: '6px 12px', fontSize: '13px' }}
              onClick={() => onNavigateToTechnical(symbol)}
              title="مشاهده تحلیل تکنیکال این نماد"
            >
              📈 تحلیل تکنیکال
            </button>
          )}
          {onNavigateToCodal && (
            <button
              type="button"
              className="btn btn-secondary"
              style={{ padding: '6px 12px', fontSize: '13px' }}
              onClick={() => onNavigateToCodal(symbol)}
              title="مشاهده اطلاعیه‌های رسمی کدال این نماد"
            >
              📑 اطلاعیه‌های کدال
            </button>
          )}
        </form>
      </div>

      {/* Quick symbol tags */}
      <div style={{ display: 'flex', gap: '0.5rem', marginBottom: '1rem', flexWrap: 'wrap' }}>
        <span style={{ fontSize: '12px', color: 'var(--text-muted)' }}>نمادهای پربازدید:</span>
        {['فولاد', 'فملی', 'شستا', 'خودرو', 'شپنا', 'وبملت'].map((s) => (
          <button
            key={s}
            className="btn btn-secondary"
            style={{ padding: '2px 8px', fontSize: '11px', borderRadius: '4px' }}
            onClick={() => loadSymbolData(s)}
          >
            {s}
          </button>
        ))}
      </div>

      {/* Disclaimer and UNADJUSTED_PRICE alert */}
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
          کلیه قیمت‌ها، دامنه‌ها و نمودارهای تاریخی بدون اعمال تعدیلات شرکتی (افزایش سرمایه/تقسیم سود) هستند.
        </div>
        <div style={{ color: 'var(--text-muted)' }}>
          🎨 رنگ سبز/قرمز فقط نشان‌دهنده جهت ریاضی تغییر قیمت است.
        </div>
      </div>

      {/* Error state */}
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

      {/* Loading state */}
      {loading && (
        <div className="loading-state">
          <div className="spinner"></div>
          <span>در حال دریافت اطلاعات نماد {symbol} از TSETMC...</span>
        </div>
      )}

      {!loading && data && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: '1.25rem' }}>
          {/* Section 1: Instrument Identity Header */}
          <div
            style={{
              padding: '14px 18px',
              backgroundColor: 'var(--bg-secondary)',
              border: '1px solid var(--border-color)',
              borderRadius: '8px',
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              flexWrap: 'wrap',
              gap: '1rem',
            }}
          >
            <div>
              <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
                <h1 style={{ fontSize: '24px', fontWeight: 800, color: 'var(--accent-blue)' }}>
                  {info?.identity.symbol || symbol}
                </h1>
                <span style={{ fontSize: '16px', color: 'var(--text-secondary)' }}>
                  {info?.identity.company_name || '-'}
                </span>
                <span className={`status-pill ${price?.symbol_state === 'مجاز' ? 'active' : 'halted'}`}>
                  {price?.symbol_state || 'نامشخص'}
                </span>
              </div>
              <div style={{ display: 'flex', gap: '14px', marginTop: '6px', fontSize: '12px', color: 'var(--text-muted)' }}>
                <span>شناسه TSETMC: <code className="monospace-cell">{data.ins_code}</code></span>
                {info?.identity.isin && <span>ISIN: <code className="monospace-cell">{info.identity.isin}</code></span>}
                {info?.identity.sector_name && <span>صنعت: <strong>{info.identity.sector_name}</strong></span>}
                {info?.identity.market_board && <span>تابلو: {info.identity.market_board}</span>}
              </div>
            </div>

            {/* Price headline */}
            <div style={{ textAlign: 'left', direction: 'ltr' }}>
              <div style={{ fontSize: '24px', fontWeight: 800, color: 'var(--text-primary)' }}>
                {formatPrice(price?.last_trade_price)} <span style={{ fontSize: '13px', fontWeight: 400, color: 'var(--text-muted)' }}>ریال</span>
              </div>
              <div style={{ display: 'flex', gap: '10px', alignItems: 'center', fontSize: '13px' }}>
                <span>آخرین: {formatPct(price?.price_change_percent)}</span>
                <span style={{ color: 'var(--text-muted)' }}>|</span>
                <span>پایانی: {formatPrice(price?.closing_price)} ({formatPct(price?.closing_price_change_percent)})</span>
              </div>
            </div>
          </div>

          {/* Section 2: Trading Parameters & Valuation Grid */}
          <div className="grid grid-4">
            <div className="metric-box">
              <div className="metric-label">دامنه نوسان روز (کمترین - بیشترین)</div>
              <div className="metric-value" style={{ fontSize: '14px' }}>
                {formatPrice(price?.day_min_price)} - {formatPrice(price?.day_max_price)}
              </div>
            </div>
            <div className="metric-box">
              <div className="metric-label">دامنه مجاز روز (سقف - کف)</div>
              <div className="metric-value" style={{ fontSize: '14px' }}>
                {formatPrice(info?.market_parameters.permitted_min_price)} - {formatPrice(info?.market_parameters.permitted_max_price)}
              </div>
            </div>
            <div className="metric-box">
              <div className="metric-label">حجم معاملات</div>
              <div className="metric-value" style={{ fontSize: '16px' }}>
                {price?.trade_volume ? price.trade_volume.toLocaleString() : '-'}
              </div>
            </div>
            <div className="metric-box">
              <div className="metric-label">ارزش معاملات</div>
              <div className="metric-value" style={{ fontSize: '16px' }}>
                {formatValue(price?.trade_value)}
              </div>
            </div>

            <div className="metric-box">
              <div className="metric-label">قیمت دیروز / اولین قیمت</div>
              <div className="metric-value" style={{ fontSize: '14px' }}>
                {formatPrice(price?.yesterday_price)} / {formatPrice(price?.first_price)}
              </div>
            </div>
            <div className="metric-box">
              <div className="metric-label">حجم مبنا / تعداد کل سهام</div>
              <div className="metric-value" style={{ fontSize: '14px' }}>
                {info?.market_parameters.base_volume?.toLocaleString() || '-'} / {info?.market_parameters.total_shares ? (info.market_parameters.total_shares / 1e9).toFixed(1) + ' میلیارد' : '-'}
              </div>
            </div>
            <div className="metric-box">
              <div className="metric-label">EPS / نسبت P/E گروه</div>
              <div className="metric-value" style={{ fontSize: '14px' }}>
                {info?.fundamental_indicators?.eps ? info.fundamental_indicators.eps.toLocaleString() : '-'} / {info?.fundamental_indicators?.sector_pe ? info.fundamental_indicators.sector_pe.toFixed(2) : '-'}
              </div>
            </div>
            <div className="metric-box">
              <div className="metric-label">بازه ۵۲ هفته (کمترین - بیشترین)</div>
              <div className="metric-value" style={{ fontSize: '14px' }}>
                {formatPrice(info?.price_limits_history?.year_min_price)} - {formatPrice(info?.price_limits_history?.year_max_price)}
              </div>
            </div>
          </div>

          {/* Section 3: Side-by-Side 5-Level Order Book and Money Flow */}
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(360px, 1fr))', gap: '1.25rem' }}>
            {/* 5-Depth Order Book */}
            <div
              style={{
                backgroundColor: 'var(--bg-secondary)',
                border: '1px solid var(--border-color)',
                borderRadius: '8px',
                padding: '16px',
              }}
            >
              <h3 style={{ fontSize: '15px', fontWeight: 700, marginBottom: '12px' }}>
                📊 عمق مظنه‌های بازار (Order Book - ۵ سطح)
              </h3>
              {orderBook && orderBook.bids && orderBook.bids.length > 0 ? (
                <table style={{ width: '100%', fontSize: '12px', borderCollapse: 'collapse', textAlign: 'center' }}>
                  <thead>
                    <tr style={{ color: 'var(--text-muted)', borderBottom: '1px solid var(--border-color)' }}>
                      <th style={{ padding: '6px' }}>تعداد</th>
                      <th style={{ padding: '6px' }}>حجم تقاضا</th>
                      <th style={{ padding: '6px', color: '#4ade80' }}>خرید</th>
                      <th style={{ padding: '6px', color: '#f87171' }}>فروش</th>
                      <th style={{ padding: '6px' }}>حجم عرضه</th>
                      <th style={{ padding: '6px' }}>تعداد</th>
                    </tr>
                  </thead>
                  <tbody>
                    {[0, 1, 2, 3, 4].map((i) => {
                      const bid = orderBook.bids[i];
                      const ask = orderBook.asks ? orderBook.asks[i] : undefined;
                      const bidWidth = bid ? (bid.volume / maxBookVol) * 100 : 0;
                      const askWidth = ask ? (ask.volume / maxBookVol) * 100 : 0;

                      return (
                        <tr key={i} style={{ borderBottom: '1px solid rgba(255,255,255,0.05)' }}>
                          <td style={{ padding: '6px', color: 'var(--text-secondary)' }}>{bid?.order_count || '-'}</td>
                          <td style={{ padding: '6px', position: 'relative' }}>
                            <div
                              style={{
                                position: 'absolute',
                                right: 0,
                                top: '2px',
                                bottom: '2px',
                                width: `${bidWidth}%`,
                                backgroundColor: 'rgba(34, 197, 94, 0.15)',
                                zIndex: 0,
                              }}
                            />
                            <span style={{ position: 'relative', zIndex: 1 }}>{bid?.volume ? bid.volume.toLocaleString() : '-'}</span>
                          </td>
                          <td style={{ padding: '6px', fontWeight: 700, color: '#4ade80' }}>
                            {bid?.price ? formatPrice(bid.price) : '-'}
                          </td>
                          <td style={{ padding: '6px', fontWeight: 700, color: '#f87171' }}>
                            {ask?.price ? formatPrice(ask.price) : '-'}
                          </td>
                          <td style={{ padding: '6px', position: 'relative' }}>
                            <div
                              style={{
                                position: 'absolute',
                                left: 0,
                                top: '2px',
                                bottom: '2px',
                                width: `${askWidth}%`,
                                backgroundColor: 'rgba(239, 68, 68, 0.15)',
                                zIndex: 0,
                              }}
                            />
                            <span style={{ position: 'relative', zIndex: 1 }}>{ask?.volume ? ask.volume.toLocaleString() : '-'}</span>
                          </td>
                          <td style={{ padding: '6px', color: 'var(--text-secondary)' }}>{ask?.order_count || '-'}</td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              ) : (
                <div style={{ textAlign: 'center', padding: '24px', color: 'var(--text-muted)', fontSize: '13px' }}>
                  مظنه فعالی در ساعات خارج از بازار یا توقف نماد ثبت نشده است.
                </div>
              )}
            </div>

            {/* Client Type Analysis */}
            <div
              style={{
                backgroundColor: 'var(--bg-secondary)',
                border: '1px solid var(--border-color)',
                borderRadius: '8px',
                padding: '16px',
              }}
            >
              <h3 style={{ fontSize: '15px', fontWeight: 700, marginBottom: '12px' }}>
                👥 آمار خریداران و فروشندگان (حقیقی / حقوقی)
              </h3>
              {clientType ? (
                <div style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
                  {/* Buyer Power Ratio Banner */}
                  <div
                    style={{
                      padding: '10px 14px',
                      borderRadius: '6px',
                      backgroundColor: 'var(--bg-card)',
                      border: '1px solid var(--border-color)',
                      display: 'flex',
                      justifyContent: 'space-between',
                      alignItems: 'center',
                    }}
                  >
                    <div>
                      <div style={{ fontSize: '11px', color: 'var(--text-muted)' }}>نسبت قدرت خریدار به فروشنده حقیقی</div>
                      <div style={{ fontSize: '20px', fontWeight: 800 }}>
                        {clientType.buyer_power_ratio ? (
                          <span style={{ color: clientType.buyer_power_ratio > 1.2 ? '#4ade80' : clientType.buyer_power_ratio < 0.8 ? '#f87171' : 'inherit' }}>
                            {clientType.buyer_power_ratio.toFixed(2)}
                          </span>
                        ) : (
                          '-'
                        )}
                      </div>
                    </div>
                    <div style={{ textAlign: 'left', fontSize: '12px', color: 'var(--text-secondary)' }}>
                      جریان مالکیت:{' '}
                      <strong>
                        {clientType.ownership_flow === 'legal_to_real'
                          ? 'حقوقی به حقیقی (ورود پول)'
                          : clientType.ownership_flow === 'real_to_legal'
                          ? 'حقیقی به حقوقی (خروج پول)'
                          : 'متعادل'}
                      </strong>
                    </div>
                  </div>

                  {/* Individual vs Institutional Table */}
                  <table style={{ width: '100%', fontSize: '12px', borderCollapse: 'collapse', textAlign: 'right' }}>
                    <thead>
                      <tr style={{ color: 'var(--text-muted)', borderBottom: '1px solid var(--border-color)' }}>
                        <th style={{ padding: '6px' }}>دسته</th>
                        <th style={{ padding: '6px' }}>حجم خرید</th>
                        <th style={{ padding: '6px' }}>تعداد خرید</th>
                        <th style={{ padding: '6px' }}>حجم فروش</th>
                        <th style={{ padding: '6px' }}>تعداد فروش</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr style={{ borderBottom: '1px solid rgba(255,255,255,0.05)' }}>
                        <td style={{ padding: '6px', fontWeight: 700, color: 'var(--accent-blue)' }}>حقیقی</td>
                        <td style={{ padding: '6px' }}>{formatValue(clientType.individual.buy_volume)}</td>
                        <td style={{ padding: '6px' }}>{clientType.individual.buy_count.toLocaleString()}</td>
                        <td style={{ padding: '6px' }}>{formatValue(clientType.individual.sell_volume)}</td>
                        <td style={{ padding: '6px' }}>{clientType.individual.sell_count.toLocaleString()}</td>
                      </tr>
                      <tr>
                        <td style={{ padding: '6px', fontWeight: 700, color: 'var(--text-secondary)' }}>حقوقی</td>
                        <td style={{ padding: '6px' }}>{formatValue(clientType.institutional.buy_volume)}</td>
                        <td style={{ padding: '6px' }}>{clientType.institutional.buy_count.toLocaleString()}</td>
                        <td style={{ padding: '6px' }}>{formatValue(clientType.institutional.sell_volume)}</td>
                        <td style={{ padding: '6px' }}>{clientType.institutional.sell_count.toLocaleString()}</td>
                      </tr>
                    </tbody>
                  </table>

                  {/* Per capita breakdown */}
                  <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '12px', padding: '6px 0', borderTop: '1px dashed var(--border-color)' }}>
                    <span>سرانه خرید حقیقی: <strong>{clientType.individual.per_capita_buy ? Math.round(clientType.individual.per_capita_buy).toLocaleString() + ' سهم' : '-'}</strong></span>
                    <span>سرانه فروش حقیقی: <strong>{clientType.individual.per_capita_sell ? Math.round(clientType.individual.per_capita_sell).toLocaleString() + ' سهم' : '-'}</strong></span>
                  </div>
                </div>
              ) : (
                <div style={{ textAlign: 'center', padding: '24px', color: 'var(--text-muted)', fontSize: '13px' }}>
                  اطلاعات معاملات حقیقی و حقوقی در دسترس نیست.
                </div>
              )}
            </div>
          </div>

          {/* Section 4: Daily History Table */}
          <div
            style={{
              backgroundColor: 'var(--bg-secondary)',
              border: '1px solid var(--border-color)',
              borderRadius: '8px',
              padding: '16px',
            }}
          >
            <h3 style={{ fontSize: '15px', fontWeight: 700, marginBottom: '12px' }}>
              📅 تاریخچه معاملات روزانه (Daily Candles - {history.length} روز کاری اخیر)
            </h3>
            {history.length > 0 ? (
              <div className="table-responsive">
                <table className="data-table">
                  <thead>
                    <tr>
                      <th>تاریخ شمسی</th>
                      <th>تاریخ میلادی</th>
                      <th>قیمت پایانی</th>
                      <th>آخرین معامله</th>
                      <th>تغییر آخرین (%)</th>
                      <th>کمترین</th>
                      <th>بیشترین</th>
                      <th>حجم معاملات</th>
                      <th>ارزش معاملات</th>
                      <th>تعداد</th>
                    </tr>
                  </thead>
                  <tbody>
                    {history.map((h, idx) => (
                      <tr key={idx}>
                        <td style={{ fontWeight: 600 }}>{h.date_shamsi}</td>
                        <td className="monospace-cell" style={{ fontSize: '11px' }}>{h.date_gregorian}</td>
                        <td style={{ fontWeight: 600 }}>{formatPrice(h.closing_price)}</td>
                        <td>{formatPrice(h.last_trade_price)}</td>
                        <td>{formatPct(h.price_change_percent)}</td>
                        <td>{formatPrice(h.min_price)}</td>
                        <td>{formatPrice(h.max_price)}</td>
                        <td style={{ fontSize: '12px' }}>{h.trade_volume ? h.trade_volume.toLocaleString() : '-'}</td>
                        <td style={{ fontSize: '12px' }}>{formatValue(h.trade_value)}</td>
                        <td style={{ fontSize: '12px' }}>{h.trade_count ? h.trade_count.toLocaleString() : '-'}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            ) : (
              <div style={{ textAlign: 'center', padding: '24px', color: 'var(--text-muted)', fontSize: '13px' }}>
                تاریخچه‌ای برای این نماد یافت نشد.
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
};
