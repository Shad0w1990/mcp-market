import React, { useEffect, useState } from 'react';
import {
  deleteScreenerPresetIPC,
  fetchScreenerPresetsIPC,
  runScreenerIPC,
  saveScreenerPresetIPC,
} from '../services/wailsBridge';
import {
  FilterCriterion,
  RankingFactor,
  RankedSymbol,
  ScreenerConfig,
  ScreenerOperator,
  ScreenerPreset,
  ScreeningResult,
} from '../types/envelope';

interface ScreenerViewProps {
  onNavigateToSymbol?: (symbol: string) => void;
}

const AVAILABLE_FIELDS = [
  { id: 'buyer_power_ratio', label: 'سرانه قدرت خریدار حقیقی (Buyer Power)' },
  { id: 'pe_ratio', label: 'نسبت قیمت به درآمد (P/E Ratio)' },
  { id: 'roe_pct', label: 'بازده حقوق صاحبان سهام (ROE %)' },
  { id: 'volume_ratio', label: 'نسبت حجم به میانگین (Volume Ratio)' },
  { id: 'value', label: 'ارزش کل معاملات (Trade Value - Rials)' },
  { id: 'rsi_14', label: 'شاخص قدرت نسبی ۱۴ روزه (RSI 14)' },
  { id: 'macd_hist', label: 'هیستوگرام مکدی (MACD Histogram)' },
  { id: 'individual_net_vol', label: 'حجم خالص خرید حقیقی (Individual Net Vol)' },
  { id: 'price_change_pct', label: 'درصد تغییر آخرین قیمت (Last Price Change %)' },
  { id: 'close_change_pct', label: 'درصد تغییر قیمت پایانی (Close Change %)' },
  { id: 'trades_count', label: 'تعداد معاملات (Trades Count)' },
];

const OPERATORS: { id: ScreenerOperator; label: string }[] = [
  { id: 'gte', label: 'بزرگتر یا مساوی (>=)' },
  { id: 'gt', label: 'بزرگتر از (>)' },
  { id: 'lte', label: 'کوچکتر یا مساوی (<=)' },
  { id: 'lt', label: 'کوچکتر از (<)' },
  { id: 'between', label: 'بین دو مقدار (Between)' },
  { id: 'eq', label: 'دقیقاً برابر (==)' },
];

