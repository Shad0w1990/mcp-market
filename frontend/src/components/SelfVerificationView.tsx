import React, { useEffect, useState } from 'react';
import { runPredictThenVerifyIPC } from '../services/wailsBridge';
import { EnvelopeWarning, SelfVerificationReport, VerifyRequest } from '../types/envelope';
import { WarningsBanner } from './WarningsBanner';

export const SelfVerificationView: React.FC = () => {
  const [mode, setMode] = useState<'REPLAY' | 'LIVE'>('REPLAY');
  const [cutoffDate, setCutoffDate] = useState<string>('2025-02-15');
  const [selectedHorizons, setSelectedHorizons] = useState<number[]>([1, 3, 5]);
  const [formulaId, setFormulaId] = useState<string>('builtin_alpha_01');

  const [running, setRunning] = useState<boolean>(false);
  const [report, setReport] = useState<SelfVerificationReport | null>(null);
  const [warnings, setWarnings] = useState<EnvelopeWarning[]>([]);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  useEffect(() => {
    handleRunVerification();
  }, []);

  const handleRunVerification = async () => {
    setRunning(true);
    setErrorMsg(null);

    const req: VerifyRequest = {
      formula_id: formulaId,
      cutoff_date: cutoffDate,
      horizons: selectedHorizons,
      mode: mode,
      seed: 42,
    };

    try {
      const resp = await runPredictThenVerifyIPC(req);
      setWarnings(resp.warnings || []);
      if (resp.status === 'success' && resp.data) {
        setReport(resp.data);
      } else {
        setErrorMsg(resp.error?.message || 'خطا در ارزیابی خودسنجی روزانه');
      }
    } catch (e: any) {
      setErrorMsg(e?.message || 'خطا در ارتباط با موتور خودسنجی دسکتاپ');
    } finally {
      setRunning(false);
    }
  };

  const getDriftBadge = (status: string) => {
    switch (status) {
      case 'DRIFT_DETECTED':
        return (
          <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-rose-500/20 text-rose-400 border border-rose-500/40">
            <span className="w-2 h-2 rounded-full bg-rose-400 animate-ping"></span>
            🔴 هشدار افت اعتبار آماری (Drift Detected)
          </span>
        );
      case 'MONITORING':
        return (
          <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-amber-500/20 text-amber-400 border border-amber-500/40">
            <span className="w-2 h-2 rounded-full bg-amber-400"></span>
            🟡 تحت پایش آماری (Monitoring)
          </span>
        );
      case 'HEALTHY':
      default:
        return (
          <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-emerald-500/20 text-emerald-400 border border-emerald-500/40">
            <span className="w-2 h-2 rounded-full bg-emerald-400"></span>
            🟢 پایداری کامل آماری (Healthy Alpha)
          </span>
        );
    }
  };

  return (
    <div className="space-y-6 text-slate-100 pb-12" dir="rtl">
      {/* Top Banner */}
      <div className="bg-slate-800/80 backdrop-blur border border-slate-700/60 rounded-xl p-5 shadow-lg">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div className="space-y-1">
            <div className="flex items-center gap-3">
              <span className="text-2xl">🎯</span>
              <h2 className="text-xl font-bold text-white tracking-tight">
                آزمون خودسنجی روزانه و پایش افت اعتبار (P1: Predict-then-Verify)
              </h2>
              {report && getDriftBadge(report.drift_status)}
            </div>
            <p className="text-xs text-slate-400">
              قفل و مهر و موم پیش‌بینی روز برش با هش SHA-256 • ارزیابی بدون نشت آینده با افق‌های ۱، ۳ و ۵ روزه • مقایسه با
              شاخص کل، شاخص هم‌وزن و انتخاب تصادفی
            </p>
          </div>

          <button
            onClick={handleRunVerification}
            disabled={running}
            className="px-6 py-3 bg-gradient-to-r from-sky-600 to-indigo-600 hover:from-sky-500 hover:to-indigo-500 text-white rounded-lg text-sm font-semibold transition-all shadow-lg shadow-sky-600/25 flex items-center gap-2 disabled:opacity-50"
          >
            {running ? (
              <>
                <span className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></span>
                در حال راستی‌آزمایی...
              </>
            ) : (
              <>
                <span>🔄</span>
                اجرای آزمون خودسنجی
              </>
            )}
          </button>
        </div>

        {errorMsg && (
          <div className="mt-4 p-3 bg-rose-950/40 border border-rose-700/40 rounded-lg text-xs text-rose-300 flex items-center gap-2">
            <span>⚠️</span>
            <span>{errorMsg}</span>
          </div>
        )}
      </div>

      <WarningsBanner warnings={warnings} />

      {/* Control Panel */}
      <div className="bg-slate-850 bg-slate-900/80 border border-slate-700/70 rounded-xl p-5 shadow-md">
        <h3 className="text-sm font-bold text-slate-200 mb-4 flex items-center gap-2">
          <span>⚙️</span>
          تنظیمات آزمون و روز برش تاریخی (Cutoff Date)
        </h3>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          {/* Mode Selector */}
          <div>
            <label className="block text-xs text-slate-400 mb-1">حالت ارزیابی:</label>
            <div className="grid grid-cols-2 gap-2 bg-slate-800 p-1 rounded-lg border border-slate-700">
              <button
                type="button"
                onClick={() => setMode('REPLAY')}
                className={`py-1.5 px-2 rounded text-xs font-semibold transition-all ${
                  mode === 'REPLAY' ? 'bg-sky-600 text-white shadow' : 'text-slate-400 hover:text-slate-200'
                }`}
              >
                ⏪ تاریخی (Replay)
              </button>
              <button
                type="button"
                onClick={() => setMode('LIVE')}
                className={`py-1.5 px-2 rounded text-xs font-semibold transition-all ${
                  mode === 'LIVE' ? 'bg-emerald-600 text-white shadow' : 'text-slate-400 hover:text-slate-200'
                }`}
              >
                🔴 زنده (Live Tracking)
              </button>
            </div>
          </div>

          {/* Cutoff Date */}
          <div>
            <label className="block text-xs text-slate-400 mb-1">روز برش اطلاعات (Cutoff Date T-k):</label>
            <input
              type="text"
              dir="ltr"
              value={cutoffDate}
              onChange={(e) => setCutoffDate(e.target.value)}
              placeholder="2025-02-15"
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-xs font-mono text-slate-100 focus:outline-none focus:border-sky-500"
            />
            <span className="text-[10px] text-slate-500 block mt-1">
              پیش‌بینی‌ها منحصراً با داده‌های تا پایان این روز تولید می‌شوند
            </span>
          </div>

          {/* Formula ID */}
          <div>
            <label className="block text-xs text-slate-400 mb-1">شناسه فرمول مورد ارزیابی:</label>
            <input
              type="text"
              dir="ltr"
              value={formulaId}
              onChange={(e) => setFormulaId(e.target.value)}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-xs font-mono text-slate-100 focus:outline-none focus:border-sky-500"
            />
          </div>

          {/* Horizon Selection */}
          <div>
            <label className="block text-xs text-slate-400 mb-1">افق‌های ارزیابی آتی (Trading Days):</label>
            <div className="flex gap-2 mt-2">
              {[1, 3, 5].map((h) => (
                <label
                  key={h}
                  className={`flex-1 py-1 px-2 rounded border text-center text-xs font-semibold cursor-pointer transition-all ${
                    selectedHorizons.includes(h)
                      ? 'bg-sky-600/30 border-sky-500 text-sky-300'
                      : 'bg-slate-800 border-slate-700 text-slate-500'
                  }`}
                >
                  <input
                    type="checkbox"
                    className="hidden"
                    checked={selectedHorizons.includes(h)}
                    onChange={(e) => {
                      if (e.target.checked) {
                        setSelectedHorizons([...selectedHorizons, h].sort());
                      } else {
                        setSelectedHorizons(selectedHorizons.filter((x) => x !== h));
                      }
                    }}
                  />
                  {h} روزه (t+{h})
                </label>
              ))}
            </div>
          </div>
        </div>
      </div>

      {/* Results View */}
      {report && (
        <div className="space-y-6">
          {/* Cryptographic Seal & Audit Strip */}
          <div className="bg-slate-900/90 border border-slate-700/80 rounded-xl p-4 shadow-inner flex flex-col md:flex-row md:items-center justify-between gap-3 text-xs">
            <div className="space-y-1">
              <div className="flex items-center gap-2">
                <span className="text-base">🔒</span>
                <span className="font-bold text-slate-200">مهر و موم رمزنگاری پیش‌بینی (Tamper-proof Seal):</span>
              </div>
              <code className="text-emerald-400 font-mono text-[11px] block break-all">
                SHA-256: {report.snapshot_hash}
              </code>
            </div>

            <div className="flex items-center gap-4 text-slate-400 text-[11px]">
              <div>
                <span>روز برش: </span>
                <span className="font-mono text-slate-200">{report.cutoff_date}</span>
              </div>
              <div className="h-3 w-px bg-slate-700"></div>
              <div>
                <span>زمان ثبت: </span>
                <span className="font-mono text-slate-200">
                  {new Date(report.verified_at).toLocaleTimeString('fa-IR')}
                </span>
              </div>
            </div>
          </div>

          {/* Drift Alert (if flagged) */}
          {report.drift_warning && (
            <div className="bg-rose-950/50 border border-rose-600/50 rounded-xl p-4 shadow-lg flex items-start gap-3">
              <span className="text-2xl">⚠️</span>
              <div className="space-y-1">
                <h4 className="text-sm font-bold text-rose-300">هشدار افت معنادار اعتبار الگوریتم (Statistical Drift)</h4>
                <p className="text-xs text-rose-200/90 leading-relaxed">{report.drift_details}</p>
              </div>
            </div>
          )}

          {/* Spearman IC Cards Across Horizons */}
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            {[1, 3, 5].map((h) => {
              const metric = report.horizons[h];
              if (!metric) return null;

              const ic = metric.spearman_correlation;
              const isPositive = ic >= 0;

              return (
                <div
                  key={h}
                  className="bg-slate-800/90 border border-slate-700/60 rounded-xl p-4 shadow-md space-y-3"
                >
                  <div className="flex items-center justify-between pb-2 border-b border-slate-700/60">
                    <span className="text-xs font-bold text-slate-200">افق {h} روز کاری (t+{h})</span>
                    <span className="text-[11px] font-mono text-slate-400">{metric.target_date}</span>
                  </div>

                  <div>
                    <span className="text-[11px] text-slate-400 block">ضریب همبستگی رتبه‌ای اسپیرمن (Spearman IC)</span>
                    <div
                      className={`text-2xl font-bold font-mono mt-1 ${
                        ic >= 0.04
                          ? 'text-emerald-400'
                          : ic >= 0.01
                          ? 'text-sky-400'
                          : ic >= 0
                          ? 'text-amber-400'
                          : 'text-rose-400'
                      }`}
                    >
                      {isPositive ? '+' : ''}
                      {ic.toFixed(3)}
                    </div>
                  </div>

                  <div className="grid grid-cols-2 gap-2 pt-2 border-t border-slate-700/40 text-xs">
                    <div>
                      <span className="text-[10px] text-slate-400 block">بازده دهک برتر</span>
                      <span className="font-mono font-bold text-emerald-400">
                        {metric.top_decile_return_pct >= 0 ? '+' : ''}
                        {metric.top_decile_return_pct.toFixed(2)}٪
                      </span>
                    </div>
                    <div>
                      <span className="text-[10px] text-slate-400 block">اسپرد لانگ/شورت</span>
                      <span className="font-mono font-bold text-sky-400">
                        {metric.long_short_spread_pct >= 0 ? '+' : ''}
                        {metric.long_short_spread_pct.toFixed(2)}٪
                      </span>
                    </div>
                  </div>
                </div>
              );
            })}
          </div>

          {/* Benchmark Comparison Table */}
          <div className="bg-slate-800/90 backdrop-blur border border-slate-700/70 rounded-xl overflow-hidden shadow-lg">
            <div className="p-4 bg-slate-900/60 border-b border-slate-700/60 flex items-center justify-between">
              <h4 className="text-xs font-bold text-slate-200 flex items-center gap-2">
                <span>📊</span>
                جدول سنجش بازدهی دهک برتر در برابر بنچ‌مارک‌های کنترل
              </h4>
              <span className="text-[11px] text-slate-400">
                کنترل منفی: انتخاب تصادفی نمادها با Seed ثابت ۴۲
              </span>
            </div>

            <div className="overflow-x-auto">
              <table className="w-full text-right text-xs">
                <thead className="bg-slate-900 text-slate-400 font-semibold">
                  <tr>
                    <th className="p-3">افق ارزیابی</th>
                    <th className="p-3">تاریخ تحقق</th>
                    <th className="p-3">بازده دهک برتر</th>
                    <th className="p-3">بازده دهک ضعیف</th>
                    <th className="p-3">بازده شاخص هم‌وزن بازار</th>
                    <th className="p-3">بازده مازاد بر بازار (Alpha)</th>
                    <th className="p-3">بازده انتخاب تصادفی (Random)</th>
                    <th className="p-3">برتری نسبت به تصادفی</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800 text-slate-200">
                  {[1, 3, 5].map((h) => {
                    const m = report.horizons[h];
                    if (!m) return null;

                    return (
                      <tr key={h} className="hover:bg-slate-750">
                        <td className="p-3 font-semibold text-slate-100">{h} روزه</td>
                        <td className="p-3 font-mono text-slate-400">{m.target_date}</td>
                        <td className="p-3 font-mono font-bold text-emerald-400">
                          {m.top_decile_return_pct >= 0 ? '+' : ''}
                          {m.top_decile_return_pct.toFixed(2)}٪
                        </td>
                        <td className="p-3 font-mono font-bold text-rose-400">
                          {m.bottom_decile_return_pct >= 0 ? '+' : ''}
                          {m.bottom_decile_return_pct.toFixed(2)}٪
                        </td>
                        <td className="p-3 font-mono text-amber-300">
                          {m.equal_weight_market_return_pct >= 0 ? '+' : ''}
                          {m.equal_weight_market_return_pct.toFixed(2)}٪
                        </td>
                        <td className="p-3 font-mono font-bold text-sky-400">
                          {m.excess_return_over_market_pct >= 0 ? '+' : ''}
                          {m.excess_return_over_market_pct.toFixed(2)}٪
                        </td>
                        <td className="p-3 font-mono text-slate-400">
                          {m.random_selection_return_pct >= 0 ? '+' : ''}
                          {m.random_selection_return_pct.toFixed(2)}٪
                        </td>
                        <td
                          className={`p-3 font-mono font-bold ${
                            m.excess_return_over_random_pct >= 0 ? 'text-emerald-400' : 'text-rose-400'
                          }`}
                        >
                          {m.excess_return_over_random_pct >= 0 ? '+' : ''}
                          {m.excess_return_over_random_pct.toFixed(2)}٪
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          </div>

          {/* Statutory Disclaimer Banner */}
          <div className="bg-slate-900/90 border border-slate-700/50 rounded-xl p-4 text-xs text-slate-400 leading-relaxed shadow-sm">
            <div className="flex items-start gap-2.5">
              <span className="text-base text-amber-400">⚖️</span>
              <div>
                <span className="font-semibold text-slate-300">سلب مسئولیت قانونی و الزامات رگولاتوری: </span>
                {report.statutory_disclaimer}
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
