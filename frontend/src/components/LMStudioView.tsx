import React, { useEffect, useState } from 'react';
import {
  askLMStudioIPC,
  checkLMStudioHealthIPC,
  fetchLMStudioConfigIPC,
  saveLMStudioConfigIPC,
} from '../services/wailsBridge';
import {
  AskRequest,
  AskResponse,
  LMStudioSettings,
  LMStudioStatus,
} from '../types/envelope';

interface QuickPrompt {
  id: string;
  title: string;
  modelType: 'chat' | 'research';
  prompt: string;
  verifyNumbers: boolean;
  allowedNumbers: number[];
}

const QUICK_PROMPTS: QuickPrompt[] = [
  {
    id: 'fundamentals_analysis',
    title: 'تفسیر نسبت‌های مالی (فولاد)',
    modelType: 'chat',
    prompt: `لطفاً داده‌های مالی نماد «فولاد» را تحلیل کن:
- نسبت P/E گذشته‌نگر: 5.8 واحد
- بازده حقوق صاحبان سهام (ROE): 24.2 درصد
- نسبت بدهی به دارایی: 0.42
- ارزش معاملات امروز: 350 میلیارد ریال
وضعیت این نسبت‌ها را در مقایسه با استانداردهای متعارف بازار ارزیابی کن.`,
    verifyNumbers: true,
    allowedNumbers: [5.8, 24.2, 0.42, 350],
  },
  {
    id: 'buyer_power_interpretation',
    title: 'تحلیل رفتار سرانه حقیقی (خساپا)',
    modelType: 'chat',
    prompt: `در تابلوی معاملاتی نماد «خساپا»:
- سرانه خرید حقیقی: 42 میلیون تومان
- سرانه فروش حقیقی: 28 میلیون تومان
- نسبت قدرت خریدار به فروشنده: 1.50
- ارزش کل معاملات: 620 میلیارد ریال
مفهوم این جریان نقدینگی و قدرت خریدار را از منظر جریان پول توضیح بده.`,
    verifyNumbers: true,
    allowedNumbers: [42, 28, 1.5, 620],
  },
  {
    id: 'formula_synthesis',
    title: 'سنتز فرمول آزمایشگاه (RSI & Volume)',
    modelType: 'research',
    prompt: `به عنوان مدل آزمایشگاه فرمول‌های کمی بورس، یک فرضیه ریاضی بر مبنای واگرایی مثبت RSI و سرانه خریدار حقیقی تدوین کن. فرمول بدون عملگرهای بازگشتی و بر اساس سری‌های زمانی تابلوی معاملات باشد.`,
    verifyNumbers: false,
    allowedNumbers: [],
  },
  {
    id: 'hallucination_test',
    title: 'آزمون راستی‌آزمایی اعداد (تست توهم)',
    modelType: 'chat',
    prompt: `تنها با تکیه بر این اعداد: ارزش معاملات 120 میلیارد ریال و نسبت P/E معادل 7.1 است. آیا اعداد دیگری نظیر سود نقدی هر سهم یا قیمت هدف در گزارش وجود دارد؟`,
    verifyNumbers: true,
    allowedNumbers: [120, 7.1],
  },
];

