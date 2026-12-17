import React, { useState, useEffect } from 'react';
import {
  EnvelopeWarning,
  MacroIndicator,
  MacroSnapshot,
  MacroSeries,
} from '../types/envelope';
import {
  fetchMacroSnapshotIPC,
  fetchMacroHistoryIPC,
} from '../services/wailsBridge';
import { WarningsBanner } from './WarningsBanner';

export const MacroView: React.FC = () => {
  const [snapshot, setSnapshot] = useState<MacroSnapshot | null>(null);
  const [warnings, setWarnings] = useState<EnvelopeWarning[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [selectedCategory, setSelectedCategory] = useState<string>('ALL');
  const [selectedIndicator, setSelectedIndicator] = useState<MacroIndicator | null>(null);
  const [historySeries, setHistorySeries] = useState<MacroSeries | null>(null);
  const [loadingHistory, setLoadingHistory] = useState<boolean>(false);

  const loadSnapshot = async () => {
    setLoading(true);
    setErrorMsg(null);
    try {
      const res = await fetchMacroSnapshotIPC();
      setWarnings(res.warnings || []);
      if (res.status === 'success' && res.data) {
        setSnapshot(res.data);
        if ((res.data.indicators?.length || 0) > 0 && !selectedIndicator) {
          const first = res.data.indicators[0];
          setSelectedIndicator(first);
          loadHistory(first.id);
        }
      } else {
        setErrorMsg(res.error?.message || 'خطا در واکشی متغیرهای کلان');
      }
    } catch (err: any) {
      setErrorMsg(err.message || 'خطای غیرمنتظره در ارتباط با سامانه داده‌های کلان');
    } finally {
      setLoading(false);
    }
  };

  const loadHistory = async (indicatorId: string) => {
    setLoadingHistory(true);
    try {
      const res = await fetchMacroHistoryIPC(indicatorId, 20);
      if (res.status === 'success' && res.data) {
        setHistorySeries(res.data);
      }
    } catch (e) {
      console.error('Failed to load macro history:', e);
    } finally {
      setLoadingHistory(false);
    }
  };

  const handleSelectIndicator = (ind: MacroIndicator) => {
    setSelectedIndicator(ind);
    loadHistory(ind.id);
  };

  useEffect(() => {
    loadSnapshot();
  }, []);

  const categories: { key: string; label: string; icon: string }[] = [
    { key: 'ALL', label: 'همه شاخص‌ها', icon: '📊' },
    { key: 'CURRENCY', label: 'ارز و دلار', icon: '💵' },
    { key: 'GOLD', label: 'طلا و مسکوکات', icon: '🪙' },
    { key: 'ENERGY', label: 'نفت و انرژی', icon: '🛢️' },
    { key: 'METALS', label: 'فلزات اساسی جهانی', icon: '🧱' },
    { key: 'PETROCHEM', label: 'محصولات پتروشیمی', icon: '🧪' },
    { key: 'RATES', label: 'نرخ‌های بهره', icon: '🏛️' },
    { key: 'INFLATION', label: 'تورم و شاخص بهای کالا', icon: '📈' },
  ];

  const filteredIndicators = snapshot
    ? snapshot.indicators.filter((ind) =>
        selectedCategory === 'ALL' ? true : ind.category === selectedCategory
      )
    : [];

  const formatNumber = (val: number) => {
    if (val >= 10_000_000) return (val / 10).toLocaleString('fa-IR') + ' تومان';
    if (val >= 1000) return val.toLocaleString('fa-IR');
    return val.toFixed(2);
  };

  return (
    <div className="space-y-6 text-gray-100 font-sans" dir="rtl">
      {/* Header Banner */}
      <div className="bg-gradient-to-r from-slate-900 via-sky-950 to-slate-900 p-6 rounded-2xl border border-sky-800/40 shadow-xl">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div>
            <div className="flex items-center gap-3">
              <span className="text-3xl">🌐</span>
              <h1 className="text-2xl font-black text-white tracking-tight">
                شاخص‌های کلان اقتصادی و متغیرهای عددی (P3 Level 1)
              </h1>
            </div>
            <p className="text-sm text-sky-200/80 mt-2 max-w-3xl leading-relaxed">
              جمع‌آوری داده‌های عددی رسمی و با زمان انتشار دقیق (دلار آزاد و نیما، نفت برنت، طلای جهانی،
              سکه امامی، مس LME، اوره جهانی، نرخ سود بین‌بانکی و تورم) به عنوان ویژگی‌های کاندید در آزمایشگاه روش.
            </p>
          </div>
          <div className="flex flex-col items-end gap-2 shrink-0">
            <span className="px-3 py-1 bg-sky-900/60 text-sky-300 border border-sky-700/60 rounded-lg text-xs font-semibold">
              ⏱️ Point-in-Time Verified
            </span>
            <span className="px-3 py-1 bg-amber-900/40 text-amber-300 border border-amber-800/60 rounded-lg text-xs font-mono">
              Candidate Features Only
            </span>
          </div>
        </div>
      </div>

      {/* Category Navigation Pills */}
      <WarningsBanner warnings={warnings} />
      <div className="flex items-center gap-2 overflow-x-auto pb-2 scrollbar-thin">
        {categories.map((c) => (
          <button
            key={c.key}
            onClick={() => setSelectedCategory(c.key)}
            className={`px-4 py-2 rounded-xl text-xs font-bold transition whitespace-nowrap flex items-center gap-2 border ${
              selectedCategory === c.key
                ? 'bg-sky-600 text-white border-sky-500 shadow-md'
                : 'bg-slate-900 text-gray-400 border-slate-800 hover:border-slate-700 hover:text-gray-200'
            }`}
          >
            <span>{c.icon}</span>
            <span>{c.label}</span>
          </button>
        ))}
      </div>

      {loading && (
        <div className="p-8 text-center bg-slate-900 rounded-2xl border border-slate-800">
          <div className="w-8 h-8 border-3 border-sky-500 border-t-transparent rounded-full animate-spin mx-auto mb-3" />
          <span className="text-sm text-gray-400">در حال واکشی متغیرهای کلان و اعتبارسنجی منابع...</span>
        </div>
      )}

      {errorMsg && (
        <div className="p-4 bg-rose-950/60 border border-rose-800 rounded-2xl text-rose-300 text-xs">
          {errorMsg}
        </div>
      )}

      {!loading && snapshot && (
        <>
          {/* Indicators Grid */}
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {filteredIndicators.map((ind) => {
              const isSelected = selectedIndicator?.id === ind.id;
              const isPositive = ind.change_pct > 0;
              const isZero = ind.change_pct === 0;

              return (
                <div
                  key={ind.id}
                  onClick={() => handleSelectIndicator(ind)}
                  className={`p-5 rounded-2xl border cursor-pointer transition relative flex flex-col justify-between ${
                    isSelected
                      ? 'bg-slate-800/90 border-sky-500 shadow-lg ring-1 ring-sky-500'
                      : 'bg-slate-900/80 border-slate-800 hover:border-slate-700 hover:bg-slate-850'
                  }`}
                >
                  <div>
                    <div className="flex items-start justify-between gap-2 mb-2">
                      <div>
                        <span className="text-xs font-bold text-gray-400 block">{ind.category}</span>
                        <h3 className="text-base font-bold text-white mt-0.5">{ind.name}</h3>
                      </div>
                      <span
                        className={`px-2.5 py-1 rounded-lg text-xs font-mono font-bold ${
                          isZero
                            ? 'bg-gray-800 text-gray-300'
                            : isPositive
                            ? 'bg-emerald-950 text-emerald-300 border border-emerald-800'
                            : 'bg-rose-950 text-rose-300 border border-rose-800'
                        }`}
                      >
                        {isPositive ? `+${ind.change_pct}%` : `${ind.change_pct}%`}
                      </span>
                    </div>

                    <div className="my-3 flex items-baseline gap-2">
                      <span className="text-2xl font-black text-gray-100 font-mono">
                        {formatNumber(ind.value)}
                      </span>
                      <span className="text-xs text-gray-400">{ind.unit}</span>
                    </div>

                    {ind.notes && (
                      <p className="text-xs text-gray-400 line-clamp-2 leading-relaxed mb-3">
                        {ind.notes}
                      </p>
                    )}
                  </div>

                  <div className="pt-3 border-t border-slate-800/80 space-y-2 text-[11px]">
                    <div className="flex items-center justify-between text-gray-400">
                      <span>منبع رسمی:</span>
                      <span className="text-gray-300 font-medium">{ind.source}</span>
                    </div>
                    <div className="flex items-center justify-between text-gray-400">
                      <span>جلسه معاملاتی مؤثر:</span>
                      {ind.trading_session_effective === 'SAME_DAY' ? (
                        <span className="text-emerald-400 font-semibold">همان روز (قبل از ۱۲:۳۰)</span>
                      ) : (
                        <span className="text-purple-400 font-semibold">جلسه بعدی (پس از ۱۲:۳۰)</span>
                      )}
                    </div>
                    <div className="flex items-center justify-between text-gray-400">
                      <span>کلید ویژگی کاندید:</span>
                      <span className="font-mono text-sky-400 bg-sky-950/60 px-1.5 py-0.5 rounded border border-sky-900/60">
                        #{ind.feature_candidate_key}
                      </span>
                    </div>
                  </div>
                </div>
              );
            })}
          </div>

          {/* Selected Indicator History & Point-in-Time Verification */}
          {selectedIndicator && (
            <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-4">
              <div className="flex flex-col sm:flex-row sm:items-center justify-between pb-3 border-b border-slate-800 gap-2">
                <div className="flex items-center gap-3">
                  <span className="text-2xl">📈</span>
                  <div>
                    <h3 className="text-base font-bold text-white">
                      تاریخچه و نقاط مشاهده: {selectedIndicator.name}
                    </h3>
                    <span className="text-xs text-gray-400">
                      شناسه شاخص: <code className="font-mono text-sky-400">{selectedIndicator.id}</code> | واحد:{' '}
                      {selectedIndicator.unit}
                    </span>
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  <span className="px-3 py-1 bg-emerald-950/60 text-emerald-300 border border-emerald-800 rounded-lg text-xs font-semibold">
                    منبع فعال: {selectedIndicator.source}
                  </span>
                </div>
              </div>

              {loadingHistory && (
                <div className="p-6 text-center text-xs text-gray-400">در حال دریافت داده‌های تاریخی...</div>
              )}

              {!loadingHistory && historySeries && (
                <div className="overflow-x-auto">
                  <table className="w-full text-right text-xs">
                    <thead>
                      <tr className="border-b border-slate-800 text-gray-400">
                        <th className="py-2.5 px-3">تاریخ مشاهده</th>
                        <th className="py-2.5 px-3 text-center">مقدار متغیر</th>
                        <th className="py-2.5 px-3 text-center">درصد تغییر روزانه</th>
                        <th className="py-2.5 px-3 text-center">وضعیت نسبت به روز قبل</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-800/60 font-mono">
                      {historySeries.points.map((pt, idx) => (
                        <tr key={idx} className="hover:bg-slate-800/40 transition">
                          <td className="py-2.5 px-3 text-gray-300">{pt.date}</td>
                          <td className="py-2.5 px-3 text-center font-bold text-gray-200">
                            {formatNumber(pt.value)}
                          </td>
                          <td
                            className={`py-2.5 px-3 text-center font-bold ${
                              pt.change_pct > 0
                                ? 'text-emerald-400'
                                : pt.change_pct < 0
                                ? 'text-rose-400'
                                : 'text-gray-400'
                            }`}
                          >
                            {pt.change_pct > 0 ? `+${pt.change_pct.toFixed(2)}%` : `${pt.change_pct.toFixed(2)}%`}
                          </td>
                          <td className="py-2.5 px-3 text-center">
                            {pt.change_pct > 0 ? (
                              <span className="text-emerald-400">▲ صعودی</span>
                            ) : pt.change_pct < 0 ? (
                              <span className="text-rose-400">▼ نزولی</span>
                            ) : (
                              <span className="text-gray-400">➖ بدون تغییر</span>
                            )}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          )}

          {/* Candidate Feature Catalog Card */}
          <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-4">
            <div className="flex items-center gap-2 pb-3 border-b border-slate-800">
              <span className="text-lg">🧪</span>
              <h3 className="text-base font-bold text-gray-200">
                ویژگی‌های کاندید در دسترس برای آزمایشگاه فرمول و پژوهش (Candidate Features)
              </h3>
            </div>
            <p className="text-xs text-gray-400 leading-relaxed">
              متغیرهای زیر با پیشوند <code className="text-sky-300">macro_</code> در موتور محاسبات فرمول و
              آزمایشگاه پژوهش در دسترس هستند. این متغیرها به عنوان مؤلفه‌های مدل‌سازی همبستگی‌های خردبازار
              عمل می‌کنند:
            </p>
            <div className="flex flex-wrap gap-2 pt-1">
              {snapshot.candidate_feature_keys.map((k) => (
                <span
                  key={k}
                  className="px-3 py-1.5 bg-slate-800/80 text-sky-300 border border-sky-800/50 rounded-xl text-xs font-mono font-semibold"
                >
                  #{k}
                </span>
              ))}
            </div>
          </div>

          {/* Statutory Disclaimer Banner */}
          <div className="bg-amber-950/40 border border-amber-800/80 rounded-2xl p-4 text-xs text-amber-200/90 leading-relaxed space-y-2">
            <div className="flex items-center gap-2 font-bold text-amber-300">
              <span>⚖️</span>
              <span>سلب مسئولیت قانونی و الزامات استخراج متغیرهای کلان:</span>
            </div>
            <p>{snapshot.statutory_disclaimer}</p>
          </div>
        </>
      )}
    </div>
  );
};
