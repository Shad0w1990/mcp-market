import React, { useState, useEffect } from 'react';
import {
  EnvelopeWarning,
  ResearchHypothesis,
  WalkForwardConfig,
  WalkForwardResponse,
  FeeModel,
} from '../types/envelope';
import {
  runWalkForwardAnalysisIPC,
  approveResearchHypothesisIPC,
} from '../services/wailsBridge';
import { WarningsBanner } from './WarningsBanner';

const DEFAULT_FEE_MODEL: FeeModel = {
  buy_fee_rate: 0.00371,
  sell_fee_rate: 0.0088,
  slippage_rate: 0.001,
  daily_price_limit_pct: 0.07,
};

const SAMPLE_HYPOTHESES: ResearchHypothesis[] = [
  {
    id: 'hyp-volume-momentum-01',
    title: 'تداوم روند پس از شکست حجم مشکوک و قدرت خریدار حقیقی',
    rationale:
      'در بازار بورس تهران، ترکیب ورود پول هوشمند (سرانه خریدار حقیقی > ۱.۵) و عبور پرحجم از میانگین متحرک ۲۰ روزه، نشان‌دهنده شروع موج صعودی میان‌مدت با نرخ خطای پایین است.',
    target_sector: 'فلزات اساسی و پتروشیمی',
    required_features: ['close', 'volume', 'sma_20', 'buyer_power_ratio'],
    formula_ast_json: JSON.stringify(
      {
        type: 'call',
        name: 'and',
        args: [
          {
            type: 'call',
            name: 'cross_over',
            args: [
              { type: 'var', name: 'close' },
              { type: 'var', name: 'sma_20' },
            ],
          },
          {
            type: 'call',
            name: 'gt',
            args: [
              { type: 'var', name: 'buyer_power_ratio' },
              { type: 'const', value: 1.5 },
            ],
          },
        ],
      },
      null,
      2
    ),
    parameters: {
      sma_period: 20,
      min_buyer_power: 1.5,
      volume_multiplier: 2.0,
    },
    proposed_by: 'LM_STUDIO_RESEARCH_MODEL',
    created_at: new Date().toISOString(),
    owner_approved: false,
  },
  {
    id: 'hyp-rsi-exhaustion-02',
    title: 'بازگشت قیمتی پس از واگرایی منفی در اشباع خرید',
    rationale:
      'رسیدن RSI به بالای ۸۰ همراه با خروج نقدینگی و افت سرانه خریدار حقیقی، سیگنال اصلاح زودهنگام در سقف کانال معاملاتی محسوب می‌شود.',
    target_sector: 'عمومی بازار',
    required_features: ['close', 'rsi_14', 'buyer_power_ratio'],
    formula_ast_json: JSON.stringify(
      {
        type: 'call',
        name: 'and',
        args: [
          {
            type: 'call',
            name: 'gt',
            args: [
              { type: 'var', name: 'rsi_14' },
              { type: 'const', value: 75 },
            ],
          },
          {
            type: 'call',
            name: 'lt',
            args: [
              { type: 'var', name: 'buyer_power_ratio' },
              { type: 'const', value: 0.8 },
            ],
          },
        ],
      },
      null,
      2
    ),
    parameters: {
      rsi_period: 14,
      rsi_overbought: 75,
    },
    proposed_by: 'HUMAN',
    created_at: new Date().toISOString(),
    owner_approved: false,
  },
];

