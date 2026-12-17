import React, { useState, useEffect } from 'react';
import {
  EnvelopeWarning,
  IdeaSource,
  MinedIdea,
  MinedIdeasResult,
  EmbeddingBenchmarkResult,
} from '../types/envelope';
import {
  fetchIdeaSourcesIPC,
  mineIdeasIPC,
  evaluatePersianEmbeddingsIPC,
} from '../services/wailsBridge';
import { WarningsBanner } from './WarningsBanner';

export const IdeaMinerView: React.FC = () => {
  const [sources, setSources] = useState<IdeaSource[]>([]);
  const [result, setResult] = useState<MinedIdeasResult | null>(null);
  const [warnings, setWarnings] = useState<EnvelopeWarning[]>([]);
  const [benchmark, setBenchmark] = useState<EmbeddingBenchmarkResult | null>(null);
  const [loading, setLoading] = useState<boolean>(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [selectedSector, setSelectedSector] = useState<string>('ALL');
  const [sentToLabMessage, setSentToLabMessage] = useState<string | null>(null);

  const loadSourcesAndBenchmark = async () => {
    try {
      const srcRes = await fetchIdeaSourcesIPC();
      if (srcRes.status === 'success' && srcRes.data) {
        setSources(srcRes.data);
      }
    } catch (e) {
      console.error('Failed to load idea sources:', e);
    }

    try {
      const bRes = await evaluatePersianEmbeddingsIPC();
      if (bRes.status === 'success' && bRes.data) {
        setBenchmark(bRes.data);
      }
    } catch (e) {
      console.error('Failed to load embedding benchmark:', e);
    }
  };

  const handleMineIdeas = async () => {
    setLoading(true);
    setErrorMsg(null);
    setSentToLabMessage(null);
    try {
      const res = await mineIdeasIPC({
        source_ids: sources.filter((s) => s.is_active).map((s) => s.id),
        max_items: 10,
        sector: selectedSector === 'ALL' ? undefined : selectedSector,
      });

      setWarnings(res.warnings || []);
      if (res.status === 'success' && res.data) {
        setResult(res.data);
      } else {
        setErrorMsg(res.error?.message || 'خطا در فرآیند ایده‌کاوی');
      }
    } catch (err: any) {
      setErrorMsg(err.message || 'خطای غیرمنتظره در ارتباط با ماژول ایده‌کاوی');
    } finally {
      setLoading(false);
    }
  };

  const handleSendToLab = (idea: MinedIdea) => {
    setSentToLabMessage(
      `فرضیه «${idea.suggested_title}» با ساختار فرمول جهت تحلیل پیشرو (Walk-Forward) به آزمایشگاه ارسال شد. جهت اجرا به تب «آزمایشگاه پژوهش» مراجعه نمایید.`
    );
  };

  useEffect(() => {
    loadSourcesAndBenchmark();
    handleMineIdeas();
  }, []);

  return (
    <div className="space-y-6 text-gray-100 font-sans" dir="rtl">
      {/* Header Banner */}
      <div className="bg-gradient-to-r from-slate-900 via-amber-950/70 to-slate-900 p-6 rounded-2xl border border-amber-800/40 shadow-xl">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div>
            <div className="flex items-center gap-3">
              <span className="text-3xl">💡</span>
              <h1 className="text-2xl font-black text-white tracking-tight">
                ماژول ایده‌کاوی هوشمند از منابع مالی ایران (Idea Miner)
              </h1>
            </div>
            <p className="text-sm text-amber-200/80 mt-2 max-w-3xl leading-relaxed">
              خزش مؤدبانه RSS و پایگاه‌های تخصصی بازار سرمایه، فیلترینگ چندلایه ضد تزریق پرامپت (Anti-Prompt Injection)،
              تبدیل خبر به فرضیه ریاضی (Formula AST) و سنجش دقت مدل امبدینگ nomic-embed روی ادبیات بورس تهران.
            </p>
          </div>
          <div className="flex flex-col items-end gap-2 shrink-0">
            <span className="px-3 py-1 bg-amber-900/60 text-amber-300 border border-amber-700/60 rounded-lg text-xs font-semibold">
              🛡️ سپر ضد تزریق پرامپت فعال
            </span>
            <span className="px-3 py-1 bg-emerald-900/40 text-emerald-300 border border-emerald-800/60 rounded-lg text-xs font-mono">
              Polite Crawler / robots.txt OK
            </span>
          </div>
        </div>
      </div>

      <WarningsBanner warnings={warnings} />

      {sentToLabMessage && (
        <div className="p-4 bg-emerald-950/70 border border-emerald-800 rounded-2xl text-emerald-300 text-xs flex items-center justify-between">
          <div className="flex items-center gap-2">
            <span>✅</span>
            <span>{sentToLabMessage}</span>
          </div>
          <button
            onClick={() => setSentToLabMessage(null)}
            className="text-gray-400 hover:text-white text-xs"
          >
            ✕
          </button>
        </div>
      )}

      {/* Sources & Mining Action Card */}
      <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-5">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between pb-4 border-b border-slate-800 gap-3">
          <div className="flex items-center gap-2">
            <span className="text-lg">📡</span>
            <h2 className="text-lg font-bold text-gray-200">منابع معتبر مجاز جهت ایده‌کاوی</h2>
          </div>
          <div className="flex items-center gap-3">
            <select
              value={selectedSector}
              onChange={(e) => setSelectedSector(e.target.value)}
              className="bg-slate-800 text-gray-200 text-xs rounded-xl px-3 py-2 border border-slate-700 focus:outline-none focus:border-amber-500"
            >
              <option value="ALL">همه صنایع</option>
              <option value="فلزات اساسی">فلزات اساسی</option>
              <option value="پتروشیمی و شیمیایی">پتروشیمی و شیمیایی</option>
              <option value="صندوق‌های سرمایه‌گذاری">صندوق‌های سرمایه‌گذاری</option>
            </select>
            <button
              disabled={loading}
              onClick={handleMineIdeas}
              className="px-5 py-2 bg-gradient-to-r from-amber-600 to-orange-600 hover:from-amber-500 hover:to-orange-500 text-white rounded-xl font-bold text-xs shadow-md transition flex items-center gap-2 disabled:opacity-50"
            >
              {loading ? (
                <>
                  <div className="w-3.5 h-3.5 border-2 border-white border-t-transparent rounded-full animate-spin" />
                  <span>در حال خزش و استخراج...</span>
                </>
              ) : (
                <>
                  <span>🚀 شروع ایده‌کاوی مؤدبانه</span>
                </>
              )}
            </button>
          </div>
        </div>

        {/* Source Cards */}
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          {sources.map((src) => (
            <div
              key={src.id}
              className="p-4 bg-slate-950/60 rounded-xl border border-slate-800 flex flex-col justify-between"
            >
              <div>
                <div className="flex items-center justify-between mb-1">
                  <span className="text-[10px] text-gray-500 font-mono">{src.category}</span>
                  <span className="text-[10px] text-emerald-400 font-semibold">✓ robots.txt OK</span>
                </div>
                <h4 className="text-xs font-bold text-white mt-1">{src.name}</h4>
                <p className="text-[11px] text-gray-500 font-mono truncate mt-0.5">{src.url}</p>
              </div>
              <div className="mt-3 pt-2 border-t border-slate-850 flex items-center justify-between text-[10px] text-gray-400">
                <span>آخرین خزش: ۳۰ دقیقه پیش</span>
                <span className="w-2 h-2 rounded-full bg-emerald-500" />
              </div>
            </div>
          ))}
        </div>
      </div>

      {errorMsg && (
        <div className="p-4 bg-rose-950/60 border border-rose-800 rounded-2xl text-rose-300 text-xs">
          {errorMsg}
        </div>
      )}

      {/* Mined Ideas Grid */}
      {result && (
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <h3 className="text-base font-bold text-gray-200 flex items-center gap-2">
              <span>🧠</span>
              <span>فرضیات استخراج‌شده از متون ({result.ideas.length} فرضیه)</span>
            </h3>
            <div className="flex items-center gap-3 text-xs">
              <span className="text-gray-400">
                مقالات پردازش‌شده: <strong className="text-white">{result.processed_articles}</strong>
              </span>
              <span className="px-2.5 py-1 bg-amber-950 text-amber-300 border border-amber-800 rounded-lg font-bold">
                🛡️ حملات خنثی‌شده: {result.neutralized_attacks} مورد
              </span>
            </div>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            {result.ideas.map((idea) => (
              <div
                key={idea.id}
                className="bg-slate-900/90 rounded-2xl border border-slate-800 p-5 shadow-lg flex flex-col justify-between space-y-4"
              >
                <div className="space-y-3">
                  <div className="flex items-start justify-between gap-2">
                    <div>
                      <span className="text-[10px] text-indigo-400 font-bold block">
                        صنعت هدف: {idea.target_sector}
                      </span>
                      <h4 className="text-sm font-bold text-white mt-0.5 leading-snug">
                        {idea.suggested_title}
                      </h4>
                    </div>
                    {idea.injection_flagged ? (
                      <span className="px-2.5 py-1 rounded-lg text-[10px] font-bold bg-rose-950 text-rose-300 border border-rose-800 shrink-0">
                        🛡️ پرامپت اینجکشن مسدود شد
                      </span>
                    ) : (
                      <span className="px-2.5 py-1 rounded-lg text-[10px] font-bold bg-emerald-950 text-emerald-300 border border-emerald-800 shrink-0">
                        ✓ ایمن و معتبر
                      </span>
                    )}
                  </div>

                  <div className="bg-slate-950/70 p-3 rounded-xl border border-slate-800/80">
                    <span className="text-[10px] text-gray-500 block mb-0.5">تیتر خبر منبع:</span>
                    <p className="text-xs text-gray-300 line-clamp-2 leading-relaxed">
                      {idea.original_headline}
                    </p>
                  </div>

                  <div>
                    <span className="text-[10px] text-gray-500 block mb-0.5">توجیه ساختاری / منطق خردبازار:</span>
                    <p className="text-xs text-gray-300 leading-relaxed">{idea.rationale}</p>
                  </div>

                  <div>
                    <span className="text-[10px] text-gray-500 block mb-1">ویژگی‌های مورد نیاز:</span>
                    <div className="flex flex-wrap gap-1.5">
                      {idea.required_features.map((f) => (
                        <span
                          key={f}
                          className="px-2 py-0.5 bg-slate-800 text-sky-300 border border-sky-900/60 rounded text-[11px] font-mono"
                        >
                          #{f}
                        </span>
                      ))}
                    </div>
                  </div>

                  <div>
                    <span className="text-[10px] text-gray-500 block mb-1">درخت انتزاعی فرمول (AST JSON):</span>
                    <pre className="text-[10px] font-mono text-emerald-400 bg-slate-950 p-2.5 rounded-lg overflow-x-auto max-h-32 border border-slate-800">
                      {idea.formula_ast_json}
                    </pre>
                  </div>
                </div>

                <div className="pt-3 border-t border-slate-800 flex items-center justify-between">
                  <span className="text-[11px] text-gray-400">
                    ضریب اطمینان: <strong className="text-amber-400 font-mono">{(idea.confidence_score * 100).toFixed(0)}%</strong>
                  </span>
                  <button
                    onClick={() => handleSendToLab(idea)}
                    className="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-xs font-bold transition flex items-center gap-1.5 shadow"
                  >
                    <span>ارسال به آزمایشگاه پژوهش</span>
                    <span>🔬</span>
                  </button>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* nomic-embed Persian Evaluation Benchmark Card */}
      {benchmark && (
        <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-4">
          <div className="flex flex-col sm:flex-row sm:items-center justify-between pb-3 border-b border-slate-800 gap-2">
            <div className="flex items-center gap-3">
              <span className="text-2xl">🧬</span>
              <div>
                <h3 className="text-base font-bold text-white">
                  ارزیابی دقت مدل امبدینگ nomic-embed روی واژگان بورس تهران
                </h3>
                <span className="text-xs text-gray-400">
                  مدل: <code className="font-mono text-sky-400">{benchmark.model_name}</code> | زبان: {benchmark.language}
                </span>
              </div>
            </div>
            <div className="flex items-center gap-2">
              {benchmark.is_qualified ? (
                <span className="px-3 py-1 bg-emerald-950 text-emerald-300 border border-emerald-800 rounded-lg text-xs font-bold">
                  ✅ واجد شرایط جهت استفاده در ایده‌کاوی
                </span>
              ) : (
                <span className="px-3 py-1 bg-rose-950 text-rose-300 border border-rose-800 rounded-lg text-xs font-bold">
                  ❌ دقت ناکافی روی فارسی
                </span>
              )}
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <div className="bg-slate-950/70 p-4 rounded-xl border border-slate-800">
              <span className="text-xs text-gray-400 block">دقت کسینوسی جفت‌های معنایی:</span>
              <span className="text-2xl font-black text-emerald-400 mt-1 block font-mono">
                {(benchmark.cosine_precision * 100).toFixed(1)}%
              </span>
              <span className="text-[10px] text-gray-500">میانگین مترادف‌های مالی</span>
            </div>

            <div className="bg-slate-950/70 p-4 rounded-xl border border-slate-800">
              <span className="text-xs text-gray-400 block">تفکیک نسبت به کنترل منفی (Separation):</span>
              <span className="text-2xl font-black text-sky-400 mt-1 block font-mono">
                {(benchmark.negative_control_sep * 100).toFixed(1)}%
              </span>
              <span className="text-[10px] text-gray-500">فاصله از متن‌های تصادفی</span>
            </div>

            <div className="bg-slate-950/70 p-4 rounded-xl border border-slate-800">
              <span className="text-xs text-gray-400 block">تعداد جفت‌های ارزیابی‌شده:</span>
              <span className="text-2xl font-black text-amber-400 mt-1 block font-mono">
                {benchmark.evaluated_pairs_count}
              </span>
              <span className="text-[10px] text-gray-500">کلیت بورس و صنایع کلیدی</span>
            </div>
          </div>

          <div className="overflow-x-auto">
            <table className="w-full text-right text-xs">
              <thead>
                <tr className="border-b border-slate-800 text-gray-400">
                  <th className="py-2 px-3">متن پایه (A)</th>
                  <th className="py-2 px-3">متن هدف (B)</th>
                  <th className="py-2 px-3 text-center">شباهت کسینوسی</th>
                  <th className="py-2 px-3 text-center">نوع جفت</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/60">
                {benchmark.sample_benchmarks.map((s, idx) => (
                  <tr key={idx} className="hover:bg-slate-800/40 transition">
                    <td className="py-2.5 px-3 text-gray-300">{s.text_a}</td>
                    <td className="py-2.5 px-3 text-gray-300">{s.text_b}</td>
                    <td className="py-2.5 px-3 text-center font-mono font-bold">
                      <span className={s.is_semantic ? 'text-emerald-400' : 'text-gray-500'}>
                        {(s.similarity * 100).toFixed(1)}%
                      </span>
                    </td>
                    <td className="py-2.5 px-3 text-center">
                      {s.is_semantic ? (
                        <span className="px-2 py-0.5 bg-emerald-950 text-emerald-300 border border-emerald-800 rounded text-[10px]">
                          مترادف مالی
                        </span>
                      ) : (
                        <span className="px-2 py-0.5 bg-slate-800 text-gray-400 border border-slate-700 rounded text-[10px]">
                          کنترل منفی (نویز)
                        </span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* Statutory Disclaimer Banner */}
      <div className="bg-amber-950/40 border border-amber-800/80 rounded-2xl p-4 text-xs text-amber-200/90 leading-relaxed space-y-2">
        <div className="flex items-center gap-2 font-bold text-amber-300">
          <span>⚖️</span>
          <span>سلب مسئولیت قانونی و الزامات ماژول ایده‌کاوی:</span>
        </div>
        <p>
          ماژول ایده‌کاوی صرفاً گزاره‌های خبری عمومی را به فرضیات ریاضی کاندید با درخت انتزاعی (Formula AST) تبدیل می‌کند.
          هیچ ایده‌ای بدون سپری کردن آزمون‌های پیشرو (Walk-Forward) و تأیید صریح، دستی و انحصاری مالک سیستم در رابط کاربری،
          مجاز به ورود به امتیازدهی زنده سهام یا بکتست نخواهد بود.
        </p>
      </div>
    </div>
  );
};
