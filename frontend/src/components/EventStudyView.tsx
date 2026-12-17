import React, { useState, useEffect } from 'react';
import { EnvelopeWarning, EventStudyReport } from '../types/envelope';
import { fetchEventStudyReportIPC } from '../services/wailsBridge';
import { WarningsBanner } from './WarningsBanner';

export const EventStudyView: React.FC = () => {
  const [report, setReport] = useState<EventStudyReport | null>(null);
  const [warnings, setWarnings] = useState<EnvelopeWarning[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const loadReport = async () => {
    setLoading(true);
    setErrorMsg(null);
    try {
      const res = await fetchEventStudyReportIPC();
      setWarnings(res.warnings || []);
      if (res.status === 'success' && res.data) {
        setReport(res.data);
      } else {
        setErrorMsg(res.error?.message || 'خطا در واکشی مطالعه رویدادها');
      }
    } catch (err: any) {
      setErrorMsg(err.message || 'خطای غیرمنتظره در ارتباط با سامانه تحلیل رویدادها');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadReport();
  }, []);

  const getSeverityBadge = (sev: string) => {
    switch (sev) {
      case 'CRITICAL':
      case 'HIGH':
        return (
          <span className="px-2.5 py-0.5 rounded text-[11px] font-bold bg-rose-950 text-rose-300 border border-rose-800">
            🔴 شدت ریسک: بالا / بحرانی
          </span>
        );
      case 'MEDIUM':
        return (
          <span className="px-2.5 py-0.5 rounded text-[11px] font-bold bg-amber-950 text-amber-300 border border-amber-800">
            🟡 شدت ریسک: متوسط
          </span>
        );
      default:
        return (
          <span className="px-2.5 py-0.5 rounded text-[11px] font-bold bg-slate-800 text-gray-300 border border-slate-700">
            🟢 شدت ریسک: پایین
          </span>
        );
    }
  };

  return (
    <div className="space-y-6 text-gray-100 font-sans" dir="rtl">
      {/* Header Banner */}
      <div className="bg-gradient-to-r from-slate-900 via-rose-950/60 to-slate-900 p-6 rounded-2xl border border-rose-800/40 shadow-xl">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div>
            <div className="flex items-center gap-3">
              <span className="text-3xl">📅</span>
              <h1 className="text-2xl font-black text-white tracking-tight">
                مطالعه آماری رویدادها و پرچم‌های ریسک بازار (Event Study - P3 L2-3)
              </h1>
            </div>
            <p className="text-sm text-rose-200/80 mt-2 max-w-3xl leading-relaxed">
              تحلیل توصیفی رفتار گذشته بازار با محاسبه بازده غیرعادی انباشته (CAR)، تفکیک رویدادهای همپوشان و
              پرچم‌های ریسک ژئوپلیتیک/استرس‌تست منحصراً به عنوان زمینه تصمیم‌گیری بدون ورود به امتیازدهی مستقیم سهام.
            </p>
          </div>
          <div className="flex flex-col items-end gap-2 shrink-0">
            <span className="px-3 py-1 bg-rose-900/60 text-rose-300 border border-rose-700/60 rounded-lg text-xs font-semibold">
              🔒 No Direct Stock Scoring
            </span>
            <span className="px-3 py-1 bg-slate-800 text-gray-300 border border-slate-700 rounded-lg text-xs font-mono">
              Descriptive CAR Analysis
            </span>
          </div>
        </div>
      </div>

      <WarningsBanner warnings={warnings} />

      {loading && (
        <div className="p-8 text-center bg-slate-900 rounded-2xl border border-slate-800">
          <div className="w-8 h-8 border-3 border-rose-500 border-t-transparent rounded-full animate-spin mx-auto mb-3" />
          <span className="text-sm text-gray-400">در حال واکشی آمار رویدادها و پرچم‌های فعال...</span>
        </div>
      )}

      {errorMsg && (
        <div className="p-4 bg-rose-950/60 border border-rose-800 rounded-2xl text-rose-300 text-xs">
          {errorMsg}
        </div>
      )}

      {!loading && report && (
        <>
          {/* Level 3: Active Risk Flags & Stress-Test Scenarios */}
          <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-4">
            <div className="flex items-center justify-between pb-3 border-b border-slate-800">
              <div className="flex items-center gap-2">
                <span className="text-xl">🚩</span>
                <h2 className="text-base font-bold text-gray-200">
                  پرچم‌های ریسک و رژیم جاری بازار (سطح ۳ - سناریوهای استرس‌تست)
                </h2>
              </div>
              <span className="text-xs text-rose-400 font-semibold bg-rose-950/60 px-3 py-1 rounded-lg border border-rose-900">
                ⚠️ رخدادهای نادر نظامی/ژئوپلیتیک وارد امتیازدهی سهم نمی‌شوند
              </span>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              {report.active_risk_flags.map((flag) => (
                <div
                  key={flag.id}
                  className="bg-slate-950/70 p-5 rounded-xl border border-slate-800 flex flex-col justify-between space-y-3"
                >
                  <div>
                    <div className="flex items-start justify-between gap-2 mb-2">
                      <h4 className="text-sm font-bold text-white leading-snug">{flag.title}</h4>
                      {getSeverityBadge(flag.severity)}
                    </div>
                    <p className="text-xs text-gray-300 leading-relaxed bg-slate-900/80 p-3 rounded-lg border border-slate-800">
                      {flag.scenario_description}
                    </p>
                  </div>

                  <div className="pt-2 border-t border-slate-850 flex items-center justify-between text-xs">
                    <span className="text-gray-400">
                      شوک فرضی سناریو:{' '}
                      <strong className="text-rose-400 font-mono">
                        {flag.estimated_market_shock_pct}%
                      </strong>
                    </span>
                    <span className="text-purple-300 text-[11px] bg-purple-950/60 px-2 py-0.5 rounded border border-purple-900">
                      جلسه مؤثر: {flag.effective_trading_session === 'SAME_DAY' ? 'جاری' : 'جلسه بعد'}
                    </span>
                  </div>
                </div>
              ))}
            </div>
          </div>

          {/* Level 2: Historical Event Study Categories (Aggregate Descriptive Statistics) */}
          <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-4">
            <div className="flex items-center gap-2 pb-3 border-b border-slate-800">
              <span className="text-xl">📊</span>
              <h2 className="text-base font-bold text-gray-200">
                مطالعه رفتار تاریخی دسته‌بندی رویدادها (سطح ۲ - بازده غیرعادی انباشته CAR)
              </h2>
            </div>

            <div className="overflow-x-auto">
              <table className="w-full text-right text-xs">
                <thead>
                  <tr className="border-b border-slate-800 text-gray-400">
                    <th className="py-2.5 px-3">دسته‌بندی موضوعی رویداد</th>
                    <th className="py-2.5 px-3 text-center">تعداد رخدادها</th>
                    <th className="py-2.5 px-3 text-center">میانگین بازده غیرعادی (CAR)</th>
                    <th className="py-2.5 px-3 text-center">میانه بازده غیرعادی</th>
                    <th className="py-2.5 px-3 text-center">نرخ بازده مثبت (Win Rate)</th>
                    <th className="py-2.5 px-3 text-center">رویدادهای همپوشان</th>
                    <th className="py-2.5 px-3 text-center">برچسب کفایت نمونه</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800/60">
                  {report.studies.map((s) => (
                    <tr key={s.category} className="hover:bg-slate-800/40 transition">
                      <td className="py-3 px-3 font-bold text-gray-200">{s.title}</td>
                      <td className="py-3 px-3 text-center font-mono text-gray-300">{s.event_count}</td>
                      <td
                        className={`py-3 px-3 text-center font-mono font-bold ${
                          s.mean_car > 0 ? 'text-emerald-400' : 'text-rose-400'
                        }`}
                      >
                        {s.mean_car > 0 ? `+${s.mean_car.toFixed(2)}%` : `${s.mean_car.toFixed(2)}%`}
                      </td>
                      <td
                        className={`py-3 px-3 text-center font-mono ${
                          s.median_car > 0 ? 'text-emerald-300' : 'text-rose-300'
                        }`}
                      >
                        {s.median_car > 0 ? `+${s.median_car.toFixed(2)}%` : `${s.median_car.toFixed(2)}%`}
                      </td>
                      <td className="py-3 px-3 text-center font-mono text-gray-300 font-bold">
                        {s.win_rate_pct.toFixed(1)}%
                      </td>
                      <td className="py-3 px-3 text-center font-mono text-amber-300">
                        {s.overlapping_count > 0 ? `${s.overlapping_count} مورد` : '—'}
                      </td>
                      <td className="py-3 px-3 text-center">
                        {s.sample_warning ? (
                          <span className="px-2 py-0.5 bg-amber-950 text-amber-300 border border-amber-800 rounded text-[10px] font-semibold">
                            ⚠️ {s.sample_warning}
                          </span>
                        ) : (
                          <span className="px-2 py-0.5 bg-emerald-950 text-emerald-300 border border-emerald-800 rounded text-[10px] font-semibold">
                            ✓ نمونه آماری کافی
                          </span>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          {/* Recent Individual Historical Events Table */}
          <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-4">
            <div className="flex items-center gap-2 pb-3 border-b border-slate-800">
              <span className="text-xl">📜</span>
              <h2 className="text-base font-bold text-gray-200">
                نمونه رخدادهای تاریخی ثبت‌شده در پایگاه داده (Point-in-Time Events Log)
              </h2>
            </div>

            <div className="overflow-x-auto">
              <table className="w-full text-right text-xs">
                <thead>
                  <tr className="border-b border-slate-800 text-gray-400">
                    <th className="py-2.5 px-3">عنوان و شرح رویداد</th>
                    <th className="py-2.5 px-3">صنعت و نمادهای متأثر</th>
                    <th className="py-2.5 px-3 text-center">پنجره رویداد</th>
                    <th className="py-2.5 px-3 text-center">بازده غیرعادی (AR)</th>
                    <th className="py-2.5 px-3 text-center">بازده غیرعادی انباشته (CAR)</th>
                    <th className="py-2.5 px-3 text-center">معناداری آماری</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800/60">
                  {report.recent_events.map((ev) => (
                    <tr key={ev.id} className="hover:bg-slate-800/40 transition">
                      <td className="py-3 px-3">
                        <span className="text-gray-200 font-bold block">{ev.title}</span>
                        {ev.is_overlapping && (
                          <span className="text-[10px] text-amber-400 mt-0.5 inline-block">
                            (همپوشان با رویداد مجاور)
                          </span>
                        )}
                      </td>
                      <td className="py-3 px-3">
                        <span className="text-gray-400 text-[11px] block">{ev.sector}</span>
                        <div className="flex flex-wrap gap-1 mt-1">
                          {ev.affected_symbols.map((sym) => (
                            <span
                              key={sym}
                              className="px-1.5 py-0.5 bg-slate-800 text-indigo-300 rounded text-[10px] font-bold"
                            >
                              {sym}
                            </span>
                          ))}
                        </div>
                      </td>
                      <td className="py-3 px-3 text-center font-mono text-gray-300">
                        {ev.event_window_days} روزه
                      </td>
                      <td
                        className={`py-3 px-3 text-center font-mono font-bold ${
                          ev.abnormal_return_pct > 0 ? 'text-emerald-400' : 'text-rose-400'
                        }`}
                      >
                        {ev.abnormal_return_pct > 0
                          ? `+${ev.abnormal_return_pct.toFixed(2)}%`
                          : `${ev.abnormal_return_pct.toFixed(2)}%`}
                      </td>
                      <td
                        className={`py-3 px-3 text-center font-mono font-bold ${
                          ev.cumulative_abnormal_return_pct > 0 ? 'text-emerald-400' : 'text-rose-400'
                        }`}
                      >
                        {ev.cumulative_abnormal_return_pct > 0
                          ? `+${ev.cumulative_abnormal_return_pct.toFixed(2)}%`
                          : `${ev.cumulative_abnormal_return_pct.toFixed(2)}%`}
                      </td>
                      <td className="py-3 px-3 text-center">
                        {ev.is_statistically_significant ? (
                          <span className="px-2 py-0.5 bg-emerald-950 text-emerald-300 border border-emerald-800 rounded text-[10px]">
                            معنادار (p &lt; 0.05)
                          </span>
                        ) : (
                          <span className="px-2 py-0.5 bg-slate-800 text-gray-400 border border-slate-700 rounded text-[10px]">
                            غیرمعنادار آماری
                          </span>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          {/* Statutory Disclaimer Banner */}
          <div className="bg-amber-950/40 border border-amber-800/80 rounded-2xl p-4 text-xs text-amber-200/90 leading-relaxed space-y-2">
            <div className="flex items-center gap-2 font-bold text-amber-300">
              <span>⚖️</span>
              <span>سلب مسئولیت حقوقی و الزامات مطالعه رویدادها (Event Study):</span>
            </div>
            <p>{report.statutory_disclaimer}</p>
          </div>
        </>
      )}
    </div>
  );
};
