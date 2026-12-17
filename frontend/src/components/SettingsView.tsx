import React, { useState, useEffect } from 'react';
import { HealthData } from '../types/envelope';
import { fetchHealth, clearCacheIPC } from '../services/wailsBridge';

export const SettingsView: React.FC = () => {
  const [health, setHealth] = useState<HealthData | null>(null);
  const [loadingHealth, setLoadingHealth] = useState<boolean>(true);
  const [cacheCleared, setCacheCleared] = useState<boolean>(false);
  const [clearingCache, setClearingCache] = useState<boolean>(false);
  const [tseRateLimit, setTseRateLimit] = useState<number>(() => {
    const saved = localStorage.getItem('tseRateLimit');
    return saved ? Number(saved) : 3;
  });
  const [crawlerDelayMs, setCrawlerDelayMs] = useState<number>(() => {
    const saved = localStorage.getItem('crawlerDelayMs');
    return saved ? Number(saved) : 500;
  });

  const loadDiagnostics = async () => {
    setLoadingHealth(true);
    try {
      const res = await fetchHealth();
      if (res.status === 'success' && res.data) {
        setHealth(res.data);
      }
    } catch (e) {
      console.error('Failed to load health:', e);
    } finally {
      setLoadingHealth(false);
    }
  };

  const handleClearCache = async () => {
    setClearingCache(true);
    try {
      await clearCacheIPC();
      setCacheCleared(true);
      setTimeout(() => setCacheCleared(false), 3000);
    } catch (e) {
      console.error('Failed to clear cache:', e);
    } finally {
      setClearingCache(false);
    }
  };

  const updateRateLimit = (val: number) => {
    setTseRateLimit(val);
    localStorage.setItem('tseRateLimit', String(val));
  };

  const updateCrawlerDelay = (val: number) => {
    setCrawlerDelayMs(val);
    localStorage.setItem('crawlerDelayMs', String(val));
  };

  useEffect(() => {
    loadDiagnostics();
  }, []);

  return (
    <div className="space-y-6 text-gray-100 font-sans" dir="rtl">
      {/* Header Banner */}
      <div className="bg-gradient-to-r from-slate-900 via-slate-800 to-slate-900 p-6 rounded-2xl border border-slate-700/80 shadow-xl">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div>
            <div className="flex items-center gap-3">
              <span className="text-3xl">⚙️</span>
              <h1 className="text-2xl font-black text-white tracking-tight">
                تنظیمات جامع، مدیریت حافظه و امنیت سیستم (Master Settings)
              </h1>
            </div>
            <p className="text-sm text-gray-300 mt-2 max-w-3xl leading-relaxed">
              پایش عملکرد موتور Go، پیکربندی حالت بدون اینترنت (Zero-Cloud)، مدیریت حافظه کش و کنترل ریت‌لیمیت‌های بورس تهران.
            </p>
          </div>
          <div className="flex flex-col items-end gap-2 shrink-0">
            <span className="px-3 py-1 bg-emerald-900/60 text-emerald-300 border border-emerald-700/60 rounded-lg text-xs font-semibold">
              🔒 Zero-Cloud Security Lock
            </span>
            <span className="px-3 py-1 bg-indigo-900/40 text-indigo-300 border border-indigo-800/60 rounded-lg text-xs font-mono">
              Pure Go Deterministic Engine
            </span>
          </div>
        </div>
      </div>

      {/* Runtime Diagnostics */}
      <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-4">
        <div className="flex items-center justify-between pb-3 border-b border-slate-800">
          <div className="flex items-center gap-2">
            <span className="text-lg">💻</span>
            <h2 className="text-base font-bold text-gray-200">وضعیت اجرای محلی و منابع سیستم</h2>
          </div>
          <button
            onClick={loadDiagnostics}
            disabled={loadingHealth}
            className="text-xs text-sky-400 hover:text-sky-300 flex items-center gap-1"
          >
            <span>بروزرسانی وضعیت</span>
            <span>🔄</span>
          </button>
        </div>

        {health && (
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <div className="p-4 bg-slate-950/70 rounded-xl border border-slate-800">
              <span className="text-xs text-gray-400 block">وضعیت سلامت هسته:</span>
              <span className="text-xl font-bold text-emerald-400 mt-1 block">
                {health.status === 'healthy' ? '✅ کاملاً سالم (Healthy)' : health.status}
              </span>
              <span className="text-[10px] text-gray-500">موتور Go 1.26</span>
            </div>

            <div className="p-4 bg-slate-950/70 rounded-xl border border-slate-800">
              <span className="text-xs text-gray-400 block">حافظه رم فعال (Alloc):</span>
              <span className="text-xl font-bold text-sky-400 mt-1 block font-mono">
                {health.memory_alloc_mb.toFixed(1)} MB
              </span>
              <span className="text-[10px] text-gray-500">حداقل مصرف منابع</span>
            </div>

            <div className="p-4 bg-slate-950/70 rounded-xl border border-slate-800">
              <span className="text-xs text-gray-400 block">تعداد گوروتین‌ها (Goroutines):</span>
              <span className="text-xl font-bold text-amber-400 mt-1 block font-mono">
                {health.num_goroutine}
              </span>
              <span className="text-[10px] text-gray-500">همروندی سبک و قطعی</span>
            </div>

            <div className="p-4 bg-slate-950/70 rounded-xl border border-slate-800">
              <span className="text-xs text-gray-400 block">مدت زمان اجرا (Uptime):</span>
              <span className="text-xl font-bold text-indigo-400 mt-1 block font-mono">
                {Math.floor(health.uptime_seconds)} ثانیه
              </span>
              <span className="text-[10px] text-gray-500">پایداری بدون نشت حافظه</span>
            </div>
          </div>
        )}
      </div>

      {/* Network & Offline Policy Controls */}
      <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-4">
        <div className="flex items-center gap-2 pb-3 border-b border-slate-800">
          <span className="text-lg">🛡️</span>
          <h2 className="text-base font-bold text-gray-200">سیاست‌های شبکه و حریم خصوصی داده‌ها</h2>
        </div>

        <div className="space-y-4">
          <div className="flex flex-col sm:flex-row sm:items-center justify-between p-4 bg-slate-950/70 rounded-xl border border-slate-800 gap-3">
            <div>
              <h4 className="text-sm font-bold text-white">قفل حالت بدون ابر (Zero-Cloud Enforced)</h4>
              <p className="text-xs text-gray-400 mt-1 leading-relaxed">
                مسدودسازی هرگونه تلیمتری، تحلیلگر ابری یا ارسال داده‌های سبد/استراتژی به خارج از سیستم محلی شما.
              </p>
            </div>
            <div className="flex items-center gap-2">
              <span className="text-xs text-emerald-400 font-bold">فعال و قفل‌شده ✓</span>
            </div>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div className="p-4 bg-slate-950/70 rounded-xl border border-slate-800 space-y-2">
              <label className="text-xs font-semibold text-gray-300 block">
                محدودیت درخواست‌های TSETMC (Rate Limit):
              </label>
              <div className="flex items-center gap-2">
                <input
                  type="number"
                  min={1}
                  max={5}
                  value={tseRateLimit}
                  onChange={(e) => updateRateLimit(Number(e.target.value))}
                  className="bg-slate-800 text-white rounded-lg px-3 py-1.5 text-xs border border-slate-700 w-24"
                />
                <span className="text-xs text-gray-400">درخواست بر ثانیه (پیش‌فرض: ۳)</span>
              </div>
              <p className="text-[11px] text-gray-500">
                جهت پیشگیری از مسدودسازی IP توسط فایروال بورس تهران.
              </p>
            </div>

            <div className="p-4 bg-slate-950/70 rounded-xl border border-slate-800 space-y-2">
              <label className="text-xs font-semibold text-gray-300 block">
                تأخیر خزش مؤدبانه ایده‌کاوی (Polite Crawl Delay):
              </label>
              <div className="flex items-center gap-2">
                <input
                  type="number"
                  min={100}
                  max={3000}
                  step={100}
                  value={crawlerDelayMs}
                  onChange={(e) => updateCrawlerDelay(Number(e.target.value))}
                  className="bg-slate-800 text-white rounded-lg px-3 py-1.5 text-xs border border-slate-700 w-24"
                />
                <span className="text-xs text-gray-400">میلی‌ثانیه (پیش‌فرض: ۵۰۰ms)</span>
              </div>
              <p className="text-[11px] text-gray-500">
                رعایت اخلاق وب‌گردی و ضوابط فایل robots.txt رسانه‌های مالی.
              </p>
            </div>
          </div>
        </div>
      </div>

      {/* Cache & Local Storage Management */}
      <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-4">
        <div className="flex items-center gap-2 pb-3 border-b border-slate-800">
          <span className="text-lg">🗄️</span>
          <h2 className="text-base font-bold text-gray-200">مدیریت حافظه کش و پایگاه داده محلی</h2>
        </div>

        <div className="flex flex-col sm:flex-row sm:items-center justify-between p-4 bg-slate-950/70 rounded-xl border border-slate-800 gap-4">
          <div>
            <h4 className="text-sm font-bold text-white">پاکسازی حافظه کش داده‌های بازار</h4>
            <p className="text-xs text-gray-400 mt-1 leading-relaxed">
              حذف داده‌های موقت تاریخی قیمت، دفاتر سفارشات و صف‌ها جهت واکشی تازه داده‌ها در صورت تغییر روز معاملاتی.
            </p>
          </div>
          <button
            onClick={handleClearCache}
            disabled={clearingCache}
            className="px-4 py-2 bg-slate-800 hover:bg-slate-700 disabled:opacity-50 text-amber-300 border border-amber-800/60 rounded-xl text-xs font-bold transition whitespace-nowrap"
          >
            {clearingCache ? 'در حال پاک‌سازی...' : cacheCleared ? 'کش با موفقیت تخلیه شد ✓' : 'تخلیه حافظه کش 🗑️'}
          </button>
        </div>
      </div>

      {/* Contract & Schema Inspector */}
      <div className="bg-slate-900/90 rounded-2xl border border-slate-800 p-6 shadow-lg space-y-3">
        <div className="flex items-center justify-between pb-3 border-b border-slate-800">
          <div className="flex items-center gap-2">
            <span className="text-lg">📜</span>
            <h2 className="text-base font-bold text-gray-200">قرارداد پوشش جهانی (Universal Envelope)</h2>
          </div>
          <span className="px-3 py-1 bg-indigo-950 text-indigo-300 border border-indigo-800 rounded-lg text-xs font-mono">
            Schema Version: 1.0.0
          </span>
        </div>
        <p className="text-xs text-gray-400 leading-relaxed">
          تمام ارتباطات داخلی IPC میان موتور Go و رابط کاربری وب از پروتکل کاملاً تایپ‌شده و استاندارد
          <code className="text-sky-300 font-mono"> contract.Response[T]</code> پیروی می‌کنند. هیچ تابع
          مبهم یا فاقد اسکیمایی در سیستم وجود ندارد.
        </p>
      </div>

      {/* Statutory Disclaimer Banner */}
      <div className="bg-amber-950/40 border border-amber-800/80 rounded-2xl p-4 text-xs text-amber-200/90 leading-relaxed space-y-2">
        <div className="flex items-center gap-2 font-bold text-amber-300">
          <span>⚖️</span>
          <span>سلب مسئولیت قانونی:</span>
        </div>
        <p>
          سامانه IranMarketMCP ExpertApp یک ابزار تحلیلی، پژوهشی و کمی جهت بررسی رفتار بازار سرمایه ایران است.
          هیچ‌یک از محاسبات، شاخص‌ها، خروجی‌های مدل زبانی محلی یا سناریوهای استرس‌تست سیگنال خرید یا فروش سهام
          محسوب نشده و هیچ‌گونه سودآوری در بازارهای مالی را تضمین نمی‌نمایند.
        </p>
      </div>
    </div>
  );
};
