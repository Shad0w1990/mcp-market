import React, { useEffect, useState } from 'react';
import { HealthCard } from './components/HealthCard';
import { SymbolSearch } from './components/SymbolSearch';
import { fetchHealth } from './services/wailsBridge';
import { EnvelopeResponse, HealthData } from './types/envelope';

export const App: React.FC = () => {
  const [health, setHealth] = useState<EnvelopeResponse<HealthData> | null>(null);
  const [loadingHealth, setLoadingHealth] = useState(false);

  const loadHealth = async () => {
    setLoadingHealth(true);
    try {
      const res = await fetchHealth();
      setHealth(res);
    } catch (e) {
      console.error('Failed to fetch offline health state:', e);
    } finally {
      setLoadingHealth(false);
    }
  };

  useEffect(() => {
    // Zero-network boot: only reads local runtime stats
    loadHealth();
  }, []);

  return (
    <div className="app-container">
      {/* Header */}
      <header className="app-header">
        <div className="brand-area">
          <div className="brand-icon">📈</div>
          <div>
            <h1 className="brand-title">IranMarketMCP Desktop</h1>
            <p className="brand-subtitle">سامانه دیده‌بان، تحلیل و پایش بازار سرمایه ایران (فاز ۷)</p>
          </div>
        </div>
        <div className="header-badges">
          <span className="badge badge-outline">اسکلت Wails v2 + React</span>
          <span className="badge badge-success">Zero-Cloud / Local</span>
        </div>
      </header>

      {/* Mandatory Statutory Disclaimer */}
      <div className="disclaimer-banner">
        <strong>⚠️ سلب مسئولیت حقوقی:</strong> کلیه اطلاعات ارائه‌شده صرفاً داده‌های تاریخی و خام بازار هستند و به هیچ عنوان سیگنال خرید/فروش، هدف قیمتی یا توصیه سرمایه‌گذاری محسوب نمی‌شوند. کلیه محاسبات به صورت قطعی در موتور محلی Go انجام می‌گردد.
      </div>

      {/* Main Content */}
      <main className="main-content">
        <HealthCard health={health} loading={loadingHealth} onRefresh={loadHealth} />
        <SymbolSearch />
      </main>

      {/* Footer */}
      <footer className="app-footer">
        <div>سرور پس‌زمینه: Go 1.26 + Wails v2 IPC | بدون اتصال ابری | تقویم: شمسی / میلادی</div>
        <div>نسخه قرارداد خروجی: ۱.۰.۰ | حالت Point-in-Time و عدم نشت آینده</div>
      </footer>
    </div>
  );
};

export default App;