export const ScreenerView: React.FC<ScreenerViewProps> = ({ onNavigateToSymbol }) => {
  // Presets state
  const [presets, setPresets] = useState<ScreenerPreset[]>([]);
  const [selectedPresetId, setSelectedPresetId] = useState<string>('builtin_buyer_power_liquidity');
  const [loadingPresets, setLoadingPresets] = useState<boolean>(false);

  // Active Screener Config
  const [config, setConfig] = useState<ScreenerConfig>({
    name: 'قدرت خریدار حقیقی و نقدشوندگی بالا',
    description: 'سرانه خرید حقیقی بالای ۱.۲ و ارزش معاملات حداقل ۵۰ میلیارد ریال',
    exclude_suspended: true,
    exclude_locked_queues: true,
    min_trade_value: 50000000000,
    filters: [{ field: 'buyer_power_ratio', operator: 'gte', value: 1.2 }],
    ranking: [
      { field: 'buyer_power_ratio', weight: 2.0, higher_is_better: true },
      { field: 'value', weight: 1.0, higher_is_better: true },
    ],
  });

  // Save preset modal state
  const [showSaveModal, setShowSaveModal] = useState<boolean>(false);
  const [newPresetName, setNewPresetName] = useState<string>('');
  const [newPresetDesc, setNewPresetDesc] = useState<string>('');

  // Execution & Results state
  const [running, setRunning] = useState<boolean>(false);
  const [results, setResults] = useState<ScreeningResult | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [showExcluded, setShowExcluded] = useState<boolean>(false);
  const [selectedSymbolBreakdown, setSelectedSymbolBreakdown] = useState<RankedSymbol | null>(null);

  // Load Presets
  const loadPresets = async () => {
    setLoadingPresets(true);
    try {
      const res = await fetchScreenerPresetsIPC();
      if (res.status === 'success' && res.data) {
        setPresets(res.data);
        if (res.data.length > 0 && !selectedPresetId) {
          setSelectedPresetId(res.data[0].id);
          setConfig(res.data[0].config);
        }
      }
    } catch (e) {
      console.error('Failed to load screener presets:', e);
    } finally {
      setLoadingPresets(false);
    }
  };

  useEffect(() => {
    loadPresets();
  }, []);

  // Handle Preset selection change
  const handleSelectPreset = (id: string) => {
    setSelectedPresetId(id);
    const p = presets.find((item) => item.id === id);
    if (p) {
      setConfig({ ...p.config });
    }
  };

  // Add / Remove Filter Criterion
  const handleAddFilter = () => {
    setConfig({
      ...config,
      filters: [...config.filters, { field: 'pe_ratio', operator: 'lte', value: 10.0 }],
    });
  };

  const handleUpdateFilter = (index: number, updated: Partial<FilterCriterion>) => {
    const nextFilters = [...config.filters];
    nextFilters[index] = { ...nextFilters[index], ...updated };
    setConfig({ ...config, filters: nextFilters });
  };

  const handleRemoveFilter = (index: number) => {
    setConfig({
      ...config,
      filters: config.filters.filter((_, i) => i !== index),
    });
  };

  // Add / Remove Ranking Factor
  const handleAddRanking = () => {
    setConfig({
      ...config,
      ranking: [...config.ranking, { field: 'roe_pct', weight: 1.0, higher_is_better: true }],
    });
  };

  const handleUpdateRanking = (index: number, updated: Partial<RankingFactor>) => {
    const nextRanking = [...config.ranking];
    nextRanking[index] = { ...nextRanking[index], ...updated };
    setConfig({ ...config, ranking: nextRanking });
  };

  const handleRemoveRanking = (index: number) => {
    setConfig({
      ...config,
      ranking: config.ranking.filter((_, i) => i !== index),
    });
  };

  // Execute Screening
  const handleRunScreener = async () => {
    setRunning(true);
    setErrorMsg(null);
    try {
      const res = await runScreenerIPC({ config });
      if (res.status === 'success' && res.data) {
        setResults(res.data);
      } else {
        setErrorMsg(res.error?.message || 'خطا در اجرای غربالگری بازار');
        setResults(null);
      }
    } catch (e) {
      setErrorMsg(String(e));
      setResults(null);
    } finally {
      setRunning(false);
    }
  };

  // Trigger initial run
  useEffect(() => {
    handleRunScreener();
  }, []);

  // Save preset
  const handleSavePreset = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newPresetName.trim()) return;

    try {
      const newPreset: ScreenerPreset = {
        id: '',
        name: newPresetName.trim(),
        description: newPresetDesc.trim(),
        config: { ...config, name: newPresetName.trim(), description: newPresetDesc.trim() },
        is_builtin: false,
        created_at: '',
        updated_at: '',
      };
      const res = await saveScreenerPresetIPC(newPreset);
      if (res.status === 'success' && res.data) {
        setShowSaveModal(false);
        setNewPresetName('');
        setNewPresetDesc('');
        await loadPresets();
        setSelectedPresetId(res.data.id);
      }
    } catch (e) {
      alert(`خطا در ذخیره پریست: ${e}`);
    }
  };

  // Delete preset
  const handleDeletePreset = async () => {
    const cur = presets.find((p) => p.id === selectedPresetId);
    if (!cur || cur.is_builtin) return;

    if (confirm(`آیا از حذف پریست سفارشی «${cur.name}» اطمینان دارید؟`)) {
      try {
        await deleteScreenerPresetIPC(cur.id);
        await loadPresets();
        if (presets.length > 0) {
          setSelectedPresetId(presets[0].id);
          setConfig(presets[0].config);
        }
      } catch (e) {
        alert(`خطا در حذف پریست: ${e}`);
      }
    }
  };

  // Helper formatting
  const formatValue = (v: number) => {
    if (v >= 1e12) return `${(v / 1e12).toFixed(2)} همت`;
    if (v >= 1e9) return `${(v / 1e9).toFixed(1)} م.تومان`;
    return v.toLocaleString();
  };

  const curPreset = presets.find((p) => p.id === selectedPresetId);

  return (
    <div className="card">
      {/* Header */}
      <div className="card-header">
        <div>
          <h2 className="card-title">🔍 موتور قطعی غربالگری و رتبه‌بندی سهام (Deterministic Screener - Stage 7)</h2>
          <p className="card-description">
            فیلتر و رتبه‌بندی چندعاملی بازار بر پایه سرانه خریدار، نسبت‌های بنیادی، نوسان، حجم و حذف قطعی نمادهای متوقف/صف‌های قفل
          </p>
        </div>
        <div style={{ display: 'flex', gap: '0.5rem', alignItems: 'center' }}>
          <button
            type="button"
            className="btn btn-primary"
            onClick={handleRunScreener}
            disabled={running}
            style={{ fontWeight: 700 }}
          >
            {running ? '⏳ در حال محاسبه...' : '▶ اجرای غربالگری بازار'}
          </button>
        </div>
      </div>

      {/* Preset Bar */}
      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          backgroundColor: 'var(--bg-secondary)',
          padding: '10px 16px',
          borderRadius: '8px',
          border: '1px solid var(--border-color)',
          marginBottom: '1rem',
          flexWrap: 'wrap',
          gap: '0.75rem',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: '10px', flex: 1, minWidth: '280px' }}>
          <label style={{ fontSize: '13px', color: 'var(--text-secondary)', whiteSpace: 'nowrap' }}>
            پریست‌های آماده:
          </label>
          <select
            className="input-field"
            value={selectedPresetId}
            onChange={(e) => handleSelectPreset(e.target.value)}
            disabled={loadingPresets}
            style={{ padding: '6px 12px', fontSize: '13px', flex: 1 }}
          >
            {presets.map((p) => (
              <option key={p.id} value={p.id}>
                {p.is_builtin ? '⭐ ' : '👤 '} {p.name}
              </option>
            ))}
          </select>
        </div>

        <div style={{ display: 'flex', gap: '6px' }}>
          <button
            type="button"
            className="btn btn-secondary"
            style={{ padding: '6px 12px', fontSize: '12px' }}
            onClick={() => setShowSaveModal(true)}
            title="ذخیره تنظیمات جاری به عنوان پریست جدید"
          >
            💾 ذخیره به عنوان پریست جدید
          </button>
          {curPreset && !curPreset.is_builtin && (
            <button
              type="button"
              className="btn btn-secondary"
              style={{ padding: '6px 12px', fontSize: '12px', color: '#f87171' }}
              onClick={handleDeletePreset}
              title="حذف پریست سفارشی"
            >
              🗑️ حذف
            </button>
          )}
        </div>
      </div>

      {/* Filter and Ranking Configurator Accordion/Sections */}
      <div
        style={{
          display: 'grid',
          gridTemplateColumns: 'repeat(auto-fit, minmax(420px, 1fr))',
          gap: '1rem',
          marginBottom: '1.25rem',
        }}
      >
        {/* Section 1: Universe Filters */}
        <div
          style={{
            backgroundColor: 'var(--bg-secondary)',
            border: '1px solid var(--border-color)',
            borderRadius: '8px',
            padding: '14px',
          }}
        >
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '10px' }}>
            <h3 style={{ fontSize: '14px', fontWeight: 700, color: 'var(--text-primary)' }}>
              🎯 شروط حذفی و فیلترها (Filters)
            </h3>
            <button
              type="button"
              className="btn btn-secondary"
              style={{ padding: '3px 8px', fontSize: '11px' }}
              onClick={handleAddFilter}
            >
              + افزودن شرط
            </button>
          </div>

          {/* Universe Exclusion Checkboxes */}
          <div
            style={{
              display: 'flex',
              gap: '16px',
              padding: '8px 10px',
              backgroundColor: 'rgba(0,0,0,0.15)',
              borderRadius: '6px',
              marginBottom: '10px',
              flexWrap: 'wrap',
              fontSize: '12px',
            }}
          >
            <label style={{ display: 'flex', alignItems: 'center', gap: '6px', cursor: 'pointer' }}>
              <input
                type="checkbox"
                checked={config.exclude_suspended}
                onChange={(e) => setConfig({ ...config, exclude_suspended: e.target.checked })}
              />
              حذف نمادهای متوقف/ممنوع
            </label>
            <label style={{ display: 'flex', alignItems: 'center', gap: '6px', cursor: 'pointer' }}>
              <input
                type="checkbox"
                checked={config.exclude_locked_queues}
                onChange={(e) => setConfig({ ...config, exclude_locked_queues: e.target.checked })}
              />
              حذف صف‌های قفل بدون معامله
            </label>
          </div>

          {/* Min Trade Value Input */}
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px', marginBottom: '10px', fontSize: '12px' }}>
            <span style={{ color: 'var(--text-secondary)' }}>حداقل ارزش معاملات:</span>
            <input
              type="number"
              className="input-field"
              value={config.min_trade_value}
              onChange={(e) => setConfig({ ...config, min_trade_value: Number(e.target.value) })}
              style={{ width: '160px', padding: '4px 8px', fontSize: '12px', fontFamily: 'monospace' }}
            />
            <span style={{ color: 'var(--text-muted)' }}>
              ({formatValue(config.min_trade_value)})
            </span>
          </div>

          {/* Dynamic Criteria List */}
          <div style={{ display: 'flex', flexDirection: 'column', gap: '6px', maxHeight: '220px', overflowY: 'auto' }}>
            {config.filters.map((f, idx) => (
              <div
                key={idx}
                style={{
                  display: 'flex',
                  gap: '6px',
                  alignItems: 'center',
                  backgroundColor: 'var(--bg-card)',
                  padding: '6px 8px',
                  borderRadius: '6px',
                  border: '1px solid var(--border-color)',
                }}
              >
                <select
                  className="input-field"
                  value={f.field}
                  onChange={(e) => handleUpdateFilter(idx, { field: e.target.value })}
                  style={{ padding: '3px 6px', fontSize: '12px', flex: 1 }}
                >
                  {AVAILABLE_FIELDS.map((af) => (
                    <option key={af.id} value={af.id}>
                      {af.label}
                    </option>
                  ))}
                </select>

                <select
                  className="input-field"
                  value={f.operator}
                  onChange={(e) => handleUpdateFilter(idx, { operator: e.target.value as ScreenerOperator })}
                  style={{ padding: '3px 6px', fontSize: '12px', width: '130px' }}
                >
                  {OPERATORS.map((op) => (
                    <option key={op.id} value={op.id}>
                      {op.label}
                    </option>
                  ))}
                </select>

                <input
                  type="number"
                  step="any"
                  className="input-field"
                  value={f.value}
                  onChange={(e) => handleUpdateFilter(idx, { value: parseFloat(e.target.value) || 0 })}
                  style={{ padding: '3px 6px', fontSize: '12px', width: '80px', fontFamily: 'monospace' }}
                />

                {f.operator === 'between' && (
                  <input
                    type="number"
                    step="any"
                    placeholder="تا"
                    className="input-field"
                    value={f.value2 ?? 0}
                    onChange={(e) => handleUpdateFilter(idx, { value2: parseFloat(e.target.value) || 0 })}
                    style={{ padding: '3px 6px', fontSize: '12px', width: '80px', fontFamily: 'monospace' }}
                  />
                )}

                <button
                  type="button"
                  className="btn btn-secondary"
                  style={{ padding: '2px 6px', fontSize: '12px', color: '#f87171' }}
                  onClick={() => handleRemoveFilter(idx)}
                >
                  ✕
                </button>
              </div>
            ))}
          </div>
        </div>

        {/* Section 2: Multi-Factor Ranking Weights */}
        <div
          style={{
            backgroundColor: 'var(--bg-secondary)',
            border: '1px solid var(--border-color)',
            borderRadius: '8px',
            padding: '14px',
          }}
        >
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '10px' }}>
            <h3 style={{ fontSize: '14px', fontWeight: 700, color: 'var(--text-primary)' }}>
              ⚖️ رتبه‌بندی وزنی چندعاملی (Ranking Factors)
            </h3>
            <button
              type="button"
              className="btn btn-secondary"
              style={{ padding: '3px 8px', fontSize: '11px' }}
              onClick={handleAddRanking}
            >
              + افزودن فاکتور
            </button>
          </div>

          <p style={{ fontSize: '12px', color: 'var(--text-secondary)', marginBottom: '10px' }}>
            محاسبه امتیاز مرکب بر مبنای نرمال‌سازی Min-Max هر فاکتور درون جامعه فیلترشده (نمره بین ۰ تا ۱).
          </p>

          {/* Ranking Factors List */}
          <div style={{ display: 'flex', flexDirection: 'column', gap: '6px', maxHeight: '250px', overflowY: 'auto' }}>
            {config.ranking.map((rf, idx) => (
              <div
                key={idx}
                style={{
                  display: 'flex',
                  gap: '6px',
                  alignItems: 'center',
                  backgroundColor: 'var(--bg-card)',
                  padding: '6px 8px',
                  borderRadius: '6px',
                  border: '1px solid var(--border-color)',
                }}
              >
                <select
                  className="input-field"
                  value={rf.field}
                  onChange={(e) => handleUpdateRanking(idx, { field: e.target.value })}
                  style={{ padding: '3px 6px', fontSize: '12px', flex: 1 }}
                >
                  {AVAILABLE_FIELDS.map((af) => (
                    <option key={af.id} value={af.id}>
                      {af.label}
                    </option>
                  ))}
                </select>

                <div style={{ display: 'flex', alignItems: 'center', gap: '4px' }}>
                  <span style={{ fontSize: '11px', color: 'var(--text-muted)' }}>وزن:</span>
                  <input
                    type="number"
                    step="0.5"
                    min="0.1"
                    className="input-field"
                    value={rf.weight}
                    onChange={(e) => handleUpdateRanking(idx, { weight: parseFloat(e.target.value) || 1.0 })}
                    style={{ padding: '3px 6px', fontSize: '12px', width: '60px', fontFamily: 'monospace' }}
                  />
                </div>

                <button
                  type="button"
                  className={`btn ${rf.higher_is_better ? 'btn-primary' : 'btn-secondary'}`}
                  style={{ padding: '3px 8px', fontSize: '11px' }}
                  onClick={() => handleUpdateRanking(idx, { higher_is_better: !rf.higher_is_better })}
                  title={rf.higher_is_better ? 'بزرگتر نمره بالاتر می‌گیرد' : 'کوچکتر نمره بالاتر می‌گیرد (مانند P/E)'}
                >
                  {rf.higher_is_better ? '⬆️ صعودی' : '⬇️ نزولی'}
                </button>

                <button
                  type="button"
                  className="btn btn-secondary"
                  style={{ padding: '2px 6px', fontSize: '12px', color: '#f87171' }}
                  onClick={() => handleRemoveRanking(idx)}
                >
                  ✕
                </button>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Error Banner */}
      {errorMsg && (
        <div className="error-box">
          <span className="error-badge">خطای محاسباتی</span>
          <span>{errorMsg}</span>
        </div>
      )}

      {/* Results Summary Bar */}
      {results && (
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            marginBottom: '10px',
            backgroundColor: 'var(--bg-secondary)',
            padding: '8px 14px',
            borderRadius: '6px',
            border: '1px solid var(--border-color)',
            fontSize: '13px',
            flexWrap: 'wrap',
            gap: '8px',
          }}
        >
          <div style={{ display: 'flex', gap: '16px' }}>
            <span>
              کل نمادهای بررسی‌شده: <strong>{results.total_universe_count}</strong>
            </span>
            <span>
              نمادهای واجد شرایط: <strong style={{ color: '#4ade80' }}>{results.passed_count}</strong>
            </span>
            <span>
              نمادهای کنارگذاشته‌شده: <strong style={{ color: '#f87171' }}>{results.excluded_count}</strong>
            </span>
          </div>

          {results.excluded_count > 0 && (
            <button
              type="button"
              className="btn btn-secondary"
              style={{ padding: '3px 8px', fontSize: '12px' }}
              onClick={() => setShowExcluded(!showExcluded)}
            >
              {showExcluded ? '▲ پنهان‌سازی علل حذف نمادها' : '▼ مشاهده دلایل کنارگذاشتن نمادها'}
            </button>
          )}
        </div>
      )}

      {/* Excluded Symbols Drawer */}
      {showExcluded && results && results.excluded.length > 0 && (
        <div
          style={{
            marginBottom: '1rem',
            padding: '10px 14px',
            backgroundColor: 'rgba(239, 68, 68, 0.08)',
            border: '1px solid rgba(239, 68, 68, 0.25)',
            borderRadius: '8px',
          }}
        >
          <h4 style={{ fontSize: '13px', fontWeight: 700, color: '#f87171', marginBottom: '8px' }}>
            🚫 نمادهای کنارگذاشته‌شده به همراه علت صریح:
          </h4>
          <div style={{ display: 'flex', flexDirection: 'column', gap: '6px', fontSize: '12px' }}>
            {results.excluded.map((ex, idx) => (
              <div key={idx} style={{ display: 'flex', gap: '10px', alignItems: 'flex-start' }}>
                <span style={{ fontWeight: 700, color: 'var(--text-primary)', minWidth: '70px' }}>
                  {ex.symbol}:
                </span>
                <span style={{ color: '#fca5a5' }}>
                  {ex.reasons.join(' | ')}
                </span>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Ranked Results Table */}
      <div className="table-responsive">
        <table className="data-table">
          <thead>
            <tr>
              <th style={{ width: '60px', textAlign: 'center' }}>رتبه</th>
              <th style={{ width: '110px' }}>نماد / شرکت</th>
              <th style={{ width: '85px', textAlign: 'center' }}>قیمت پایانی</th>
              <th style={{ width: '80px', textAlign: 'center' }}>تغییر روز</th>
              <th style={{ width: '100px', textAlign: 'center' }}>ارزش معاملات</th>
              <th style={{ width: '130px', textAlign: 'center' }}>امتیاز مرکب</th>
              <th>تفکیک فاکتورهای امتیازدهی (Decomposition)</th>
              <th style={{ width: '70px', textAlign: 'center' }}>عملیات</th>
            </tr>
          </thead>
          <tbody>
            {running && !results ? (
              <tr>
                <td colSpan={8} style={{ textAlign: 'center', padding: '2rem' }}>
                  <div className="spinner" style={{ margin: '0 auto 0.5rem' }}></div>
                  در حال ارزیابی ماتریس فیلترها و نرمال‌سازی اوزان...
                </td>
              </tr>
            ) : results && results.results.length > 0 ? (
              results.results.map((item: RankedSymbol) => (
                <tr key={item.symbol} style={{ borderBottom: '1px solid var(--border-color)' }}>
                  {/* Rank */}
                  <td style={{ textAlign: 'center' }}>
                    <span
                      style={{
                        display: 'inline-block',
                        width: '26px',
                        height: '26px',
                        lineHeight: '26px',
                        borderRadius: '50%',
                        fontWeight: 700,
                        fontSize: '12px',
                        backgroundColor:
                          item.rank === 1
                            ? '#eab308'
                            : item.rank === 2
                            ? '#94a3b8'
                            : item.rank === 3
                            ? '#b45309'
                            : 'rgba(255,255,255,0.08)',
                        color: item.rank <= 3 ? '#000' : 'var(--text-primary)',
                      }}
                    >
                      {item.rank}
                    </span>
                  </td>

                  {/* Symbol */}
                  <td>
                    <div style={{ fontWeight: 700, color: 'var(--accent-blue)' }}>
                      {onNavigateToSymbol ? (
                        <button
                          type="button"
                          className="btn-text"
                          onClick={() => onNavigateToSymbol(item.symbol)}
                          style={{ fontWeight: 700, fontSize: '14px', textDecoration: 'none' }}
                        >
                          {item.symbol}
                        </button>
                      ) : (
                        item.symbol
                      )}
                    </div>
                    <div style={{ fontSize: '11px', color: 'var(--text-secondary)' }}>{item.company_name}</div>
                  </td>

                  {/* Last Price */}
                  <td style={{ textAlign: 'center', fontFamily: 'monospace' }}>
                    {item.last_price.toLocaleString()}
                  </td>

                  {/* Change % */}
                  <td style={{ textAlign: 'center', direction: 'ltr', fontWeight: 600 }}>
                    <span style={{ color: item.price_change_pct > 0 ? '#4ade80' : item.price_change_pct < 0 ? '#f87171' : 'inherit' }}>
                      {item.price_change_pct > 0 ? '+' : ''}
                      {item.price_change_pct.toFixed(2)}%
                    </span>
                  </td>

                  {/* Value */}
                  <td style={{ textAlign: 'center', fontSize: '12px' }}>
                    {formatValue(item.trade_value)}
                  </td>

                  {/* Composite Score Progress */}
                  <td style={{ textAlign: 'center' }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                      <div
                        style={{
                          flex: 1,
                          height: '8px',
                          backgroundColor: 'rgba(255,255,255,0.1)',
                          borderRadius: '4px',
                          overflow: 'hidden',
                        }}
                      >
                        <div
                          style={{
                            height: '100%',
                            width: `${Math.round(item.composite_score * 100)}%`,
                            backgroundColor:
                              item.composite_score >= 0.8
                                ? '#22c55e'
                                : item.composite_score >= 0.6
                                ? '#38bdf8'
                                : '#eab308',
                            borderRadius: '4px',
                          }}
                        ></div>
                      </div>
                      <span style={{ fontSize: '12px', fontWeight: 700, fontFamily: 'monospace', minWidth: '40px' }}>
                        {(item.composite_score * 100).toFixed(1)}%
                      </span>
                    </div>
                  </td>

                  {/* Factor Breakdown Tags */}
                  <td>
                    <div style={{ display: 'flex', gap: '4px', flexWrap: 'wrap' }}>
                      {Object.entries(item.factor_scores).map(([fKey, fVal]) => (
                        <span
                          key={fKey}
                          className="badge badge-outline"
                          style={{
                            fontSize: '11px',
                            backgroundColor: 'rgba(255,255,255,0.03)',
                            padding: '2px 6px',
                          }}
                          title={`مقدار خام: ${fVal.raw_value.toLocaleString()} | نمره نرمال‌شده: ${fVal.normalized.toFixed(2)} | وزن: ${fVal.weight}`}
                        >
                          {fKey}: <strong>{fVal.raw_value > 1000 ? formatValue(fVal.raw_value) : fVal.raw_value.toFixed(2)}</strong>
                        </span>
                      ))}
                    </div>
                  </td>

                  {/* Action */}
                  <td style={{ textAlign: 'center' }}>
                    <button
                      type="button"
                      className="btn btn-secondary"
                      style={{ padding: '3px 8px', fontSize: '11px' }}
                      onClick={() => setSelectedSymbolBreakdown(item)}
                      title="مشاهده شناسنامه کامل ضرایب این نماد"
                    >
                      📊 جزئیات
                    </button>
                  </td>
                </tr>
              ))
            ) : (
              <tr>
                <td colSpan={8} style={{ textAlign: 'center', padding: '2rem', color: 'var(--text-muted)' }}>
                  هیچ نمادی شرایط فیلترهای تعیین‌شده را ارضا نکرد. لطفاً شرایط را تعدیل فرمایید.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      {/* Statutory Disclaimer */}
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
        <span>⚠️</span>
        <div>
          <strong>سلب مسئولیت محاسباتی موتور غربالگری:</strong> رتبه‌بندی فوق حاصل ضرب ریاضی شفاف اوزان کاربر در ضرایب آماری گذشته‌نگر بازار است. این فهرست هیچ‌گونه توصیه معاملاتی، هدف قیمتی یا برتری ذاتی را نمایندگی نمی‌کند.
        </div>
      </div>

      {/* Save Preset Modal */}
      {showSaveModal && (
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
          }}
        >
          <div
            style={{
              backgroundColor: 'var(--bg-card)',
              border: '1px solid var(--border-color)',
              borderRadius: '12px',
              maxWidth: '480px',
              width: '100%',
              padding: '20px',
            }}
          >
            <h3 style={{ fontSize: '16px', fontWeight: 700, marginBottom: '12px' }}>
              💾 ذخیره استراتژی به عنوان پریست اختصاصی
            </h3>
            <form onSubmit={handleSavePreset}>
              <div style={{ marginBottom: '12px' }}>
                <label style={{ display: 'block', fontSize: '12px', color: 'var(--text-secondary)', marginBottom: '4px' }}>
                  نام پریست:
                </label>
                <input
                  type="text"
                  className="input-field"
                  placeholder="مثال: فیلتر پول هوشمند و P/E پایین"
                  value={newPresetName}
                  onChange={(e) => setNewPresetName(e.target.value)}
                  style={{ width: '100%' }}
                  required
                />
              </div>

              <div style={{ marginBottom: '16px' }}>
                <label style={{ display: 'block', fontSize: '12px', color: 'var(--text-secondary)', marginBottom: '4px' }}>
                  توضیحات استراتژی:
                </label>
                <textarea
                  className="input-field"
                  placeholder="شرح منطق و اهداف فیلتر..."
                  value={newPresetDesc}
                  onChange={(e) => setNewPresetDesc(e.target.value)}
                  style={{ width: '100%', minHeight: '70px' }}
                />
              </div>

              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '8px' }}>
                <button
                  type="button"
                  className="btn btn-secondary"
                  onClick={() => setShowSaveModal(false)}
                >
                  انصراف
                </button>
                <button type="submit" className="btn btn-primary">
                  ذخیره دائمی پریست
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Symbol Breakdown Modal */}
      {selectedSymbolBreakdown && (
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
          }}
        >
          <div
            style={{
              backgroundColor: 'var(--bg-card)',
              border: '1px solid var(--border-color)',
              borderRadius: '12px',
              maxWidth: '600px',
              width: '100%',
              padding: '20px',
              maxHeight: '90vh',
              overflowY: 'auto',
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '12px' }}>
              <h3 style={{ fontSize: '15px', fontWeight: 700, color: 'var(--accent-blue)' }}>
                📊 شفافیت ضرایب و رتبه: {selectedSymbolBreakdown.symbol} (نمره: {(selectedSymbolBreakdown.composite_score * 100).toFixed(1)}%)
              </h3>
              <button
                type="button"
                className="btn btn-secondary"
                style={{ padding: '2px 8px' }}
                onClick={() => setSelectedSymbolBreakdown(null)}
              >
                ✕
              </button>
            </div>

            <table className="data-table" style={{ marginBottom: '16px' }}>
              <thead>
                <tr>
                  <th>فاکتور</th>
                  <th style={{ textAlign: 'center' }}>مقدار خام</th>
                  <th style={{ textAlign: 'center' }}>نمره نرمال‌شده</th>
                  <th style={{ textAlign: 'center' }}>وزن انتخابی</th>
                  <th style={{ textAlign: 'center' }}>سهم در امتیاز</th>
                </tr>
              </thead>
              <tbody>
                {Object.values(selectedSymbolBreakdown.factor_scores).map((fs) => (
                  <tr key={fs.field}>
                    <td style={{ fontFamily: 'monospace' }}>{fs.field}</td>
                    <td style={{ textAlign: 'center', fontFamily: 'monospace' }}>
                      {fs.raw_value > 1000 ? formatValue(fs.raw_value) : fs.raw_value.toFixed(2)}
                    </td>
                    <td style={{ textAlign: 'center', fontFamily: 'monospace' }}>
                      {fs.normalized.toFixed(3)}
                    </td>
                    <td style={{ textAlign: 'center', fontFamily: 'monospace' }}>
                      {fs.weight}
                    </td>
                    <td style={{ textAlign: 'center', fontWeight: 700, color: '#4ade80' }}>
                      {fs.weighted_score.toFixed(3)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>

            <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
              <button
                type="button"
                className="btn btn-secondary"
                onClick={() => setSelectedSymbolBreakdown(null)}
              >
                بستن
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
