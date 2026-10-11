import React, { useEffect, useState } from 'react';
import {
  fetchCodalAnnouncementIPC,
  fetchCodalSearchIPC,
} from '../services/wailsBridge';
import {
  CodalAnnouncementSummary,
  CodalDisclosureItem,
  CodalSearchParams,
  CodalSearchResult,
} from '../types/envelope';

interface CodalViewProps {
  initialSymbol?: string;
  onNavigateToSymbol?: (symbol: string) => void;
}

const CATEGORY_OPTIONS = [
  { value: -1, label: 'همه دسته‌ها (All Categories)' },
  { value: 1, label: 'صورت‌های مالی (Financial Statements)' },
  { value: 2, label: 'گزارش فعالیت ماهانه (Monthly Activity)' },
  { value: 3, label: 'مجامع عمومی و تصمیمات (Assemblies)' },
  { value: 4, label: 'افزایش سرمایه (Capital Increase)' },
  { value: 5, label: 'افشای اطلاعات بااهمیت (Material Disclosures)' },
  { value: 6, label: 'گزارش تفسیری مدیریت (MD&A)' },
];

export const CodalView: React.FC<CodalViewProps> = ({
  initialSymbol = '',
  onNavigateToSymbol,
}) => {
  // Search parameters
  const [symbol, setSymbol] = useState<string>(initialSymbol);
  const [companyName, setCompanyName] = useState<string>('');
  const [category, setCategory] = useState<number>(-1);
  const [letterCode, setLetterCode] = useState<string>('');
  const [auditedOnly, setAuditedOnly] = useState<boolean>(false);
  const [currentPage, setCurrentPage] = useState<number>(1);

  // Search Results State
  const [loading, setLoading] = useState<boolean>(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [searchResult, setSearchResult] = useState<CodalSearchResult | null>(null);

  // Selected announcement for detail modal
  const [selectedTracingNo, setSelectedTracingNo] = useState<number | null>(null);
  const [detailLoading, setDetailLoading] = useState<boolean>(false);
  const [detailSummary, setDetailSummary] = useState<CodalAnnouncementSummary | null>(null);
  const [detailError, setDetailError] = useState<string | null>(null);

  const executeSearch = async (pageToFetch: number = currentPage) => {
    setLoading(true);
    setErrorMsg(null);
    try {
      const params: CodalSearchParams = {
        symbol: symbol.trim() || undefined,
        company_name: companyName.trim() || undefined,
        category: category,
        letter_code: letterCode.trim() || undefined,
        audited_only: auditedOnly,
        page: pageToFetch,
        page_size: 20,
      };

      const res = await fetchCodalSearchIPC(params);
      if (res.status === 'success' && res.data) {
        setSearchResult(res.data);
        setCurrentPage(res.data.page || pageToFetch);
      } else {
        setErrorMsg(res.error?.message || 'خطا در واکشی اطلاعیه‌های سامانه کدال');
        setSearchResult(null);
      }
    } catch (e) {
      setErrorMsg(String(e));
      setSearchResult(null);
    } finally {
      setLoading(false);
    }
  };

  // Initial load
  useEffect(() => {
    if (initialSymbol) {
      setSymbol(initialSymbol);
    }
    executeSearch(1);
  }, [initialSymbol]);

  const handleSearchSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setCurrentPage(1);
    executeSearch(1);
  };

  const handleResetFilters = () => {
    setSymbol('');
    setCompanyName('');
    setCategory(-1);
    setLetterCode('');
    setAuditedOnly(false);
    setCurrentPage(1);
  };

  const handleOpenDetail = async (tracingNo: number) => {
    setSelectedTracingNo(tracingNo);
    setDetailLoading(true);
    setDetailError(null);
    setDetailSummary(null);
    try {
      const res = await fetchCodalAnnouncementIPC(tracingNo);
      if (res.status === 'success' && res.data) {
        setDetailSummary(res.data);
      } else {
        setDetailError(res.error?.message || 'واکشی جزئیات و ساختار اطلاعیه کدال ناموفق بود');
      }
    } catch (e) {
      setDetailError(String(e));
    } finally {
      setDetailLoading(false);
    }
  };

  const handleCloseDetail = () => {
    setSelectedTracingNo(null);
    setDetailSummary(null);
    setDetailError(null);
  };

  return (
    <div className="card">
      <div className="card-header">
        <div>
          <h2 className="card-title">📑 کاوشگر اطلاعیه‌های رسمی کدال (Codal Announcements Explorer)</h2>
          <p className="card-description">
            جستجوی ساخت‌یافته اطلاعیه‌ها، صورت‌های مالی، لینک مستقیم وب/PDF/اکسل، ارزیابی داده‌های مفقود و حریم امنیتی ناشران
          </p>
        </div>
        <div style={{ display: 'flex', gap: '0.5rem' }}>
          <button
            type="button"
            className="btn btn-secondary"
            onClick={() => executeSearch(currentPage)}
            disabled={loading}
          >
            🔄 تازه‌سازی نتایج
          </button>
        </div>
      </div>

      {/* Filter and Search Form */}
      <form onSubmit={handleSearchSubmit} style={{ marginBottom: '1.25rem' }}>
        <div
          style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))',
            gap: '0.75rem',
            alignItems: 'end',
            backgroundColor: 'var(--bg-secondary)',
            padding: '1rem',
            borderRadius: '8px',
            border: '1px solid var(--border-color)',
          }}
        >
          {/* Symbol Input */}
          <div>
            <label style={{ display: 'block', fontSize: '12px', color: 'var(--text-secondary)', marginBottom: '4px' }}>
              نماد بورسی:
            </label>
            <input
              type="text"
              className="input-field"
              placeholder="مثال: فولاد"
              value={symbol}
              onChange={(e) => setSymbol(e.target.value)}
              style={{ width: '100%' }}
            />
          </div>

          {/* Company Name */}
          <div>
            <label style={{ display: 'block', fontSize: '12px', color: 'var(--text-secondary)', marginBottom: '4px' }}>
              نام شرکت / ناشر:
            </label>
            <input
              type="text"
              className="input-field"
              placeholder="مثال: فولاد مبارکه"
              value={companyName}
              onChange={(e) => setCompanyName(e.target.value)}
              style={{ width: '100%' }}
            />
          </div>

          {/* Category Dropdown */}
          <div>
            <label style={{ display: 'block', fontSize: '12px', color: 'var(--text-secondary)', marginBottom: '4px' }}>
              دسته‌بندی اطلاعیه:
            </label>
            <select
              className="input-field"
              value={category}
              onChange={(e) => setCategory(Number(e.target.value))}
              style={{ width: '100%' }}
            >
              {CATEGORY_OPTIONS.map((opt) => (
                <option key={opt.value} value={opt.value}>
                  {opt.label}
                </option>
              ))}
            </select>
          </div>

          {/* Letter Code */}
          <div>
            <label style={{ display: 'block', fontSize: '12px', color: 'var(--text-secondary)', marginBottom: '4px' }}>
              کد فرم / اطلاعیه:
            </label>
            <input
              type="text"
              className="input-field"
              placeholder="مثال: ن-۳۰"
              value={letterCode}
              onChange={(e) => setLetterCode(e.target.value)}
              style={{ width: '100%' }}
            />
          </div>

          {/* Audited Checkbox */}
          <div style={{ display: 'flex', alignItems: 'center', height: '42px', gap: '8px' }}>
            <label style={{ display: 'flex', alignItems: 'center', gap: '6px', fontSize: '13px', cursor: 'pointer' }}>
              <input
                type="checkbox"
                checked={auditedOnly}
                onChange={(e) => setAuditedOnly(e.target.checked)}
                style={{ cursor: 'pointer', width: '16px', height: '16px' }}
              />
              صرفاً حسابرسی شده
            </label>
          </div>

          {/* Buttons */}
          <div style={{ display: 'flex', gap: '0.5rem' }}>
            <button type="submit" className="btn btn-primary" style={{ flex: 1 }} disabled={loading}>
              {loading ? 'در حال جستجو...' : '🔍 اعمال فیلتر'}
            </button>
            <button
              type="button"
              className="btn btn-secondary"
              onClick={handleResetFilters}
              disabled={loading}
              title="پاک‌سازی فرم"
            >
              پاک‌سازی
            </button>
          </div>
        </div>
      </form>

      {/* Error Banner */}
      {errorMsg && (
        <div className="error-box">
          <div>
            <span className="error-badge">خطای واکشی کدال</span>
            <span>{errorMsg}</span>
          </div>
          <button className="btn btn-retry" onClick={() => executeSearch(currentPage)}>
            تلاش مجدد
          </button>
        </div>
      )}

      {/* Disclosures Table */}
      <div className="results-summary">
        <div>
          تعداد نتایج یافت‌شده: <strong>{searchResult?.total_results ?? 0}</strong> مورد
          {searchResult?.total_pages ? ` (صفحه ${currentPage} از ${searchResult.total_pages})` : ''}
        </div>
        {searchResult && searchResult.total_pages > 1 && (
          <div style={{ display: 'flex', gap: '6px', alignItems: 'center' }}>
            <button
              className="btn btn-secondary"
              style={{ padding: '4px 10px', fontSize: '12px' }}
              disabled={currentPage <= 1 || loading}
              onClick={() => executeSearch(currentPage - 1)}
            >
              ◀ صفحه قبلی
            </button>
            <span style={{ fontSize: '12px' }}>صفحه {currentPage}</span>
            <button
              className="btn btn-secondary"
              style={{ padding: '4px 10px', fontSize: '12px' }}
              disabled={currentPage >= (searchResult.total_pages || 1) || loading}
              onClick={() => executeSearch(currentPage + 1)}
            >
              صفحه بعدی ▶
            </button>
          </div>
        )}
      </div>

      <div className="table-responsive">
        <table className="data-table">
          <thead>
            <tr>
              <th style={{ width: '85px' }}>ردیف ره‌گیری</th>
              <th style={{ width: '100px' }}>نماد / شرکت</th>
              <th>عنوان رسمی اطلاعیه</th>
              <th style={{ width: '70px', textAlign: 'center' }}>کد فرم</th>
              <th style={{ width: '95px', textAlign: 'center' }}>تاریخ انتشار</th>
              <th style={{ width: '90px', textAlign: 'center' }}>وضعیت حسابرسی</th>
              <th style={{ width: '220px', textAlign: 'center' }}>پیوست‌ها و لینک مستقیم</th>
              <th style={{ width: '100px', textAlign: 'center' }}>اقدامات</th>
            </tr>
          </thead>
          <tbody>
            {loading && !searchResult ? (
              <tr>
                <td colSpan={8} style={{ textAlign: 'center', padding: '2rem' }}>
                  <div className="spinner" style={{ margin: '0 auto 0.5rem' }}></div>
                  در حال استعلام از سامانه رسمی کدال...
                </td>
              </tr>
            ) : searchResult && searchResult.results.length > 0 ? (
              searchResult.results.map((item: CodalDisclosureItem) => (
                <tr key={item.tracing_no} style={{ borderBottom: '1px solid var(--border-color)' }}>
                  {/* Tracing No */}
                  <td style={{ fontFamily: 'monospace', fontSize: '12px', color: 'var(--text-muted)' }}>
                    {item.tracing_no}
                  </td>

                  {/* Symbol & Company */}
                  <td>
                    <div style={{ fontWeight: 700, color: 'var(--accent-blue)' }}>
                      {onNavigateToSymbol ? (
                        <button
                          type="button"
                          className="btn-text"
                          onClick={() => onNavigateToSymbol(item.symbol)}
                          style={{ fontWeight: 700, fontSize: '14px', textDecoration: 'none' }}
                          title="انتقال به دیده‌بان و صفحه تفصیلی نماد"
                        >
                          {item.symbol}
                        </button>
                      ) : (
                        item.symbol
                      )}
                    </div>
                    <div style={{ fontSize: '11px', color: 'var(--text-secondary)' }}>{item.company_name}</div>
                  </td>

                  {/* Title */}
                  <td>
                    <span
                      style={{ cursor: 'pointer', color: 'var(--text-primary)', fontWeight: 500 }}
                      onClick={() => handleOpenDetail(item.tracing_no)}
                      title="مشاهده جزئیات و ارزیابی مفقودی داده‌ها"
                    >
                      {item.title}
                    </span>
                    {item.financial_period_shamsi && (
                      <div style={{ fontSize: '11px', color: 'var(--text-muted)', marginTop: '2px' }}>
                        دوره مالی: {item.financial_period_shamsi}
                      </div>
                    )}
                  </td>

                  {/* Letter Code */}
                  <td style={{ textAlign: 'center' }}>
                    <span
                      className="badge badge-outline"
                      style={{ fontSize: '11px', fontFamily: 'monospace', padding: '2px 6px' }}
                    >
                      {item.letter_code || '-'}
                    </span>
                  </td>

                  {/* Publish Date */}
                  <td style={{ textAlign: 'center', fontSize: '12px' }}>
                    {item.publish_date_shamsi}
                  </td>

                  {/* Audited Status */}
                  <td style={{ textAlign: 'center' }}>
                    {item.is_audited ? (
                      <span className="badge badge-success" style={{ fontSize: '11px' }}>
                        حسابرسی‌شده
                      </span>
                    ) : (
                      <span className="badge badge-outline" style={{ fontSize: '11px', color: 'var(--text-muted)' }}>
                        حسابرسی‌نشده
                      </span>
                    )}
                  </td>

                  {/* Direct Attachments */}
                  <td style={{ textAlign: 'center' }}>
                    <div style={{ display: 'flex', gap: '4px', justifyContent: 'center', flexWrap: 'wrap' }}>
                      {/* Web HTML */}
                      {item.web_url && (
                        <a
                          href={item.web_url}
                          target="_blank"
                          rel="noreferrer"
                          className="btn btn-secondary"
                          style={{ padding: '3px 8px', fontSize: '11px', textDecoration: 'none' }}
                          title="مشاهده مستقیم در پرتال کدال"
                        >
                          🌐 وب
                        </a>
                      )}

                      {/* PDF */}
                      {item.has_pdf && item.pdf_url ? (
                        <a
                          href={item.pdf_url}
                          target="_blank"
                          rel="noreferrer"
                          className="btn btn-secondary"
                          style={{
                            padding: '3px 8px',
                            fontSize: '11px',
                            textDecoration: 'none',
                            backgroundColor: 'rgba(239, 68, 68, 0.1)',
                            color: '#f87171',
                            borderColor: 'rgba(239, 68, 68, 0.3)',
                          }}
                          title="دریافت مستقیم فایل رسمی PDF"
                        >
                          📄 PDF
                        </a>
                      ) : (
                        <span style={{ fontSize: '11px', color: 'var(--text-muted)', padding: '3px 6px' }}>-</span>
                      )}

                      {/* Excel */}
                      {item.has_excel && item.excel_url ? (
                        <a
                          href={item.excel_url}
                          target="_blank"
                          rel="noreferrer"
                          className="btn btn-secondary"
                          style={{
                            padding: '3px 8px',
                            fontSize: '11px',
                            textDecoration: 'none',
                            backgroundColor: 'rgba(34, 197, 94, 0.1)',
                            color: '#4ade80',
                            borderColor: 'rgba(34, 197, 94, 0.3)',
                          }}
                          title="دریافت کاربرگ ارقام اکسل (جدول‌بندی شده)"
                        >
                          📊 اکسل
                        </a>
                      ) : (
                        <span style={{ fontSize: '11px', color: 'var(--text-muted)', padding: '3px 6px' }}>-</span>
                      )}
                    </div>
                  </td>

                  {/* Actions */}
                  <td style={{ textAlign: 'center' }}>
                    <button
                      type="button"
                      className="btn btn-secondary"
                      style={{ padding: '4px 8px', fontSize: '11px' }}
                      onClick={() => handleOpenDetail(item.tracing_no)}
                    >
                      🔍 بازرسی
                    </button>
                  </td>
                </tr>
              ))
            ) : (
              <tr>
                <td colSpan={8} style={{ textAlign: 'center', padding: '2rem', color: 'var(--text-muted)' }}>
                  هیچ اطلاعیه‌ای منطبق با فیلترهای جستجو یافت نشد.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      {/* Statutory Safety Notice Banner */}
      <div
        style={{
          marginTop: '1.5rem',
          padding: '0.75rem 1rem',
          backgroundColor: 'rgba(245, 158, 11, 0.08)',
          border: '1px solid rgba(245, 158, 11, 0.25)',
          borderRadius: '8px',
          fontSize: '12px',
          color: '#fbbf24',
          display: 'flex',
          gap: '8px',
          alignItems: 'center',
        }}
      >
        <span>🛡️</span>
        <div>
          <strong>سیاست اعتماد صفر (Zero-Trust Security) در محتوای کدال:</strong> متون، ضمائم و فایل‌های HTML منتشره توسط ناشران به عنوان ورودی خارجی ارزیابی شده و محتوای اجرایی بالقوه غیرقابل اطمینان تلقی می‌گردد. سامانه IranMarketMCP استخراج ساخت‌یافته و امن ارقام بدون اجرای اسکریپت را فراهم می‌آورد.
        </div>
      </div>

      {/* Detail Inspection Modal / Drawer */}
      {selectedTracingNo !== null && (
        <div
          style={{
            position: 'fixed',
            top: 0,
            left: 0,
            right: 0,
            bottom: 0,
            backgroundColor: 'rgba(0, 0, 0, 0.75)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            zIndex: 1000,
            padding: '20px',
            backdropFilter: 'blur(3px)',
          }}
        >
          <div
            style={{
              backgroundColor: 'var(--bg-card)',
              border: '1px solid var(--border-color)',
              borderRadius: '12px',
              maxWidth: '850px',
              width: '100%',
              maxHeight: '90vh',
              overflowY: 'auto',
              display: 'flex',
              flexDirection: 'column',
              boxShadow: '0 20px 25px -5px rgba(0, 0, 0, 0.5)',
            }}
          >
            {/* Modal Header */}
            <div
              style={{
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
                padding: '16px 20px',
                borderBottom: '1px solid var(--border-color)',
              }}
            >
              <div>
                <h3 style={{ fontSize: '16px', fontWeight: 700, color: 'var(--text-primary)' }}>
                  🔍 بازرسی ساختار و اصالت اطلاعیه کدال (ردیف ره‌گیری: {selectedTracingNo})
                </h3>
                <div style={{ fontSize: '12px', color: 'var(--text-secondary)' }}>
                  ارزیابی داده‌های مفقود، استخراج امن و فراداده‌های اعتبارسنجی‌شده
                </div>
              </div>
              <button
                type="button"
                className="btn btn-secondary"
                style={{ padding: '4px 10px', fontSize: '13px' }}
                onClick={handleCloseDetail}
              >
                ✕ بستن
              </button>
            </div>

            {/* Modal Body */}
            <div style={{ padding: '20px', display: 'flex', flexDirection: 'column', gap: '16px' }}>
              {detailLoading ? (
                <div className="loading-state">
                  <div className="spinner"></div>
                  <span>در حال دریافت فراداده و بازرسی ضمائم اطلاعیه...</span>
                </div>
              ) : detailError ? (
                <div className="error-box">
                  <span className="error-badge">خطای استعلام</span>
                  <span>{detailError}</span>
                </div>
              ) : detailSummary ? (
                <>
                  {/* Summary Title Banner */}
                  <div
                    style={{
                      padding: '12px 16px',
                      backgroundColor: 'var(--bg-secondary)',
                      borderRadius: '8px',
                      border: '1px solid var(--border-color)',
                    }}
                  >
                    <div style={{ fontSize: '15px', fontWeight: 700, color: 'var(--accent-blue)', marginBottom: '4px' }}>
                      {detailSummary.title}
                    </div>
                    <div style={{ display: 'flex', gap: '16px', fontSize: '12px', color: 'var(--text-secondary)', flexWrap: 'wrap' }}>
                      <span>نماد: <strong>{detailSummary.symbol}</strong></span>
                      <span>شرکت: <strong>{detailSummary.company_name}</strong></span>
                      <span>کد فرم: <code>{detailSummary.letter_code}</code></span>
                      <span>تاریخ انتشار: <strong>{detailSummary.publish_date_shamsi}</strong></span>
                      <span>دسته‌بندی: <strong>{detailSummary.category}</strong></span>
                    </div>
                  </div>

                  {/* Missing Data Audit Alert */}
                  {detailSummary.missing_data && detailSummary.missing_data.length > 0 ? (
                    <div
                      style={{
                        padding: '12px 16px',
                        backgroundColor: 'rgba(239, 68, 68, 0.1)',
                        border: '1px solid rgba(239, 68, 68, 0.3)',
                        borderRadius: '8px',
                      }}
                    >
                      <div style={{ display: 'flex', alignItems: 'center', gap: '8px', color: '#f87171', fontWeight: 700, fontSize: '13px', marginBottom: '6px' }}>
                        <span>⚠️</span>
                        <span>هشدار داده‌های مفقود یا ناقص (Missing Data Notice):</span>
                      </div>
                      <ul style={{ margin: 0, paddingRight: '20px', fontSize: '12px', color: '#fca5a5' }}>
                        {detailSummary.missing_data.map((item, idx) => (
                          <li key={idx} style={{ marginBottom: '4px' }}>{item}</li>
                        ))}
                      </ul>
                    </div>
                  ) : (
                    <div
                      style={{
                        padding: '10px 14px',
                        backgroundColor: 'rgba(34, 197, 94, 0.1)',
                        border: '1px solid rgba(34, 197, 94, 0.25)',
                        borderRadius: '8px',
                        fontSize: '12px',
                        color: '#4ade80',
                        display: 'flex',
                        alignItems: 'center',
                        gap: '8px',
                      }}
                    >
                      <span>✓</span>
                      <span>هیچ داده مفقودی یا عدم تطابق ضمیمه‌ای در این اطلاعیه شناسایی نشد.</span>
                    </div>
                  )}

                  {/* Available Attachments & Extractability */}
                  <div>
                    <h4 style={{ fontSize: '13px', fontWeight: 700, color: 'var(--text-primary)', marginBottom: '8px' }}>
                      📎 ضمائم و قالب‌های رسمی در دسترس:
                    </h4>
                    <div style={{ display: 'flex', flexDirection: 'column', gap: '8px' }}>
                      {detailSummary.available_attachments && detailSummary.available_attachments.length > 0 ? (
                        detailSummary.available_attachments.map((att, idx) => (
                          <div
                            key={idx}
                            style={{
                              display: 'flex',
                              justifyContent: 'space-between',
                              alignItems: 'center',
                              padding: '10px 14px',
                              backgroundColor: 'var(--bg-secondary)',
                              borderRadius: '6px',
                              border: '1px solid var(--border-color)',
                            }}
                          >
                            <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
                              <span
                                className="badge badge-outline"
                                style={{
                                  textTransform: 'uppercase',
                                  fontSize: '11px',
                                  fontFamily: 'monospace',
                                  backgroundColor: 'rgba(255,255,255,0.05)',
                                }}
                              >
                                {att.format}
                              </span>
                              <div>
                                <div style={{ fontSize: '13px', color: 'var(--text-primary)' }}>{att.description}</div>
                                <div style={{ fontSize: '11px', color: 'var(--text-muted)' }}>
                                  قابلیت استخراج ساخت‌یافته: {att.extractable ? '✅ بله (بدون نیاز به OCR)' : '❌ نیازمند OCR / غیرساخت‌یافته'}
                                </div>
                              </div>
                            </div>
                            <a
                              href={att.url}
                              target="_blank"
                              rel="noreferrer"
                              className="btn btn-primary"
                              style={{ padding: '6px 14px', fontSize: '12px', textDecoration: 'none' }}
                            >
                              مشاهده / دانلود مستقیم
                            </a>
                          </div>
                        ))
                      ) : (
                        <div style={{ fontSize: '12px', color: 'var(--text-muted)' }}>پیوستی موجود نیست.</div>
                      )}
                    </div>
                  </div>

                  {/* Verified Metadata Key-Value */}
                  {detailSummary.verified_metadata && Object.keys(detailSummary.verified_metadata).length > 0 && (
                    <div>
                      <h4 style={{ fontSize: '13px', fontWeight: 700, color: 'var(--text-primary)', marginBottom: '8px' }}>
                        📋 فراداده‌های اعتبارسنجی‌شده (Verified Metadata):
                      </h4>
                      <div
                        style={{
                          backgroundColor: 'var(--bg-secondary)',
                          borderRadius: '8px',
                          border: '1px solid var(--border-color)',
                          overflow: 'hidden',
                        }}
                      >
                        <table className="data-table" style={{ margin: 0 }}>
                          <tbody>
                            {Object.entries(detailSummary.verified_metadata).map(([key, value]) => (
                              <tr key={key} style={{ borderBottom: '1px solid var(--border-color)' }}>
                                <td
                                  style={{
                                    width: '200px',
                                    color: 'var(--text-secondary)',
                                    fontFamily: 'monospace',
                                    fontSize: '12px',
                                    padding: '8px 12px',
                                  }}
                                >
                                  {key}
                                </td>
                                <td style={{ fontSize: '12px', padding: '8px 12px' }}>
                                  {typeof value === 'boolean'
                                    ? value ? 'بله (true)' : 'خیر (false)'
                                    : String(value)}
                                </td>
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      </div>
                    </div>
                  )}

                  {/* Safety Notice */}
                  {detailSummary.safety_notice && (
                    <div
                      style={{
                        padding: '10px 14px',
                        backgroundColor: 'rgba(56, 189, 248, 0.08)',
                        border: '1px solid rgba(56, 189, 248, 0.25)',
                        borderRadius: '8px',
                        fontSize: '12px',
                        color: '#7dd3fc',
                      }}
                    >
                      <strong>توجه امنیتی:</strong> {detailSummary.safety_notice}
                    </div>
                  )}
                </>
              ) : null}
            </div>

            {/* Modal Footer */}
            <div
              style={{
                display: 'flex',
                justifyContent: 'flex-end',
                padding: '12px 20px',
                borderTop: '1px solid var(--border-color)',
                backgroundColor: 'var(--bg-secondary)',
                borderRadius: '0 0 12px 12px',
              }}
            >
              <button type="button" className="btn btn-secondary" onClick={handleCloseDetail}>
                بستن پنجره بازرسی
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
