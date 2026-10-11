import React, { useState } from 'react';
import { EnvelopeResponse, SearchSymbolsOutput } from '../types/envelope';
import { searchSymbolsIPC } from '../services/wailsBridge';
import { formatInsCode } from '../utils/format';
import { WarningsBanner } from './WarningsBanner';

interface SymbolSearchProps {
  onSelectSymbol?: (symbol: string) => void;
}

export const SymbolSearch: React.FC<SymbolSearchProps> = ({ onSelectSymbol }) => {
  const [query, setQuery] = useState('فولاد');
  const [loading, setLoading] = useState(false);
  const [response, setResponse] = useState<EnvelopeResponse<SearchSymbolsOutput> | null>(null);
  const [showRawEnvelope, setShowRawEnvelope] = useState(false);

  const handleSearch = async (e?: React.FormEvent) => {
    if (e) e.preventDefault();
    setLoading(true);
    try {
      const res = await searchSymbolsIPC(query);
      setResponse(res);
    } catch (err: unknown) {
      setResponse({
        schema_version: '1.0.0',
        status: 'error',
        data: null,
        meta: null,
        warnings: [],
        error: {
          code: 'UNEXPECTED_ERROR',
          message: err instanceof Error ? err.message : String(err),
          retryable: true,
        },
      });
    } finally {
      setLoading(false);
    }
  };

  const results = response?.data?.results || [];

  return (
    <div className="card search-card">
      <div className="card-header">
        <div className="card-title">
          <h3>کاوش و جستجوی نماد (TSETMC Provider)</h3>
        </div>
      </div>

      <form className="search-form" onSubmit={handleSearch}>
        <div className="search-input-wrapper">
          <input
            type="text"
            className="input-field"
            placeholder="نام نماد یا شرکت را وارد کنید (مثال: فولاد، خودرو، فملی)..."
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            disabled={loading}
          />
          <button type="submit" className="btn btn-primary" disabled={loading || !query.trim()}>
            {loading ? 'در حال جستجو...' : 'جستجوی نماد'}
          </button>
        </div>
      </form>

      {/* Warnings Banner */}
      <WarningsBanner warnings={response?.warnings} />

      {/* Loading State */}
      {loading && (
        <div className="loading-state">
          <div className="spinner"></div>
          <span>در حال ارتباط با موتور TSETMC...</span>
        </div>
      )}

      {/* Error State with Retry Button */}
      {!loading && response?.status === 'error' && response.error && (
        <div className="error-box">
          <div className="error-header">
            <span className="error-badge">{response.error.code}</span>
            <span className="error-message">{response.error.message}</span>
          </div>
          {response.error.retryable && (
            <button className="btn btn-retry" onClick={() => handleSearch()}>
              تلاش مجدد (Retry)
            </button>
          )}
        </div>
      )}

      {/* Results Table */}
      {!loading && response?.status === 'success' && (
        <div className="results-container">
          <div className="results-summary">
            <span>تعداد نتایج یافت‌شده: {response.data?.total_found ?? 0}</span>
            <button
              className="btn btn-text"
              onClick={() => setShowRawEnvelope(!showRawEnvelope)}
            >
              {showRawEnvelope ? 'بستن پاکت خروجی (Envelope)' : 'مشاهده پاکت استاندارد (JSON)'}
            </button>
          </div>

          {results.length === 0 ? (
            <div className="empty-state">نمادی با این عنوان یافت نشد.</div>
          ) : (
            <div className="table-responsive">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>نماد</th>
                    <th>نام کامل شرکت</th>
                    <th>شناسه فنی (ins_code)</th>
                    <th>بازار</th>
                    <th>تابلو</th>
                    <th>وضعیت نماد</th>
                  </tr>
                </thead>
                <tbody>
                  {results.map((item, idx) => (
                    <tr key={`${item.ins_code}-${idx}`}>
                      <td
                        className="symbol-cell"
                        style={{
                          cursor: onSelectSymbol ? 'pointer' : 'default',
                          textDecoration: onSelectSymbol ? 'underline' : 'none',
                        }}
                        onClick={() => onSelectSymbol && item.symbol && onSelectSymbol(item.symbol)}
                        title={onSelectSymbol ? 'مشاهده صفحه نماد' : undefined}
                      >
                        {item.symbol || ' — '}
                      </td>
                      <td>{item.company_name || ' — '}</td>
                      <td className="monospace-cell">{formatInsCode(item.ins_code)}</td>
                      <td>{item.market_flow || ' — '}</td>
                      <td>{item.market_board || ' — '}</td>
                      <td>
                        <span className={`status-pill ${item.is_active ? 'active' : 'halted'}`}>
                          {item.is_active ? 'مجاز و فعال' : 'متوقف / غیرفعال'}
                        </span>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      )}

      {/* Raw Universal Envelope Viewer */}
      {showRawEnvelope && response && (
        <div className="envelope-viewer">
          <h4>Universal Output Envelope (قرارداد رسمی سرور):</h4>
          <pre>{JSON.stringify(response, null, 2)}</pre>
        </div>
      )}
    </div>
  );
};
