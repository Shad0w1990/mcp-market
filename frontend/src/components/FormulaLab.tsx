import React, { useEffect, useState } from 'react';
import {
  approveFormulaIPC,
  fetchFormulas,
  retireFormulaIPC,
  searchFormulasIPC,
} from '../services/wailsBridge';
import { Candidate, EnvelopeWarning, ManagedFormula } from '../types/envelope';
import { WarningsBanner } from './WarningsBanner';

export const FormulaLab: React.FC = () => {
  const [formulas, setFormulas] = useState<ManagedFormula[]>([]);
  const [candidates, setCandidates] = useState<Candidate[]>([]);
  const [warnings, setWarnings] = useState<EnvelopeWarning[]>([]);
  const [searching, setSearching] = useState(false);
  const [seed, setSeed] = useState<number>(1337);
  const [maxCandidates, setMaxCandidates] = useState<number>(15);
  const [actionMessage, setActionMessage] = useState<string | null>(null);

  const loadFormulas = async () => {
    try {
      const res = await fetchFormulas();
      if (res.data) {
        setFormulas(res.data);
      }
    } catch (e) {
      console.error('Failed to load formulas:', e);
    }
  };

  useEffect(() => {
    loadFormulas();
  }, []);

  const handleSearch = async () => {
    setSearching(true);
    setActionMessage(null);
    try {
      const res = await searchFormulasIPC(seed, maxCandidates);
      setWarnings(res.warnings || []);
      if (res.data) {
        setCandidates(res.data);
      }
      await loadFormulas();
    } catch (e) {
      console.error('Search failed:', e);
    } finally {
      setSearching(false);
    }
  };

  const handleApprove = async (id: string) => {
    try {
      const res = await approveFormulaIPC(id);
      if (res.status === 'success') {
        setActionMessage(`✅ فرمول ${id} با موفقیت توسط مالک تأیید و فعال شد.`);
      } else {
        setActionMessage(`❌ خطا در فعال‌سازی: ${res.error?.message}`);
      }
      await loadFormulas();
    } catch (e) {
      setActionMessage(`❌ خطا: ${String(e)}`);
    }
  };

  const handleRetire = async (id: string) => {
    try {
      const res = await retireFormulaIPC(id);
      if (res.status === 'success') {
        setActionMessage(`⚠️ فرمول ${id} بازنشسته شد.`);
      } else {
        setActionMessage(`❌ خطا در بازنشستگی: ${res.error?.message}`);
      }
      await loadFormulas();
    } catch (e) {
      setActionMessage(`❌ خطا: ${String(e)}`);
    }
  };

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'active':
        return <span className="badge badge-success">🟢 فعال (Active)</span>;
      case 'awaiting_approval':
        return <span className="badge badge-warning">⏳ در انتظار تأیید مالک</span>;
      case 'paper_tracking':
        return <span className="badge badge-info">📝 شبیه‌سازی زنده (Paper)</span>;
      case 'holdout_passed':
        return <span className="badge badge-success">🔒 آزمون Hold-out موفق</span>;
      case 'validated':
        return <span className="badge badge-info">✔️ اعتبارسنجی آماری</span>;
      case 'retired':
        return <span className="badge badge-outline">🛑 بازنشسته (Retired)</span>;
      default:
        return <span className="badge badge-outline">{status}</span>;
    }
  };

  return (
    <div className="card">
      <div className="card-header">
        <div>
          <h2 className="card-title">🧪 آزمایشگاه فرمول (Formula Lab - P4)</h2>
          <p className="card-description">
            کشف قطعی فرمول‌های چندعاملی، اعتبارسنجی آماری، آزمون یک‌بارمصرف Hold-out و چرخه عمر
          </p>
        </div>
      </div>

      <WarningsBanner warnings={warnings} />

      {actionMessage && (
        <div
          style={{
            padding: '0.75rem 1rem',
            marginBottom: '1rem',
            borderRadius: '6px',
            backgroundColor: 'var(--bg-elevated)',
            border: '1px solid var(--border-color)',
          }}
        >
          {actionMessage}
        </div>
      )}

      {/* Search Launcher */}
      <div
        style={{
          display: 'flex',
          gap: '1rem',
          flexWrap: 'wrap',
          alignItems: 'flex-end',
          padding: '1rem',
          backgroundColor: 'var(--bg-elevated)',
          borderRadius: '8px',
          marginBottom: '1.5rem',
        }}
      >
        <div>
          <label style={{ display: 'block', fontSize: '0.8rem', marginBottom: '0.25rem', color: 'var(--text-secondary)' }}>
            Seed قطعی PRNG:
          </label>
          <input
            type="number"
            className="search-input"
            style={{ width: '120px' }}
            value={seed}
            onChange={(e) => setSeed(Number(e.target.value))}
          />
        </div>
        <div>
          <label style={{ display: 'block', fontSize: '0.8rem', marginBottom: '0.25rem', color: 'var(--text-secondary)' }}>
            سقف کاندیدها:
          </label>
          <input
            type="number"
            className="search-input"
            style={{ width: '120px' }}
            value={maxCandidates}
            onChange={(e) => setMaxCandidates(Number(e.target.value))}
          />
        </div>
        <button className="btn btn-primary" onClick={handleSearch} disabled={searching}>
          {searching ? 'در حال جست‌وجوی قطعی...' : '🚀 اجرای جست‌وجوی فرمول'}
        </button>
      </div>

      {/* Discovered Candidates Table */}
      {candidates.length > 0 && (
        <div style={{ marginBottom: '2rem' }}>
          <h3 style={{ fontSize: '1.1rem', marginBottom: '0.75rem' }}>کاندیداهای برتر کشف‌شده در این اجرا:</h3>
          <div style={{ overflowX: 'auto' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'right', fontSize: '0.85rem' }}>
              <thead>
                <tr style={{ borderBottom: '2px solid var(--border-color)', color: 'var(--text-secondary)' }}>
                  <th style={{ padding: '0.6rem' }}>شناسه فرمول</th>
                  <th style={{ padding: '0.6rem' }}>عبارت AST</th>
                  <th style={{ padding: '0.6rem' }}>امتیاز ICIR جریمه‌شده</th>
                  <th style={{ padding: '0.6rem' }}>Deflated Sharpe</th>
                  <th style={{ padding: '0.6rem' }}>p-value بوت‌استرپ</th>
                  <th style={{ padding: '0.6rem' }}>وضعیت Hold-out</th>
                </tr>
              </thead>
              <tbody>
                {candidates.map((c, idx) => (
                  <tr key={idx} style={{ borderBottom: '1px solid var(--border-color)' }}>
                    <td style={{ padding: '0.6rem', fontFamily: 'monospace' }}>{c.formula.id}</td>
                    <td style={{ padding: '0.6rem', fontFamily: 'monospace', direction: 'ltr', textAlign: 'left' }}>
                      {JSON.stringify(c.formula.root).substring(0, 50)}...
                    </td>
                    <td style={{ padding: '0.6rem', fontWeight: 600, color: 'var(--color-success)' }}>
                      {c.result.penalized_score.toFixed(4)}
                    </td>
                    <td style={{ padding: '0.6rem' }}>{c.result.deflated_sharpe.toFixed(3)}</td>
                    <td style={{ padding: '0.6rem' }}>{c.result.bootstrap_p_value.toFixed(4)}</td>
                    <td style={{ padding: '0.6rem' }}>
                      {c.result.holdout_passed ? (
                        <span className="badge badge-success">عبور کرد</span>
                      ) : (
                        <span className="badge badge-warning">رد شد</span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* Managed Formulas Lifecycle Table */}
      <div>
        <h3 style={{ fontSize: '1.1rem', marginBottom: '0.75rem' }}>
          چرخه عمر فرمول‌ها (State Machine & Paper Tracking):
        </h3>
        {formulas.length === 0 ? (
          <p style={{ color: 'var(--text-secondary)', fontSize: '0.9rem' }}>
            هنوز فرمولی در چرخه عمر ثبت نشده است. با اجرای جست‌وجو، کاندیداهای برتر ثبت خواهند شد.
          </p>
        ) : (
          <div style={{ overflowX: 'auto' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'right', fontSize: '0.85rem' }}>
              <thead>
                <tr style={{ borderBottom: '2px solid var(--border-color)', color: 'var(--text-secondary)' }}>
                  <th style={{ padding: '0.6rem' }}>شناسه و نام</th>
                  <th style={{ padding: '0.6rem' }}>مرحله چرخه عمر</th>
                  <th style={{ padding: '0.6rem' }}>روزهای Paper Trading</th>
                  <th style={{ padding: '0.6rem' }}>پایش دریفت</th>
                  <th style={{ padding: '0.6rem' }}>اقدام مالک پروژه (Project Owner)</th>
                </tr>
              </thead>
              <tbody>
                {formulas.map((mf) => (
                  <tr key={mf.id} style={{ borderBottom: '1px solid var(--border-color)' }}>
                    <td style={{ padding: '0.6rem' }}>
                      <div style={{ fontWeight: 600 }}>{mf.name || mf.id}</div>
                      <div style={{ fontSize: '0.75rem', color: 'var(--text-secondary)', fontFamily: 'monospace' }}>
                        {mf.id}
                      </div>
                    </td>
                    <td style={{ padding: '0.6rem' }}>{getStatusBadge(mf.status)}</td>
                    <td style={{ padding: '0.6rem' }}>
                      {mf.paper_days_completed} / {mf.min_paper_days} روز
                    </td>
                    <td style={{ padding: '0.6rem' }}>
                      {mf.drift_warning ? (
                        <span className="badge badge-warning">⚠️ هشدار دریفت ({mf.rolling_ic.toFixed(3)})</span>
                      ) : (
                        <span style={{ color: 'var(--text-secondary)' }}>عادی</span>
                      )}
                    </td>
                    <td style={{ padding: '0.6rem' }}>
                      {mf.status === 'awaiting_approval' && (
                        <button
                          className="btn btn-primary"
                          style={{ fontSize: '0.8rem', padding: '0.3rem 0.6rem' }}
                          onClick={() => handleApprove(mf.id)}
                        >
                          تأیید و فعال‌سازی توسط مالک
                        </button>
                      )}
                      {mf.status === 'active' && (
                        <button
                          className="btn btn-outline"
                          style={{ fontSize: '0.8rem', padding: '0.3rem 0.6rem', color: 'var(--color-danger)' }}
                          onClick={() => handleRetire(mf.id)}
                        >
                          بازنشستگی فرمول
                        </button>
                      )}
                      {mf.status !== 'awaiting_approval' && mf.status !== 'active' && (
                        <span style={{ color: 'var(--text-secondary)', fontSize: '0.8rem' }}>خودکار</span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
};
