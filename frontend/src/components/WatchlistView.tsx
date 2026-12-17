import React, { useEffect, useState } from 'react';
import {
  addSymbolToWatchlistIPC,
  createWatchlistIPC,
  deleteWatchlistIPC,
  fetchWatchlistItems,
  fetchWatchlists,
  removeSymbolFromWatchlistIPC,
} from '../services/wailsBridge';
import { Watchlist, WatchlistItemData } from '../types/envelope';

interface WatchlistViewProps {
  onSelectSymbol?: (symbol: string) => void;
}

export const WatchlistView: React.FC<WatchlistViewProps> = ({ onSelectSymbol }) => {
  const [watchlists, setWatchlists] = useState<Watchlist[]>([]);
  const [selectedId, setSelectedId] = useState<string>('default');
  const [items, setItems] = useState<WatchlistItemData[]>([]);
  const [loadingLists, setLoadingLists] = useState<boolean>(false);
  const [loadingItems, setLoadingItems] = useState<boolean>(false);

  // Form states
  const [newListName, setNewListName] = useState<string>('');
  const [showCreateInput, setShowCreateInput] = useState<boolean>(false);
  const [symbolToAdd, setSymbolToAdd] = useState<string>('');
  const [statusMessage, setStatusMessage] = useState<{ text: string; isError: boolean } | null>(null);

  // Load Watchlists on mount
  const loadLists = async (preferredId?: string) => {
    setLoadingLists(true);
    setStatusMessage(null);
    try {
      const res = await fetchWatchlists();
      if (res.status === 'success' && res.data) {
        setWatchlists(res.data);
        const nextId = preferredId || (res.data.length > 0 ? res.data[0].id : 'default');
        setSelectedId(nextId);
        loadItems(nextId);
      } else {
        setStatusMessage({ text: res.error?.message || 'خطا در بارگذاری دیده‌بان‌ها', isError: true });
      }
    } catch (e) {
      setStatusMessage({ text: String(e), isError: true });
    } finally {
      setLoadingLists(false);
    }
  };

  // Load items for a specific watchlist
  const loadItems = async (watchlistId: string) => {
    setLoadingItems(true);
    setStatusMessage(null);
    try {
      const res = await fetchWatchlistItems(watchlistId);
      if (res.status === 'success' && res.data) {
        setItems(res.data);
      } else {
        setStatusMessage({ text: res.error?.message || 'خطا در بارگذاری اطلاعات بازار', isError: true });
        setItems([]);
      }
    } catch (e) {
      setStatusMessage({ text: String(e), isError: true });
      setItems([]);
    } finally {
      setLoadingItems(false);
    }
  };

  useEffect(() => {
    loadLists();
  }, []);

  // Switch watchlist
  const handleSelectWatchlist = (id: string) => {
    setSelectedId(id);
    loadItems(id);
  };

  // Create new watchlist
  const handleCreateWatchlist = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newListName.trim()) return;

    try {
      const res = await createWatchlistIPC(newListName.trim());
      if (res.status === 'success' && res.data) {
        setNewListName('');
        setShowCreateInput(false);
        setStatusMessage({ text: `دیده‌بان «${res.data.name}» با موفقیت ایجاد شد`, isError: false });
        await loadLists(res.data.id);
      } else {
        setStatusMessage({ text: res.error?.message || 'خطا در ایجاد دیده‌بان', isError: true });
      }
    } catch (e) {
      setStatusMessage({ text: String(e), isError: true });
    }
  };

  // Delete watchlist
  const handleDeleteWatchlist = async () => {
    if (selectedId === 'default') {
      setStatusMessage({ text: 'دیده‌بان پیش‌فرض قابل حذف نیست', isError: true });
      return;
    }

    const currentList = watchlists.find((w) => w.id === selectedId);
    if (!window.confirm(`آیا از حذف دیده‌بان «${currentList?.name || selectedId}» اطمینان دارید؟`)) {
      return;
    }

    try {
      const res = await deleteWatchlistIPC(selectedId);
      if (res.status === 'success') {
        setStatusMessage({ text: 'دیده‌بان با موفقیت حذف شد', isError: false });
        await loadLists('default');
      } else {
        setStatusMessage({ text: res.error?.message || 'خطا در حذف دیده‌بان', isError: true });
      }
    } catch (e) {
      setStatusMessage({ text: String(e), isError: true });
    }
  };

  // Add symbol to selected watchlist
  const handleAddSymbol = async (e: React.FormEvent) => {
    e.preventDefault();
    const sym = symbolToAdd.trim();
    if (!sym) return;

    try {
      const res = await addSymbolToWatchlistIPC(selectedId, sym);
      if (res.status === 'success') {
        setSymbolToAdd('');
        setStatusMessage({ text: `نماد «${sym}» به دیده‌بان افزوده شد`, isError: false });
        // Refresh items and update local lists symbol count
        await loadItems(selectedId);
        const listsRes = await fetchWatchlists();
        if (listsRes.status === 'success' && listsRes.data) {
          setWatchlists(listsRes.data);
        }
      } else {
        setStatusMessage({ text: res.error?.message || 'خطا در افزودن نماد', isError: true });
      }
    } catch (e) {
      setStatusMessage({ text: String(e), isError: true });
    }
  };

  // Remove symbol from selected watchlist
  const handleRemoveSymbol = async (sym: string) => {
    try {
      const res = await removeSymbolFromWatchlistIPC(selectedId, sym);
      if (res.status === 'success') {
        setStatusMessage({ text: `نماد «${sym}» از دیده‌بان حذف شد`, isError: false });
        await loadItems(selectedId);
        const listsRes = await fetchWatchlists();
        if (listsRes.status === 'success' && listsRes.data) {
          setWatchlists(listsRes.data);
        }
      } else {
        setStatusMessage({ text: res.error?.message || 'خطا در حذف نماد', isError: true });
      }
    } catch (e) {
      setStatusMessage({ text: String(e), isError: true });
    }
  };

  // Formatters
  const formatChange = (val: number) => {
    const sign = val > 0 ? '+' : '';
    const color = val > 0 ? '#4ade80' : val < 0 ? '#f87171' : 'var(--text-secondary)';
    return <span style={{ color, direction: 'ltr', display: 'inline-block', fontWeight: 600 }}>{sign}{val.toFixed(2)}%</span>;
  };

  const formatPrice = (val?: number | null) => {
    if (val === null || val === undefined) return '-';
    return val.toLocaleString();
  };

  const formatValue = (val?: number | null) => {
    if (val === null || val === undefined) return '-';
    if (val >= 1e12) {
      return `${(val / 1e12).toFixed(2)} همت`;
    }
    if (val >= 1e9) {
      return `${(val / 1e9).toFixed(1)} م.تومان`;
    }
    return val.toLocaleString();
  };

  const activeWatchlist = watchlists.find((w) => w.id === selectedId);

  return (
    <div className="card">
      <div className="card-header">
        <div>
          <h2 className="card-title">📋 دیده‌بان‌های محلی و تابلوی بازار (Local Watchlist - Phase 7 Stage 3)</h2>
          <p className="card-description">
            مدیریت دیده‌بان‌های آفلاین با ماندگاری اتمیک فایل، رصد زنده مظنه‌های بازار، سرانه حقیقی و ایزوله‌سازی خطا
          </p>
        </div>
        <div style={{ display: 'flex', gap: '0.5rem' }}>
          <button
            className="btn btn-secondary"
            onClick={() => loadItems(selectedId)}
            disabled={loadingItems}
            title="به‌روزرسانی قیمت‌ها"
          >
            {loadingItems ? 'در حال دریافت...' : '🔄 به‌روزرسانی قیمت‌ها'}
          </button>
        </div>
      </div>

      {/* Arithmetic color disclaimer */}
      <div
        style={{
          fontSize: '12px',
          color: 'var(--text-muted)',
          backgroundColor: 'var(--bg-secondary)',
          padding: '6px 12px',
          borderRadius: '6px',
          marginBottom: '1rem',
          border: '1px solid var(--border-color)',
        }}
      >
        🎨 <strong>نکته نمایشی:</strong> رنگ‌های سبز و قرمز در این جدول صرفاً بیانگر علامت حسابی مثبت یا منفی تغییر قیمت نسبت به پایانی/دیروز هستند و هیچ‌گونه توصیه مالی یا سیگنال معاملاتی به شمار نمی‌روند.
      </div>

      {/* Status / Alert banner */}
      {statusMessage && (
        <div
          style={{
            padding: '8px 12px',
            borderRadius: '6px',
            marginBottom: '1rem',
            fontSize: '13px',
            backgroundColor: statusMessage.isError ? 'rgba(239, 68, 68, 0.15)' : 'rgba(34, 197, 94, 0.15)',
            border: `1px solid ${statusMessage.isError ? 'rgba(239, 68, 68, 0.3)' : 'rgba(34, 197, 94, 0.3)'}`,
            color: statusMessage.isError ? '#f87171' : '#4ade80',
          }}
        >
          {statusMessage.text}
        </div>
      )}

      {/* Watchlist Tabs & Management Bar */}
      <div
        style={{
          display: 'flex',
          flexWrap: 'wrap',
          alignItems: 'center',
          gap: '0.5rem',
          marginBottom: '1.25rem',
          borderBottom: '1px solid var(--border-color)',
          paddingBottom: '0.75rem',
        }}
      >
        {watchlists.map((w) => (
          <button
            key={w.id}
            className={`btn ${selectedId === w.id ? 'btn-primary' : 'btn-secondary'}`}
            style={{ fontSize: '13px', padding: '6px 14px' }}
            onClick={() => handleSelectWatchlist(w.id)}
            disabled={loadingLists || loadingItems}
          >
            {w.name} <span style={{ opacity: 0.7, fontSize: '11px' }}>({w.symbols.length})</span>
          </button>
        ))}

        {!showCreateInput ? (
          <button
            className="btn btn-outline"
            style={{ fontSize: '13px', padding: '6px 12px', border: '1px dashed var(--border-color)' }}
            onClick={() => setShowCreateInput(true)}
          >
            ➕ دیده‌بان جدید
          </button>
        ) : (
          <form onSubmit={handleCreateWatchlist} style={{ display: 'flex', gap: '0.5rem', alignItems: 'center' }}>
            <input
              type="text"
              className="input-field"
              placeholder="نام دیده‌بان..."
              value={newListName}
              onChange={(e) => setNewListName(e.target.value)}
              style={{ width: '150px', padding: '6px 10px', fontSize: '13px' }}
              autoFocus
            />
            <button type="submit" className="btn btn-primary" style={{ padding: '6px 12px', fontSize: '13px' }}>
              ثبت
            </button>
            <button
              type="button"
              className="btn btn-secondary"
              style={{ padding: '6px 10px', fontSize: '13px' }}
              onClick={() => {
                setShowCreateInput(false);
                setNewListName('');
              }}
            >
              انصراف
            </button>
          </form>
        )}

        {selectedId !== 'default' && (
          <button
            className="btn btn-secondary"
            style={{ marginRight: 'auto', fontSize: '12px', padding: '6px 10px', color: '#f87171' }}
            onClick={handleDeleteWatchlist}
            title="حذف این دیده‌بان"
          >
            🗑️ حذف دیده‌بان
          </button>
        )}
      </div>

      {/* Add Symbol Input Bar */}
      <div style={{ display: 'flex', gap: '0.75rem', marginBottom: '1.25rem', alignItems: 'center' }}>
        <form onSubmit={handleAddSymbol} style={{ display: 'flex', gap: '0.5rem', flex: 1, maxWidth: '400px' }}>
          <input
            type="text"
            className="input-field"
            placeholder="افزودن نماد (مثال: فولاد، شپنا)..."
            value={symbolToAdd}
            onChange={(e) => setSymbolToAdd(e.target.value)}
          />
          <button type="submit" className="btn btn-primary" disabled={!symbolToAdd.trim()}>
            ➕ افزودن نماد
          </button>
        </form>
        {activeWatchlist && (
          <div style={{ fontSize: '13px', color: 'var(--text-secondary)' }}>
            دیده‌بان فعال: <strong>{activeWatchlist.name}</strong> ({items.length} نماد)
          </div>
        )}
      </div>

      {/* Watchlist Table */}
      {loadingItems && items.length === 0 ? (
        <div className="loading-state">
          <div className="spinner"></div>
          <span>در حال دریافت آخرین نرخ‌ها از سرور دسکتاپ...</span>
        </div>
      ) : items.length === 0 ? (
        <div className="empty-state">
          <div style={{ fontSize: '32px', marginBottom: '8px' }}>📂</div>
          <p>دیده‌بان انتخابی فاقد هرگونه نماد است.</p>
          <p style={{ fontSize: '12px', marginTop: '4px' }}>نمادی را در کادر بالا وارد کرده و دکمه «افزودن نماد» را بزنید.</p>
        </div>
      ) : (
        <div className="table-responsive">
          <table className="data-table">
            <thead>
              <tr>
                <th>نماد</th>
                <th>نام شرکت</th>
                <th>آخرین معامله</th>
                <th>تغییر آخرین</th>
                <th>قیمت پایانی</th>
                <th>تغییر پایانی</th>
                <th>دامنه روز (کمترین / بیشترین)</th>
                <th>حجم معاملات</th>
                <th>ارزش معاملات</th>
                <th>قدرت خریدار حقیقی</th>
                <th>وضعیت</th>
                <th>عملیات</th>
              </tr>
            </thead>
            <tbody>
              {items.map((item) => {
                if (item.has_error) {
                  return (
                    <tr key={item.symbol} style={{ backgroundColor: 'rgba(239, 68, 68, 0.05)' }}>
                      <td className="symbol-cell">{item.symbol}</td>
                      <td colSpan={9} style={{ color: '#f87171', fontSize: '12px' }}>
                        ⚠️ {item.error_message || 'خطا در واکشی اطلاعات نماد'}
                      </td>
                      <td>
                        <span className="status-pill halted">خطا</span>
                      </td>
                      <td>
                        <button
                          className="btn btn-secondary"
                          style={{ padding: '4px 8px', fontSize: '11px', color: '#f87171' }}
                          onClick={() => handleRemoveSymbol(item.symbol)}
                          title="حذف از دیده‌بان"
                        >
                          حذف
                        </button>
                      </td>
                    </tr>
                  );
                }

                return (
                  <tr key={item.symbol}>
                    <td
                      className="symbol-cell"
                      style={{
                        fontWeight: 700,
                        cursor: onSelectSymbol ? 'pointer' : 'default',
                        textDecoration: onSelectSymbol ? 'underline' : 'none',
                      }}
                      onClick={() => onSelectSymbol && onSelectSymbol(item.symbol)}
                      title={onSelectSymbol ? 'مشاهده شناسنامه و تابلوی نماد' : undefined}
                    >
                      {item.symbol}
                    </td>
                    <td style={{ color: 'var(--text-secondary)', maxWidth: '160px', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {item.company_name || '-'}
                    </td>
                    <td style={{ fontWeight: 600 }}>{formatPrice(item.last_price)}</td>
                    <td>{formatChange(item.price_change_pct)}</td>
                    <td style={{ fontWeight: 600 }}>{formatPrice(item.close_price)}</td>
                    <td>{formatChange(item.close_change_pct)}</td>
                    <td style={{ fontSize: '12px', direction: 'ltr', textAlign: 'right' }}>
                      {formatPrice(item.low_price)} - {formatPrice(item.high_price)}
                    </td>
                    <td style={{ fontSize: '12px' }}>{item.volume ? item.volume.toLocaleString() : '-'}</td>
                    <td style={{ fontSize: '12px' }}>{formatValue(item.value)}</td>
                    <td>
                      {item.buyer_power_ratio != null && item.buyer_power_ratio > 0 ? (
                        <span
                          style={{
                            fontWeight: 600,
                            color: item.buyer_power_ratio > 1.2 ? '#4ade80' : item.buyer_power_ratio < 0.8 ? '#f87171' : 'inherit',
                          }}
                        >
                          {item.buyer_power_ratio.toFixed(2)}
                        </span>
                      ) : (
                        <span style={{ color: 'var(--text-muted)' }}>-</span>
                      )}
                    </td>
                    <td>
                      <span className={`status-pill ${item.status === 'مجاز' ? 'active' : 'halted'}`}>
                        {item.status || 'نامشخص'}
                      </span>
                    </td>
                    <td>
                      <button
                        className="btn btn-secondary"
                        style={{ padding: '4px 8px', fontSize: '11px', color: '#f87171' }}
                        onClick={() => handleRemoveSymbol(item.symbol)}
                        title="حذف از دیده‌بان"
                      >
                        حذف
                      </button>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
};