export const LMStudioView: React.FC = () => {
  // Connection and Settings State
  const [status, setStatus] = useState<LMStudioStatus | null>(null);
  const [settings, setSettings] = useState<LMStudioSettings>({
    base_url: 'http://localhost:1234/v1',
    chat_model: 'deepseek-r1-distill-qwen-7b',
    research_model: 'qwen2.5-coder-7b-instruct',
    timeout_seconds: 90,
    temperature: 0.2,
    max_tokens: 4096,
  });
  const [showSettings, setShowSettings] = useState<boolean>(false);
  const [checkingHealth, setCheckingHealth] = useState<boolean>(false);
  const [savingSettings, setSavingSettings] = useState<boolean>(false);
  const [saveFeedback, setSaveFeedback] = useState<string | null>(null);

  // Interaction State
  const [activeModelType, setActiveModelType] = useState<'chat' | 'research'>('chat');
  const [prompt, setPrompt] = useState<string>(QUICK_PROMPTS[0].prompt);
  const [systemPrompt, setSystemPrompt] = useState<string>('');
  const [verifyNumbers, setVerifyNumbers] = useState<boolean>(true);
  const [allowedNumbersStr, setAllowedNumbersStr] = useState<string>('5.8, 24.2, 0.42, 350');
  const [asking, setAsking] = useState<boolean>(false);
  const [response, setResponse] = useState<AskResponse | null>(null);
  const [showReasoning, setShowReasoning] = useState<boolean>(false);
  const [showMismatches, setShowMismatches] = useState<boolean>(false);
  const [isFullScreen, setIsFullScreen] = useState<boolean>(false);
  const [copied, setCopied] = useState<boolean>(false);
  const [fontSize, setFontSize] = useState<'normal' | 'large' | 'xlarge'>('normal');
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  // Keyboard shortcut (Escape) to exit fullscreen
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && isFullScreen) {
        setIsFullScreen(false);
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isFullScreen]);

  const handleCopyText = (text: string) => {
    if (!text) return;
    navigator.clipboard.writeText(text);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  // Load Settings and check health on mount
  useEffect(() => {
    loadConfig();
    checkHealth();
  }, []);

  const loadConfig = async () => {
    try {
      const resp = await fetchLMStudioConfigIPC();
      if (resp.status === 'success' && resp.data) {
        setSettings(resp.data);
      }
    } catch (e: any) {
      console.error('Failed to load LM Studio config:', e);
    }
  };

  const checkHealth = async () => {
    setCheckingHealth(true);
    setErrorMsg(null);
    try {
      const resp = await checkLMStudioHealthIPC();
      if (resp.status === 'success' && resp.data) {
        setStatus(resp.data);
      } else if (resp.error) {
        setErrorMsg(resp.error.message);
      }
    } catch (e: any) {
      setErrorMsg(e?.message || 'خطا در برقراری ارتباط با سرور محلی');
    } finally {
      setCheckingHealth(false);
    }
  };

  const handleSaveSettings = async () => {
    setSavingSettings(true);
    setSaveFeedback(null);
    try {
      const resp = await saveLMStudioConfigIPC(settings);
      if (resp.status === 'success') {
        setSaveFeedback('تنظیمات با موفقیت در فضای محلی ذخیره شد.');
        checkHealth();
        setTimeout(() => setSaveFeedback(null), 3500);
      } else {
        setErrorMsg(resp.error?.message || 'خطا در ذخیره تنظیمات');
      }
    } catch (e: any) {
      setErrorMsg(e?.message || 'خطا در ذخیره تنظیمات');
    } finally {
      setSavingSettings(false);
    }
  };

  const parseAllowedNumbers = (): number[] => {
    if (!allowedNumbersStr.trim()) return [];
    return allowedNumbersStr
      .split(/[,;\s]+/)
      .map((s) => parseFloat(s.trim()))
      .filter((n) => !isNaN(n));
  };

  const handleApplyPreset = (qp: QuickPrompt) => {
    setPrompt(qp.prompt);
    setActiveModelType(qp.modelType);
    setVerifyNumbers(qp.verifyNumbers);
    setAllowedNumbersStr(qp.allowedNumbers.join(', '));
  };

  const handleSubmitPrompt = async () => {
    if (!prompt.trim()) return;
    setAsking(true);
    setErrorMsg(null);
    setResponse(null);

    const allowedNums = verifyNumbers ? parseAllowedNumbers() : [];

    const req: AskRequest = {
      prompt: prompt.trim(),
      system_prompt: systemPrompt.trim() || undefined,
      use_model: activeModelType,
      verify_numbers: verifyNumbers,
      allowed_numbers: allowedNums,
    };

    try {
      const resp = await askLMStudioIPC(req);
      if (resp.status === 'success' && resp.data) {
        setResponse(resp.data);
      } else {
        setErrorMsg(resp.error?.message || 'خطا در پردازش هوش مصنوعی محلی');
      }
    } catch (e: any) {
      setErrorMsg(e?.message || 'خطا در ارتباط با LM Studio');
    } finally {
      setAsking(false);
    }
  };

  return (
    <div className="space-y-6 text-slate-100 pb-12" dir="rtl">
      {/* Top Banner & Status Header */}
      <div className="bg-slate-800/80 backdrop-blur border border-slate-700/60 rounded-xl p-5 shadow-lg">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div className="space-y-1">
            <div className="flex items-center gap-3">
              <span className="text-2xl">🤖</span>
              <h2 className="text-xl font-bold text-white tracking-tight">
                دستیار هوشمند و آزمایشگاه محلی (LM Studio Zero-Cloud)
              </h2>
              {status?.reachable ? (
                <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-emerald-500/20 text-emerald-400 border border-emerald-500/30">
                  <span className="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></span>
                  متصل ({status.latency_ms} ms)
                </span>
              ) : (
                <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-rose-500/20 text-rose-400 border border-rose-500/30">
                  <span className="w-2 h-2 rounded-full bg-rose-400"></span>
                  آفلاین / در دسترس نیست
                </span>
              )}
            </div>
            <p className="text-xs text-slate-400">
              پردازش کاملاً آفلاین روی پردازنده/کارت گرافیک کاربر • تفکیک مدل تحلیلی از مدل آزمایشگاه • استخراج خودکار تفکر
              مدل و پالایش سیگنال‌های توصیه
            </p>
          </div>

          <div className="flex items-center gap-2">
            <button
              onClick={checkHealth}
              disabled={checkingHealth}
              className="px-3.5 py-2 rounded-lg bg-slate-700 hover:bg-slate-600 text-xs font-medium text-slate-200 transition-all flex items-center gap-1.5 disabled:opacity-50"
              title="بررسی اتصال و لیست مدل‌ها"
            >
              <span className={checkingHealth ? 'animate-spin' : ''}>🔄</span>
              {checkingHealth ? 'در حال پایش...' : 'بررسی اتصال'}
            </button>
            <button
              onClick={() => setShowSettings(!showSettings)}
              className={`px-3.5 py-2 rounded-lg text-xs font-medium transition-all flex items-center gap-1.5 ${
                showSettings
                  ? 'bg-sky-600 text-white shadow-md shadow-sky-600/30'
                  : 'bg-slate-700 hover:bg-slate-600 text-slate-200'
              }`}
            >
              <span>⚙️</span>
              {showSettings ? 'بستن تنظیمات' : 'تنظیمات سرور و مدل‌ها'}
            </button>
          </div>
        </div>

        {/* Model info strip */}
        {status?.reachable && (
          <div className="mt-4 pt-3 border-t border-slate-700/50 flex flex-wrap items-center gap-4 text-xs text-slate-300">
            <div>
              <span className="text-slate-400">آدرس سرور: </span>
              <code className="text-sky-300 font-mono">{status.base_url}</code>
            </div>
            <div className="h-3 w-px bg-slate-700"></div>
            <div>
              <span className="text-slate-400">مدل گفتگو (Chat): </span>
              <span className="text-emerald-300 font-medium">{status.active_chat_model || 'تنظیم نشده'}</span>
            </div>
            <div className="h-3 w-px bg-slate-700"></div>
            <div>
              <span className="text-slate-400">مدل آزمایشگاه (Research): </span>
              <span className="text-indigo-300 font-medium">{status.active_research_model || 'تنظیم نشده'}</span>
            </div>
            <div className="h-3 w-px bg-slate-700"></div>
            <div>
              <span className="text-slate-400">تعداد مدل‌های لودشده: </span>
              <span className="font-semibold text-slate-200">{status.loaded_models?.length || 0}</span>
            </div>
          </div>
        )}

        {/* Error strip */}
        {errorMsg && (
          <div className="mt-4 p-3 bg-rose-950/40 border border-rose-700/40 rounded-lg text-xs text-rose-300 flex items-center gap-2">
            <span>⚠️</span>
            <span>{errorMsg}</span>
          </div>
        )}
      </div>

      {/* Settings Drawer / Panel */}
      {showSettings && (
        <div className="bg-slate-850 bg-slate-900/90 border border-slate-700/80 rounded-xl p-5 shadow-xl transition-all">
          <div className="flex items-center justify-between pb-3 border-b border-slate-800">
            <h3 className="text-sm font-bold text-white flex items-center gap-2">
              <span>⚙️</span>
              تنظیمات اتصال محلی به LM Studio
            </h3>
            {saveFeedback && (
              <span className="text-xs text-emerald-400 bg-emerald-950/40 px-2.5 py-1 rounded border border-emerald-800/40">
                {saveFeedback}
              </span>
            )}
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4 mt-4">
            <div>
              <label className="block text-xs text-slate-400 mb-1">آدرس API محلی (Base URL):</label>
              <input
                type="text"
                dir="ltr"
                value={settings.base_url}
                onChange={(e) => setSettings({ ...settings, base_url: e.target.value })}
                className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-xs font-mono text-slate-100 focus:outline-none focus:border-sky-500"
                placeholder="http://localhost:1234/v1"
              />
            </div>

            <div>
              <label className="block text-xs text-slate-400 mb-1">
                نام مدل تحلیل و گفتگو (Chat Model):
              </label>
              <input
                type="text"
                dir="ltr"
                value={settings.chat_model}
                onChange={(e) => setSettings({ ...settings, chat_model: e.target.value })}
                className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-xs font-mono text-slate-100 focus:outline-none focus:border-sky-500"
                placeholder="deepseek-r1-distill-qwen-7b"
              />
            </div>

            <div>
              <label className="block text-xs text-slate-400 mb-1">
                نام مدل آزمایشگاه و سنتز (Research Model):
              </label>
              <input
                type="text"
                dir="ltr"
                value={settings.research_model}
                onChange={(e) => setSettings({ ...settings, research_model: e.target.value })}
                className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-xs font-mono text-slate-100 focus:outline-none focus:border-sky-500"
                placeholder="qwen2.5-coder-7b-instruct"
              />
            </div>

            <div>
              <label className="block text-xs text-slate-400 mb-1">مهلت زمانی پاسخ (Timeout - ثانیه):</label>
              <input
                type="number"
                dir="ltr"
                min={10}
                max={600}
                value={settings.timeout_seconds}
                onChange={(e) => setSettings({ ...settings, timeout_seconds: parseInt(e.target.value) || 60 })}
                className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-xs font-mono text-slate-100 focus:outline-none focus:border-sky-500"
              />
            </div>

            <div>
              <label className="block text-xs text-slate-400 mb-1">
                دما (Temperature): {settings.temperature}
              </label>
              <input
                type="range"
                min="0.0"
                max="1.0"
                step="0.05"
                value={settings.temperature}
                onChange={(e) => setSettings({ ...settings, temperature: parseFloat(e.target.value) })}
                className="w-full accent-sky-500 cursor-pointer"
              />
              <div className="flex justify-between text-[10px] text-slate-500 mt-0.5">
                <span>0.0 (دقیق/قطعی)</span>
                <span>0.5 (متعادل)</span>
                <span>1.0 (خلاق)</span>
              </div>
            </div>

            <div>
              <label className="block text-xs text-slate-400 mb-1">حداکثر طول خروجی (Max Tokens):</label>
              <input
                type="number"
                dir="ltr"
                min={256}
                max={16384}
                value={settings.max_tokens}
                onChange={(e) => setSettings({ ...settings, max_tokens: parseInt(e.target.value) || 2048 })}
                className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-xs font-mono text-slate-100 focus:outline-none focus:border-sky-500"
              />
            </div>
          </div>

          <div className="mt-4 pt-3 border-t border-slate-800 flex justify-end gap-3">
            <button
              onClick={handleSaveSettings}
              disabled={savingSettings}
              className="px-5 py-2 bg-sky-600 hover:bg-sky-500 text-white rounded-lg text-xs font-semibold transition-all shadow-md shadow-sky-600/20 disabled:opacity-50"
            >
              {savingSettings ? 'در حال ذخیره...' : 'ذخیره تنظیمات در سیستم'}
            </button>
          </div>
        </div>
      )}

      {/* Main Interaction Area */}
      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
        {/* Left Column: Prompt Input & Controls */}
        <div className="lg:col-span-5 space-y-4">
          <div className="bg-slate-800/80 backdrop-blur border border-slate-700/60 rounded-xl p-5 shadow-lg space-y-4">
            {/* Model Role Tabs */}
            <div>
              <label className="block text-xs font-semibold text-slate-300 mb-2">انتخاب نقش و موتور مدل:</label>
              <div className="grid grid-cols-2 gap-2 bg-slate-900/80 p-1 rounded-lg border border-slate-700/60">
                <button
                  type="button"
                  onClick={() => setActiveModelType('chat')}
                  className={`py-2 px-3 rounded-md text-xs font-medium transition-all flex items-center justify-center gap-1.5 ${
                    activeModelType === 'chat'
                      ? 'bg-sky-600 text-white shadow-sm'
                      : 'text-slate-400 hover:text-slate-200'
                  }`}
                >
                  <span>💬</span>
                  مدل تحلیل و گفتگو (Chat)
                </button>
                <button
                  type="button"
                  onClick={() => setActiveModelType('research')}
                  className={`py-2 px-3 rounded-md text-xs font-medium transition-all flex items-center justify-center gap-1.5 ${
                    activeModelType === 'research'
                      ? 'bg-indigo-600 text-white shadow-sm'
                      : 'text-slate-400 hover:text-slate-200'
                  }`}
                >
                  <span>🔬</span>
                  مدل آزمایشگاه (Research)
                </button>
              </div>
            </div>

            {/* Quick Prompts Presets */}
            <div>
              <label className="block text-xs font-semibold text-slate-300 mb-2">پرسش‌های آماده و نمونه‌های آزمون:</label>
              <div className="grid grid-cols-2 gap-2">
                {QUICK_PROMPTS.map((qp) => (
                  <button
                    key={qp.id}
                    type="button"
                    onClick={() => handleApplyPreset(qp)}
                    className="p-2 bg-slate-900/60 hover:bg-slate-700/60 border border-slate-700/50 rounded-lg text-right text-xs text-slate-300 hover:text-white transition-all truncate"
                  >
                    {qp.title}
                  </button>
                ))}
              </div>
            </div>

            {/* System Prompt (Optional) */}
            <div>
              <label className="block text-xs font-semibold text-slate-300 mb-1">
                دستورالعمل سیستمی (System Prompt اختیاری):
              </label>
              <input
                type="text"
                value={systemPrompt}
                onChange={(e) => setSystemPrompt(e.target.value)}
                placeholder="مثال: پاسخ را مختصر و در ۳ بند تحلیلی ارائه کن..."
                className="w-full bg-slate-900 border border-slate-700 rounded-lg px-3 py-2 text-xs text-slate-100 placeholder-slate-500 focus:outline-none focus:border-sky-500"
              />
            </div>

            {/* Prompt Textarea */}
            <div>
              <label className="block text-xs font-semibold text-slate-300 mb-1">متن پرسش یا داده‌های ورودی:</label>
              <textarea
                rows={7}
                value={prompt}
                onChange={(e) => setPrompt(e.target.value)}
                placeholder="متن پرسش، صورت مالی یا داده‌های تابلوی معاملات را اینجا وارد کنید..."
                className="w-full bg-slate-900 border border-slate-700 rounded-lg p-3 text-xs text-slate-100 placeholder-slate-500 focus:outline-none focus:border-sky-500 leading-relaxed font-sans"
              />
            </div>

            {/* Factual Number Verification Options */}
            <div className="bg-slate-900/70 border border-slate-700/60 rounded-lg p-3.5 space-y-2.5">
              <label className="flex items-center gap-2 text-xs font-medium text-slate-200 cursor-pointer select-none">
                <input
                  type="checkbox"
                  checked={verifyNumbers}
                  onChange={(e) => setVerifyNumbers(e.target.checked)}
                  className="rounded border-slate-700 text-sky-600 focus:ring-0 cursor-pointer w-4 h-4"
                />
                <span>انطباق‌سنجی هوشمند اعداد با تابلوی معاملات (تشخیص توهم مدل)</span>
              </label>

              {verifyNumbers && (
                <div>
                  <label className="block text-[11px] text-slate-400 mb-1">
                    اعداد مجاز و مرجع (با کاما جدا شوند):
                  </label>
                  <input
                    type="text"
                    dir="ltr"
                    value={allowedNumbersStr}
                    onChange={(e) => setAllowedNumbersStr(e.target.value)}
                    placeholder="5.8, 24.2, 0.42, 350"
                    className="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-xs font-mono text-emerald-300 focus:outline-none focus:border-sky-500"
                  />
                  <p className="text-[10px] text-slate-500 mt-1">
                    در صورت تولید اعدادی در پاسخ که در این لیست وجود ندارند، هشدار توهم آماری فعال خواهد شد.
                  </p>
                </div>
              )}
            </div>

            {/* Submit Action */}
            <button
              onClick={handleSubmitPrompt}
              disabled={asking || !prompt.trim()}
              className="w-full py-3 bg-gradient-to-r from-sky-600 to-indigo-600 hover:from-sky-500 hover:to-indigo-500 text-white rounded-lg text-sm font-semibold transition-all shadow-lg shadow-sky-600/20 flex items-center justify-center gap-2 disabled:opacity-50"
            >
              {asking ? (
                <>
                  <span className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></span>
                  در حال پردازش در هوش مصنوعی محلی...
                </>
              ) : (
                <>
                  <span>🚀</span>
                  ارسال به مدل هوش مصنوعی محلی
                </>
              )}
            </button>
          </div>
        </div>

        {/* Right Column: Reasoning & Response Output */}
        <div className="lg:col-span-7 space-y-4">
          {response ? (
            <div className="space-y-4">
              {/* Warnings & Sanitization Badges */}
              {response.warnings && response.warnings.length > 0 && (
                <div className="bg-amber-950/40 border border-amber-600/40 rounded-xl p-3.5 shadow-md space-y-1.5">
                  <div className="flex items-center gap-2 text-xs font-bold text-amber-400">
                    <span>🛡️</span>
                    پالایش عبارات توصیه‌ای و سیگنال‌های ممنوعه اعمال شد:
                  </div>
                  <ul className="list-disc list-inside text-xs text-amber-200/90 space-y-0.5">
                    {response.warnings.map((w, idx) => (
                      <li key={idx}>{w}</li>
                    ))}
                  </ul>
                </div>
              )}

              {/* Factual Mismatch / Hallucination Alerts */}
              {response.mismatches && response.mismatches.length > 0 && (
                <div className="bg-rose-950/40 border border-rose-600/40 rounded-xl p-3 shadow-md space-y-2">
                  <div
                    className="flex items-center justify-between cursor-pointer select-none"
                    onClick={() => setShowMismatches(!showMismatches)}
                  >
                    <div className="flex items-center gap-2 text-xs font-bold text-rose-400">
                      <span>⚠️</span>
                      <span>انطباق‌سنجی ارقام: {response.mismatches.length} عدد خارج از جدول ورودی (احتمال توهم مدل)</span>
                    </div>
                    <button
                      type="button"
                      className="text-[11px] text-rose-300 hover:text-white px-2 py-0.5 rounded bg-rose-900/60 border border-rose-700/50"
                    >
                      {showMismatches ? '▲ بستن لیست' : '▼ مشاهده جزئیات ارقام'}
                    </button>
                  </div>
                  {showMismatches && (
                    <div className="space-y-1 pt-2 border-t border-rose-800/40 max-h-48 overflow-y-auto">
                      {response.mismatches.map((m, idx) => (
                        <div
                          key={idx}
                          className="bg-rose-900/30 rounded p-1.5 px-2.5 text-xs text-rose-200 flex items-center justify-between font-mono"
                        >
                          <span dir="ltr">عدد: {m.number}</span>
                          <span className="text-[11px] text-rose-400">{m.message}</span>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              )}

              {/* Reasoning Chain (Think Block) */}
              {response.reasoning_content && (
                <div className="bg-slate-900/90 border border-indigo-500/30 rounded-xl overflow-hidden shadow-lg">
                  <button
                    type="button"
                    onClick={() => setShowReasoning(!showReasoning)}
                    className="w-full px-4 py-3 bg-indigo-950/30 hover:bg-indigo-950/50 flex items-center justify-between text-xs font-bold text-indigo-300 transition-all border-b border-indigo-500/20"
                  >
                    <div className="flex items-center gap-2">
                      <span>🧠</span>
                      زنجیره استدلال و تفکر مدل (Reasoning Chain / Think Tag)
                    </div>
                    <span className="text-slate-400">{showReasoning ? '▲ پنهان‌سازی' : '▼ نمایش استدلال'}</span>
                  </button>

                  {showReasoning && (
                    <div
                      className="p-4 bg-slate-950/70 text-xs text-indigo-200 font-mono whitespace-pre-wrap leading-relaxed border-t border-slate-800 max-h-72 overflow-y-auto"
                      dir="ltr"
                      style={{ textAlign: 'left' }}
                    >
                      {response.reasoning_content}
                    </div>
                  )}
                </div>
              )}

              {/* Final Sanitized Content Card */}
              <div className="bg-slate-800/90 backdrop-blur border border-slate-700/70 rounded-xl p-5 shadow-lg space-y-3">
                <div className="flex items-center justify-between pb-3 border-b border-slate-700/60">
                  <div className="flex items-center gap-2 text-xs font-bold text-slate-200">
                    <span>📋</span>
                    پاسخ تحلیلی پالایش‌شده
                  </div>
                  <div className="flex items-center gap-2">
                    <button
                      type="button"
                      onClick={() => handleCopyText(response.content)}
                      className="px-2.5 py-1 rounded bg-slate-700 hover:bg-slate-600 text-slate-200 text-xs font-medium transition-all flex items-center gap-1"
                      title="کپی متن گزارش"
                    >
                      <span>{copied ? '✓' : '📋'}</span>
                      <span>{copied ? 'کپی شد' : 'کپی'}</span>
                    </button>
                    <button
                      type="button"
                      onClick={() => setIsFullScreen(true)}
                      className="px-3 py-1 rounded bg-sky-600 hover:bg-sky-500 text-white text-xs font-bold transition-all flex items-center gap-1.5 shadow-sm shadow-sky-600/30"
                      title="نمایش تمام‌صفحه گزارش تحلیلی"
                    >
                      <span>⛶</span>
                      <span>تمام‌صفحه</span>
                    </button>
                    <span className="text-[11px] px-2.5 py-0.5 rounded bg-slate-700/80 text-slate-300 font-mono">
                      مدل: {response.model_used}
                    </span>
                  </div>
                </div>

                <div className="text-sm text-slate-100 whitespace-pre-wrap leading-relaxed">
                  {response.content}
                </div>
              </div>

              {/* Statutory Disclaimer Banner */}
              <div className="bg-slate-900/90 border border-slate-700/50 rounded-xl p-4 text-xs text-slate-400 leading-relaxed shadow-sm">
                <div className="flex items-start gap-2.5">
                  <span className="text-base text-amber-400">⚖️</span>
                  <div>
                    <span className="font-semibold text-slate-300">سلب مسئولیت قانونی و الزامات رگولاتوری: </span>
                    {response.statutory_disclaimer}
                  </div>
                </div>
              </div>
            </div>
          ) : (
            /* Empty State */
            <div className="bg-slate-800/40 border border-dashed border-slate-700 rounded-xl p-12 text-center space-y-3">
              <span className="text-4xl block">💡</span>
              <h3 className="text-sm font-semibold text-slate-300">آماده دریافت تحلیل و پرسش‌های آماری</h3>
              <p className="text-xs text-slate-500 max-w-md mx-auto leading-relaxed">
                یکی از پرسش‌های آماده را انتخاب کنید یا پرسش سفارشی خود را وارد نمایید. مدل هوش مصنوعی محلی بدون ارسال داده
                به هیچ سرور خارجی، پاسخ را پردازش و پالایش می‌کند.
              </p>
            </div>
          )}
        </div>
      </div>

      {/* Fullscreen Overlay for Sanitized Content */}
      {isFullScreen && response && (
        <div
          className="fixed inset-0 z-50 bg-[#0b101b] flex flex-col p-4 md:p-8 overflow-hidden"
          dir="rtl"
        >
          {/* Fullscreen Header */}
          <div className="flex items-center justify-between pb-4 border-b border-slate-700/80 mb-4 bg-slate-900/90 p-4 rounded-xl border border-slate-700 shadow-xl">
            <div className="flex items-center gap-3">
              <span className="text-2xl">📋</span>
              <div>
                <h2 className="text-lg font-bold text-white flex items-center gap-2">
                  پاسخ تحلیلی پالایش‌شده
                  <span className="text-xs px-2.5 py-0.5 rounded-full bg-emerald-500/20 text-emerald-300 border border-emerald-500/30 font-normal">
                    نمای تمام‌صفحه
                  </span>
                </h2>
                <span className="text-xs text-slate-400 font-mono">مدل اجرایی: {response.model_used}</span>
              </div>
            </div>

            <div className="flex items-center gap-2">
              {/* Font size control */}
              <div className="flex items-center bg-slate-800 rounded-lg p-0.5 border border-slate-700">
                <button
                  type="button"
                  onClick={() => setFontSize('normal')}
                  className={`px-2.5 py-1 text-xs rounded transition-all ${
                    fontSize === 'normal' ? 'bg-sky-600 text-white font-bold' : 'text-slate-400 hover:text-white'
                  }`}
                >
                  متن عادی
                </button>
                <button
                  type="button"
                  onClick={() => setFontSize('large')}
                  className={`px-2.5 py-1 text-xs rounded transition-all ${
                    fontSize === 'large' ? 'bg-sky-600 text-white font-bold' : 'text-slate-400 hover:text-white'
                  }`}
                >
                  بزرگ
                </button>
                <button
                  type="button"
                  onClick={() => setFontSize('xlarge')}
                  className={`px-2.5 py-1 text-xs rounded transition-all ${
                    fontSize === 'xlarge' ? 'bg-sky-600 text-white font-bold' : 'text-slate-400 hover:text-white'
                  }`}
                >
                  خیلی بزرگ
                </button>
              </div>

              {/* Copy Button */}
              <button
                type="button"
                onClick={() => handleCopyText(response.content)}
                className="px-3.5 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 border border-slate-600 text-xs font-medium text-slate-200 transition-all flex items-center gap-1.5"
              >
                <span>{copied ? '✓' : '📋'}</span>
                <span>{copied ? 'کپی شد!' : 'کپی متن گزارش'}</span>
              </button>

              {/* Close Button */}
              <button
                type="button"
                onClick={() => setIsFullScreen(false)}
                className="px-4 py-1.5 rounded-lg bg-rose-600 hover:bg-rose-500 text-white text-xs font-bold transition-all flex items-center gap-1.5 shadow-md shadow-rose-600/30"
              >
                <span>✕</span>
                <span>خروج از تمام‌صفحه (Esc)</span>
              </button>
            </div>
          </div>

          {/* Fullscreen Scrollable Body */}
          <div className="flex-1 overflow-y-auto bg-slate-900/70 border border-slate-800 rounded-xl p-6 md:p-8 space-y-6">
            <div
              className={`text-slate-100 whitespace-pre-wrap leading-relaxed select-text ${
                fontSize === 'normal'
                  ? 'text-base leading-8'
                  : fontSize === 'large'
                  ? 'text-lg leading-9'
                  : 'text-xl leading-10 font-medium'
              }`}
            >
              {response.content}
            </div>

            {/* Statutory Disclaimer inside Fullscreen */}
            <div className="mt-8 pt-4 border-t border-slate-800 text-xs text-slate-400 flex items-start gap-2 bg-slate-950/70 p-4 rounded-lg">
              <span className="text-amber-400 text-base">⚖️</span>
              <div>
                <span className="font-semibold text-slate-300">سلب مسئولیت قانونی و الزامات رگولاتوری: </span>
                {response.statutory_disclaimer}
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