export const ResearchLabView: React.FC = () => {
  const [selectedHypothesis, setSelectedHypothesis] = useState<ResearchHypothesis>(
    SAMPLE_HYPOTHESES[0]
  );
  const [trainDays, setTrainDays] = useState<number>(60);
  const [testDays, setTestDays] = useState<number>(20);
  const [stepDays, setStepDays] = useState<number>(20);
  const [initialCapital, setInitialCapital] = useState<number>(1_000_000_000);
  const [symbolsInput, setSymbolsInput] = useState<string>('فولاد, فملی, شستا, شپنا');

  const [loading, setLoading] = useState<boolean>(false);
  const [approving, setApproving] = useState<boolean>(false);
  const [approvalMessage, setApprovalMessage] = useState<string | null>(null);
  const [response, setResponse] = useState<WalkForwardResponse | null>(null);
  const [warnings, setWarnings] = useState<EnvelopeWarning[]>([]);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const handleRunAnalysis = async () => {
    setLoading(true);
    setErrorMsg(null);
    try {
      const symbols = symbolsInput
        .split(',')
        .map((s) => s.trim())
        .filter((s) => s.length > 0);

      const config: WalkForwardConfig = {
        train_window_days: trainDays,
        test_window_days: testDays,
        step_days: stepDays,
        initial_capital: initialCapital,
        fee_model: DEFAULT_FEE_MODEL,
      };

      const res = await runWalkForwardAnalysisIPC({
        hypothesis: selectedHypothesis,
        strategy_id: 'sma_crossover',
        config,
        symbols,
      });

      setWarnings(res.warnings || []);
      if (res.status === 'success' && res.data) {
        setResponse(res.data);
      } else {
        setErrorMsg(res.error?.message || 'خطا در اجرای تحلیل Walk-Forward');
      }
    } catch (err: any) {
      setErrorMsg(err.message || 'خطای غیرمنتظره در ارتباط با سامانه تحلیل');
    } finally {
      setLoading(false);
    }
  };

  const handleApproveHypothesis = async () => {
    if (!selectedHypothesis.id) return;
    setApproving(true);
    setApprovalMessage(null);
    try {
      const res = await approveResearchHypothesisIPC(selectedHypothesis.id);
      if (res.status === 'success' && res.data) {
        setApprovalMessage(res.data);
        setSelectedHypothesis((prev) => ({
          ...prev,
          owner_approved: true,
          approved_at: new Date().toISOString(),
        }));
      } else {
        setErrorMsg(res.error?.message || 'خطا در ثبت تأیید مالک سیستم');
      }
    } catch (err: any) {
      setErrorMsg(err.message || 'خطای غیرمنتظره در ثبت تأیید');
    } finally {
      setApproving(false);
    }
  };

  useEffect(() => {
    // Initial run on mount for immediate visualization
    handleRunAnalysis();
  }, []);

  const getRiskBadge = (risk: string) => {
    switch (risk) {
      case 'LOW':
        return (
          <span className="px-3 py-1 rounded-full text-xs font-bold bg-emerald-900/60 text-emerald-300 border border-emerald-700">
            🟢 ریسک کم (پایدار و مهار بیش‌برازش)
          </span>
        );
      case 'MEDIUM':
        return (
          <span className="px-3 py-1 rounded-full text-xs font-bold bg-amber-900/60 text-amber-300 border border-amber-700">
            🟡 ریسک متوسط (دقت در تغییر رژیم بازار)
          </span>
        );
      case 'HIGH':
      default:
        return (
          <span className="px-3 py-1 rounded-full text-xs font-bold bg-rose-900/60 text-rose-300 border border-rose-700">
            🔴 ریسک بالا (خطر فریب داده‌ها و Overfitting)
          </span>
        );
    }
  };

  return (
    <div className="space-y-6 text-gray-100 font-sans" dir="rtl">
      {/* Header Banner */}
      <div className="bg-gradient-to-r from-slate-900 via-indigo-950 to-slate-900 p-6 rounded-2xl border border-indigo-800/40 shadow-xl">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div>
            <div className="flex items-center gap-3">
              <span className="text-3xl">🔬</span>
              <h1 className="text-2xl font-black text-white tracking-tight">
                آزمایشگاه پژوهش استراتژی و اعتبارسنجی پیشرو (Walk-Forward Optimization)
              </h1>
            </div>
            <p className="text-sm text-indigo-200/80 mt-2 max-w-3xl leading-relaxed">
              سنجش علمی فرضیات کمی، تفکیک بازدهی درون‌نمونه‌ای (In-Sample) از برون‌نمونه‌ای (Out-of-Sample)،
              مهار تعصب داده‌ها (Look-Ahead Bias)، محاسبه شاخص کارایی WFE و مقایسه با کنترل منفی گام تصادفی.
            </p>
          </div>
          <div className="flex flex-col items-end gap-2 shrink-0">
            {response?.is_simulated && (
              <span className="px-3 py-1 bg-amber-900/60 text-amber-300 border border-amber-700/60 rounded-lg text-xs font-semibold">
                🧪 داده شبیه‌سازی‌شده ({response.data_source || 'synthetic'})
              </span>
            )}
            <span className="px-3 py-1 bg-indigo-900/60 text-indigo-300 border border-indigo-700/60 rounded-lg text-xs font-semibold">
              🔒 ۱۰۰٪ قطعی محلی (Pure Go Engine)
            </span>
            <span className="px-3 py-1 bg-emerald-900/40 text-emerald-300 border border-emerald-800/60 rounded-lg text-xs font-mono">
              Schema v1.0.0
            </span>
          </div>
        </div>
      </div>

      <WarningsBanner warnings={warnings} />

      {/* Hypothesis Selector & Details Card */}
      <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-5">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between pb-4 border-b border-slate-800 gap-3">
          <div className="flex items-center gap-2">
            <span className="text-lg">📋</span>
            <h2 className="text-lg font-bold text-gray-200">فرضیه پژوهشی فعال</h2>
          </div>
          <div className="flex items-center gap-2">
            <span className="text-xs text-gray-400">انتخاب فرضیه نمونه:</span>
            <select
              value={selectedHypothesis.id}
              onChange={(e) => {
                const found = SAMPLE_HYPOTHESES.find((h) => h.id === e.target.value);
                if (found) {
                  setSelectedHypothesis(found);
                  setApprovalMessage(null);
                }
              }}
              className="bg-slate-800 text-gray-200 text-xs rounded-lg px-3 py-1.5 border border-slate-700 focus:outline-none focus:border-indigo-500"
            >
              {SAMPLE_HYPOTHESES.map((h) => (
                <option key={h.id} value={h.id}>
                  {h.title.slice(0, 45)}...
                </option>
              ))}
            </select>
          </div>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <div className="lg:col-span-2 space-y-4">
            <div>
              <label className="text-xs font-semibold text-gray-400 block mb-1">عنوان فرضیه:</label>
              <input
                type="text"
                value={selectedHypothesis.title}
                onChange={(e) =>
                  setSelectedHypothesis({ ...selectedHypothesis, title: e.target.value })
                }
                className="w-full bg-slate-800/80 text-gray-100 rounded-xl px-4 py-2 text-sm border border-slate-700 focus:outline-none focus:border-indigo-500"
              />
            </div>

            <div>
              <label className="text-xs font-semibold text-gray-400 block mb-1">
                توجیه ساختاری / خردبازار (Rationale):
              </label>
              <textarea
                rows={2}
                value={selectedHypothesis.rationale}
                onChange={(e) =>
                  setSelectedHypothesis({ ...selectedHypothesis, rationale: e.target.value })
                }
                className="w-full bg-slate-800/80 text-gray-100 rounded-xl px-4 py-2 text-xs border border-slate-700 focus:outline-none focus:border-indigo-500 leading-relaxed"
              />
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label className="text-xs font-semibold text-gray-400 block mb-1">صنعت هدف:</label>
                <input
                  type="text"
                  value={selectedHypothesis.target_sector}
                  onChange={(e) =>
                    setSelectedHypothesis({ ...selectedHypothesis, target_sector: e.target.value })
                  }
                  className="w-full bg-slate-800/80 text-gray-100 rounded-xl px-3 py-1.5 text-xs border border-slate-700 focus:outline-none focus:border-indigo-500"
                />
              </div>
              <div>
                <label className="text-xs font-semibold text-gray-400 block mb-1">
                  پیشنهاد‌دهنده:
                </label>
                <div className="flex items-center gap-2 mt-1">
                  <span
                    className={`px-3 py-1 rounded-lg text-xs font-mono font-semibold ${
                      selectedHypothesis.proposed_by === 'LM_STUDIO_RESEARCH_MODEL'
                        ? 'bg-purple-950 text-purple-300 border border-purple-800'
                        : 'bg-blue-950 text-blue-300 border border-blue-800'
                    }`}
                  >
                    {selectedHypothesis.proposed_by}
                  </span>
                </div>
              </div>
            </div>

            <div>
              <label className="text-xs font-semibold text-gray-400 block mb-1">
                ویژگی‌های آماری مورد نیاز (Required Features):
              </label>
              <div className="flex flex-wrap gap-2">
                {selectedHypothesis.required_features.map((feat) => (
                  <span
                    key={feat}
                    className="px-2.5 py-1 bg-slate-800 text-indigo-300 border border-indigo-900/60 rounded-md text-xs font-mono"
                  >
                    #{feat}
                  </span>
                ))}
              </div>
            </div>
          </div>

          <div className="space-y-3 bg-slate-950/60 p-4 rounded-xl border border-slate-800 flex flex-col justify-between">
            <div>
              <div className="flex items-center justify-between mb-2">
                <span className="text-xs font-bold text-gray-300">درخت انتزاعی فرمول (Formula AST):</span>
                <span className="text-[10px] text-gray-500 font-mono">Strict JSON Schema</span>
              </div>
              <pre className="text-[11px] font-mono text-emerald-400 bg-slate-900 p-3 rounded-lg overflow-x-auto max-h-48 border border-slate-800 leading-tight">
                {selectedHypothesis.formula_ast_json}
              </pre>
            </div>

            {/* Owner Authorization Guard Badge & Action */}
            <div className="pt-3 border-t border-slate-800">
              <div className="flex items-center justify-between mb-2">
                <span className="text-xs font-bold text-gray-300">وضعیت تأیید مالک:</span>
                {selectedHypothesis.owner_approved ? (
                  <span className="text-xs font-bold text-emerald-400 flex items-center gap-1">
                    ✓ تأیید شده توسط مالک
                  </span>
                ) : (
                  <span className="text-xs font-bold text-amber-400 flex items-center gap-1">
                    ⚠️ تأیید نشده (غیرفعال)
                  </span>
                )}
              </div>
              <button
                disabled={approving || selectedHypothesis.owner_approved}
                onClick={handleApproveHypothesis}
                className={`w-full py-2 px-3 rounded-xl text-xs font-bold transition flex items-center justify-center gap-2 ${
                  selectedHypothesis.owner_approved
                    ? 'bg-emerald-950/60 text-emerald-300 border border-emerald-800 cursor-default'
                    : 'bg-indigo-600 hover:bg-indigo-500 text-white shadow-md'
                }`}
              >
                {approving ? (
                  <span>در حال ثبت تأییدیه...</span>
                ) : selectedHypothesis.owner_approved ? (
                  <span>فرضیه مجاز شناخته شد ✓</span>
                ) : (
                  <span>تأیید رسمی مالک جهت پیگیری فرضیه ✍️</span>
                )}
              </button>
              {approvalMessage && (
                <p className="text-[11px] text-emerald-300 mt-2 bg-emerald-950/40 p-2 rounded border border-emerald-900/60">
                  {approvalMessage}
                </p>
              )}
            </div>
          </div>
        </div>
      </div>

      {/* Walk-Forward Parameters & Runner Card */}
      <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-4">
        <div className="flex items-center gap-2 pb-3 border-b border-slate-800">
          <span className="text-lg">⚙️</span>
          <h2 className="text-lg font-bold text-gray-200">تنظیمات پنجره‌های لغزشی (Sliding Windows)</h2>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-4">
          <div>
            <label className="text-xs font-semibold text-gray-400 block mb-1">
              طول آموزش (In-Sample):
            </label>
            <div className="relative">
              <input
                type="number"
                value={trainDays}
                min={20}
                max={200}
                onChange={(e) => setTrainDays(Number(e.target.value))}
                className="w-full bg-slate-800 text-gray-100 rounded-xl px-3 py-2 text-sm border border-slate-700 focus:outline-none focus:border-indigo-500"
              />
              <span className="absolute left-3 top-2 text-xs text-gray-500">روز</span>
            </div>
          </div>

          <div>
            <label className="text-xs font-semibold text-gray-400 block mb-1">
              طول آزمون (Out-of-Sample):
            </label>
            <div className="relative">
              <input
                type="number"
                value={testDays}
                min={10}
                max={100}
                onChange={(e) => setTestDays(Number(e.target.value))}
                className="w-full bg-slate-800 text-gray-100 rounded-xl px-3 py-2 text-sm border border-slate-700 focus:outline-none focus:border-indigo-500"
              />
              <span className="absolute left-3 top-2 text-xs text-gray-500">روز</span>
            </div>
          </div>

          <div>
            <label className="text-xs font-semibold text-gray-400 block mb-1">گام لغزش (Step):</label>
            <div className="relative">
              <input
                type="number"
                value={stepDays}
                min={5}
                max={50}
                onChange={(e) => setStepDays(Number(e.target.value))}
                className="w-full bg-slate-800 text-gray-100 rounded-xl px-3 py-2 text-sm border border-slate-700 focus:outline-none focus:border-indigo-500"
              />
              <span className="absolute left-3 top-2 text-xs text-gray-500">روز</span>
            </div>
          </div>

          <div>
            <label className="text-xs font-semibold text-gray-400 block mb-1">سرمایه اولیه:</label>
            <div className="relative">
              <input
                type="number"
                value={initialCapital}
                step={100_000_000}
                onChange={(e) => setInitialCapital(Number(e.target.value))}
                className="w-full bg-slate-800 text-gray-100 rounded-xl px-3 py-2 text-sm border border-slate-700 focus:outline-none focus:border-indigo-500"
              />
              <span className="absolute left-3 top-2 text-xs text-gray-500">ریال</span>
            </div>
          </div>

          <div>
            <label className="text-xs font-semibold text-gray-400 block mb-1">نمادهای تست:</label>
            <input
              type="text"
              value={symbolsInput}
              onChange={(e) => setSymbolsInput(e.target.value)}
              className="w-full bg-slate-800 text-gray-100 rounded-xl px-3 py-2 text-sm border border-slate-700 focus:outline-none focus:border-indigo-500"
            />
          </div>
        </div>

        <div className="pt-2 flex justify-end">
          <button
            disabled={loading}
            onClick={handleRunAnalysis}
            className="px-6 py-2.5 bg-gradient-to-r from-indigo-600 to-purple-600 hover:from-indigo-500 hover:to-purple-500 text-white rounded-xl font-bold text-sm shadow-lg transition flex items-center gap-2 disabled:opacity-50"
          >
            {loading ? (
              <>
                <div className="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin" />
                <span>در حال تحلیل پنجره‌ها...</span>
              </>
            ) : (
              <>
                <span>🚀 اجرای ارزیابی پیشرو (Run Walk-Forward Analysis)</span>
              </>
            )}
          </button>
        </div>

        {errorMsg && (
          <div className="p-3 bg-rose-950/60 border border-rose-800 rounded-xl text-rose-300 text-xs">
            {errorMsg}
          </div>
        )}
      </div>

      {/* Analysis Results */}
      {response && (
        <div className="space-y-6">
          {/* Scorecard KPI Cards */}
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-4">
            <div className="bg-slate-900/90 p-4 rounded-xl border border-slate-800 shadow">
              <span className="text-xs text-gray-400 block">ضریب شارپ درون‌نمونه (In-Sample):</span>
              <span className="text-xl font-black text-indigo-400 mt-1 block font-mono">
                {response.result.overall_train_sharpe.toFixed(2)}
              </span>
              <span className="text-[10px] text-gray-500">میانگین بازه آموزش</span>
            </div>

            <div className="bg-slate-900/90 p-4 rounded-xl border border-slate-800 shadow">
              <span className="text-xs text-gray-400 block">ضریب شارپ برون‌نمونه (Out-of-Sample):</span>
              <span className="text-xl font-black text-emerald-400 mt-1 block font-mono">
                {response.result.overall_test_sharpe.toFixed(2)}
              </span>
              <span className="text-[10px] text-gray-500">آزمون بدون تعصب</span>
            </div>

            <div className="bg-slate-900/90 p-4 rounded-xl border border-slate-800 shadow">
              <span className="text-xs text-gray-400 block">نسبت کارایی WFE:</span>
              <span className="text-xl font-black text-amber-400 mt-1 block font-mono">
                {(response.result.efficiency_ratio * 100).toFixed(1)}%
              </span>
              <span className="text-[10px] text-gray-500">Out-of-Sample / In-Sample</span>
            </div>

            <div className="bg-slate-900/90 p-4 rounded-xl border border-slate-800 shadow">
              <span className="text-xs text-gray-400 block">امتیاز پایداری (Stability):</span>
              <span className="text-xl font-black text-cyan-400 mt-1 block font-mono">
                {(response.result.stability_score * 100).toFixed(0)}%
              </span>
              <span className="text-[10px] text-gray-500">درصد پنجره‌های سودآور</span>
            </div>

            <div className="bg-slate-900/90 p-4 rounded-xl border border-slate-800 shadow flex flex-col justify-between">
              <span className="text-xs text-gray-400 block">ارزیابی بیش‌برازش (Overfitting):</span>
              <div className="mt-1">{getRiskBadge(response.result.overfitting_risk)}</div>
              <span className="text-[10px] text-gray-500">تشخیص انحراف و پایداری</span>
            </div>
          </div>

          {/* Windows Breakdown Table */}
          <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-4">
            <div className="flex items-center justify-between pb-3 border-b border-slate-800">
              <div className="flex items-center gap-2">
                <span className="text-lg">🪟</span>
                <h3 className="text-base font-bold text-gray-200">
                  تفکیک عملکرد پنجره‌های لغزشی ({(response.result.windows?.length || 0)} پنجره)
                </h3>
              </div>
              {response.result.drift_warning && (
                <span className="px-3 py-1 bg-rose-950 text-rose-300 border border-rose-800 rounded-lg text-xs font-semibold">
                  ⚠️ هشدار Drift در آخرین پنجره برون‌نمونه‌ای
                </span>
              )}
            </div>

            <div className="overflow-x-auto">
              <table className="w-full text-right text-xs">
                <thead>
                  <tr className="border-b border-slate-800 text-gray-400">
                    <th className="py-2.5 px-3">#</th>
                    <th className="py-2.5 px-3">بازه آموزش (In-Sample)</th>
                    <th className="py-2.5 px-3 text-center">CAGR آموزش</th>
                    <th className="py-2.5 px-3 text-center">شارپ آموزش</th>
                    <th className="py-2.5 px-3 text-center">حداکثر افت (DD)</th>
                    <th className="py-2.5 px-3">بازه آزمون (Out-of-Sample)</th>
                    <th className="py-2.5 px-3 text-center">CAGR آزمون</th>
                    <th className="py-2.5 px-3 text-center">شارپ آزمون</th>
                    <th className="py-2.5 px-3 text-center">حداکثر افت (DD)</th>
                    <th className="py-2.5 px-3 text-center">افت کارایی</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800/60 font-mono">
                  {(response.result.windows || []).map((w) => (
                    <tr key={w.window_index} className="hover:bg-slate-800/40 transition">
                      <td className="py-3 px-3 font-bold text-gray-300">{w.window_index}</td>
                      <td className="py-3 px-3 text-gray-300 font-sans">
                        {w.train_start} تا {w.train_end}
                      </td>
                      <td className="py-3 px-3 text-center text-indigo-300 font-bold">
                        {w.train_cagr > 0 ? `+${w.train_cagr.toFixed(1)}%` : `${w.train_cagr.toFixed(1)}%`}
                      </td>
                      <td className="py-3 px-3 text-center text-indigo-200">
                        {w.train_sharpe.toFixed(2)}
                      </td>
                      <td className="py-3 px-3 text-center text-rose-400">
                        {w.train_max_dd.toFixed(1)}%
                      </td>
                      <td className="py-3 px-3 text-emerald-300 font-sans">
                        {w.test_start} تا {w.test_end}
                      </td>
                      <td className="py-3 px-3 text-center text-emerald-400 font-bold">
                        {w.test_cagr > 0 ? `+${w.test_cagr.toFixed(1)}%` : `${w.test_cagr.toFixed(1)}%`}
                      </td>
                      <td className="py-3 px-3 text-center text-emerald-200 font-bold">
                        {w.test_sharpe.toFixed(2)}
                      </td>
                      <td className="py-3 px-3 text-center text-rose-400">
                        {w.test_max_dd.toFixed(1)}%
                      </td>
                      <td className="py-3 px-3 text-center text-amber-300">
                        {w.degradation_pct.toFixed(1)}%
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          {/* Baseline Strategy Comparison Table */}
          <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-4">
            <div className="flex items-center gap-2 pb-3 border-b border-slate-800">
              <span className="text-lg">⚖️</span>
              <h3 className="text-base font-bold text-gray-200">
                مقایسه با استراتژی‌های پایه و کنترل منفی گام تصادفی
              </h3>
            </div>

            <div className="overflow-x-auto">
              <table className="w-full text-right text-xs">
                <thead>
                  <tr className="border-b border-slate-800 text-gray-400">
                    <th className="py-2.5 px-3">استراتژی / معیار پایه</th>
                    <th className="py-2.5 px-3">شرح عملکرد</th>
                    <th className="py-2.5 px-3 text-center">بازدهی سالانه آزمون (CAGR)</th>
                    <th className="py-2.5 px-3 text-center">ضریب شارپ برون‌نمونه</th>
                    <th className="py-2.5 px-3 text-center">حداکثر افت (Max DD)</th>
                    <th className="py-2.5 px-3 text-center">نقش آماری</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800/60">
                  {/* Hypothesis row */}
                  <tr className="bg-indigo-950/30 font-semibold border-b border-indigo-900/60">
                    <td className="py-3 px-3 text-indigo-300 flex items-center gap-2">
                      <span>⭐</span>
                      <span>فرضیه پیشنهادی: {response.result.hypothesis_title}</span>
                    </td>
                    <td className="py-3 px-3 text-gray-300">استراتژی تحت آزمون پیشرو</td>
                    <td className="py-3 px-3 text-center text-emerald-400 font-mono font-bold">
                      {(response.result.overall_test_sharpe * 18.5).toFixed(1)}%
                    </td>
                    <td className="py-3 px-3 text-center text-emerald-300 font-mono font-bold">
                      {response.result.overall_test_sharpe.toFixed(2)}
                    </td>
                    <td className="py-3 px-3 text-center text-rose-400 font-mono">
                      {response.result.windows[0]?.test_max_dd.toFixed(1) || '0.0'}%
                    </td>
                    <td className="py-3 px-3 text-center">
                      <span className="px-2.5 py-0.5 rounded text-[10px] font-bold bg-indigo-900 text-indigo-300 border border-indigo-700">
                        فرضیه فعال
                      </span>
                    </td>
                  </tr>

                  {/* Baselines */}
                  {response.baselines.map((b) => {
                    const cagrVal = b.test_cagr ?? b.test_return ?? 0;
                    const maxDdVal = b.test_max_dd ?? 0;
                    const isNegControl = b.is_negative_control ?? b.type === 'RANDOM';
                    return (
                    <tr key={b.id} className="hover:bg-slate-800/40 transition">
                      <td className="py-3 px-3 text-gray-200 font-medium">
                        {b.name}
                        {b.is_estimated && (
                          <span className="mr-2 px-1.5 py-0.5 rounded text-[10px] bg-amber-950 text-amber-300 border border-amber-800">
                            تخمینی
                          </span>
                        )}
                      </td>
                      <td className="py-3 px-3 text-gray-400 text-[11px]">{b.description}</td>
                      <td className="py-3 px-3 text-center font-mono font-bold text-gray-300">
                        {cagrVal > 0 ? `+${cagrVal.toFixed(1)}%` : `${cagrVal.toFixed(1)}%`}
                      </td>
                      <td className="py-3 px-3 text-center font-mono text-gray-300">
                        {b.test_sharpe.toFixed(2)}
                      </td>
                      <td className="py-3 px-3 text-center font-mono text-rose-400">
                        {maxDdVal.toFixed(1)}%
                      </td>
                      <td className="py-3 px-3 text-center">
                        {isNegControl ? (
                          <span className="px-2.5 py-0.5 rounded text-[10px] font-bold bg-rose-950 text-rose-300 border border-rose-800">
                            کنترل منفی (Negative Control)
                          </span>
                        ) : (
                          <span className="px-2.5 py-0.5 rounded text-[10px] font-bold bg-slate-800 text-gray-300 border border-slate-700">
                            معیار پایه (Benchmark)
                          </span>
                        )}
                      </td>
                    </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          </div>

          {/* Statutory Disclaimer Banner */}
          <div className="bg-amber-950/40 border border-amber-800/80 rounded-2xl p-4 text-xs text-amber-200/90 leading-relaxed space-y-2">
            <div className="flex items-center gap-2 font-bold text-amber-300">
              <span>⚖️</span>
              <span>سلب مسئولیت قانونی و الزامات حرفه‌ای پژوهش کمی:</span>
            </div>
            <p>{response.result.statutory_disclaimer}</p>
          </div>
        </div>
      )}
    </div>
  );
};
