import React, { useEffect, useState } from 'react';
import { BacktestView } from './components/BacktestView';
import { CodalView } from './components/CodalView';
import { ErrorBoundary } from './components/ErrorBoundary';
import { EventStudyView } from './components/EventStudyView';
import { FeatureLibrary } from './components/FeatureLibrary';
import { FormulaLab } from './components/FormulaLab';
import { FundamentalsView } from './components/FundamentalsView';
import { HealthCard } from './components/HealthCard';
import { IdeaMinerView } from './components/IdeaMinerView';
import { LMStudioView } from './components/LMStudioView';
import { MacroView } from './components/MacroView';
import { ResearchLabView } from './components/ResearchLabView';
import { ScreenerView } from './components/ScreenerView';
import { SelfVerificationView } from './components/SelfVerificationView';
import { SettingsView } from './components/SettingsView';
import { SymbolDetailView } from './components/SymbolDetailView';
import { SymbolSearch } from './components/SymbolSearch';
import { TechnicalAnalysisView } from './components/TechnicalAnalysisView';
import { WatchlistView } from './components/WatchlistView';
import { fetchHealth } from './services/wailsBridge';
import { EnvelopeResponse, HealthData } from './types/envelope';

type ActiveTab =
  | 'overview'
  | 'watchlist'
  | 'symboldetail'
  | 'technical'
  | 'screener'
  | 'backtest'
  | 'researchlab'
  | 'macro'
  | 'ideaminer'
  | 'eventstudy'
  | 'selfverify'
  | 'codal'
  | 'lmstudio'
  | 'formulalab'
  | 'features'
  | 'fundamentals'
  | 'settings';

export const App: React.FC = () => {
  const [activeTab, setActiveTab] = useState<ActiveTab>('overview');
  const [selectedSymbol, setSelectedSymbol] = useState<string>('فولاد');
  const [health, setHealth] = useState<EnvelopeResponse<HealthData> | null>(null);
  const [loadingHealth, setLoadingHealth] = useState(false);

  const handleSelectSymbol = (sym: string) => {
    setSelectedSymbol(sym);
    setActiveTab('symboldetail');
  };

  const handleNavigateToTechnical = (sym: string) => {
    setSelectedSymbol(sym);
    setActiveTab('technical');
  };

  const handleNavigateToCodal = (sym: string) => {
    setSelectedSymbol(sym);
    setActiveTab('codal');
  };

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
    <ErrorBoundary>
      <div className="app-container">
      {/* Header */}
      <header className="app-header">
        <div className="brand-area">
          <div className="brand-icon">📈</div>
          <div>
            <h1 className="brand-title">IranMarketMCP ExpertApp</h1>
            <p className="brand-subtitle">
              آزمایشگاه فرمول (P4)، کتابخانه ویژگی‌ها (P5)، تحلیل بنیادی کدال (P6) و موتور قطعی Go
            </p>
          </div>
        </div>
        <div className="header-badges">
          <span className="badge badge-outline">Go 1.26 + Wails v2 + React</span>
          <span className="badge badge-success">Zero-Cloud / 100% Deterministic</span>
        </div>
      </header>

      {/* Navigation Tabs */}
      <nav
        style={{
          display: 'flex',
          gap: '0.5rem',
          padding: '0.75rem 1.5rem',
          backgroundColor: 'var(--bg-card)',
          borderBottom: '1px solid var(--border-color)',
          overflowX: 'auto',
        }}
      >
        <button
          className={`btn ${activeTab === 'overview' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('overview')}
        >
          📊 داشبورد و سلامت
        </button>
        <button
          className={`btn ${activeTab === 'watchlist' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('watchlist')}
        >
          📋 دیده‌بان‌های بازار (Watchlist)
        </button>
        <button
          className={`btn ${activeTab === 'symboldetail' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('symboldetail')}
        >
          🔍 صفحه نماد ({selectedSymbol || 'انتخابی'})
        </button>
        <button
          className={`btn ${activeTab === 'technical' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('technical')}
        >
          📈 تحلیل تکنیکال (Technical)
        </button>
        <button
          className={`btn ${activeTab === 'screener' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('screener')}
        >
          🎯 فیلتر و رتبه‌بندی (Screener)
        </button>
        <button
          className={`btn ${activeTab === 'backtest' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('backtest')}
        >
          ⏳ بکتست و شبیه‌سازی (Backtest)
        </button>
        <button
          className={`btn ${activeTab === 'researchlab' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('researchlab')}
        >
          🔬 آزمایشگاه پژوهش (Research)
        </button>
        <button
          className={`btn ${activeTab === 'macro' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('macro')}
        >
          🌐 متغیرهای کلان (Macro)
        </button>
        <button
          className={`btn ${activeTab === 'ideaminer' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('ideaminer')}
        >
          💡 ایده‌کاوی هوشمند (Miner)
        </button>
        <button
          className={`btn ${activeTab === 'eventstudy' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('eventstudy')}
        >
          📅 رویدادها و ریسک (P3 L2-3)
        </button>
        <button
          className={`btn ${activeTab === 'selfverify' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('selfverify')}
        >
          🎯 خودسنجی روزانه (P1)
        </button>
        <button
          className={`btn ${activeTab === 'codal' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('codal')}
        >
          📑 اطلاعیه‌های کدال (Codal)
        </button>
        <button
          className={`btn ${activeTab === 'lmstudio' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('lmstudio')}
        >
          🤖 دستیار هوشمند (LM Studio)
        </button>
        <button
          className={`btn ${activeTab === 'formulalab' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('formulalab')}
        >
          🧪 آزمایشگاه فرمول (P4)
        </button>
        <button
          className={`btn ${activeTab === 'features' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('features')}
        >
          📚 کتابخانه ویژگی‌ها (P5)
        </button>
        <button
          className={`btn ${activeTab === 'fundamentals' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('fundamentals')}
        >
          📑 تحلیل بنیادی کدال (P6)
        </button>
        <button
          className={`btn ${activeTab === 'settings' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setActiveTab('settings')}
        >
          ⚙️ تنظیمات و سیستم (Settings)
        </button>
      </nav>

      {/* Mandatory Statutory Disclaimer */}
      <div className="disclaimer-banner">
        <strong>⚠️ سلب مسئولیت حقوقی:</strong> کلیه خروجی‌ها و محاسبات صرفاً داده‌های تحلیلی، تاریخی و خام آماری بازار هستند و به هیچ عنوان سیگنال خرید/فروش، هدف قیمتی یا توصیه سرمایه‌گذاری محسوب نمی‌شوند. فعال‌سازی استراتژی‌ها منحصراً نیازمند تأیید صریح مالک در رابط کاربری است.
      </div>

      {/* Main Content Area */}
      <main className="main-content">
        {activeTab === 'overview' && (
          <>
            <HealthCard health={health} loading={loadingHealth} onRefresh={loadHealth} />
            <SymbolSearch onSelectSymbol={handleSelectSymbol} />
          </>
        )}
        {activeTab === 'watchlist' && <WatchlistView onSelectSymbol={handleSelectSymbol} />}
        {activeTab === 'symboldetail' && (
          <SymbolDetailView
            initialSymbol={selectedSymbol || 'فولاد'}
            onBack={() => setActiveTab('watchlist')}
            onNavigateToTechnical={handleNavigateToTechnical}
            onNavigateToCodal={handleNavigateToCodal}
          />
        )}
        {activeTab === 'technical' && (
          <TechnicalAnalysisView
            initialSymbol={selectedSymbol || 'فولاد'}
            onNavigateToSymbol={handleSelectSymbol}
          />
        )}
        {activeTab === 'screener' && (
          <ScreenerView onNavigateToSymbol={handleSelectSymbol} />
        )}
        {activeTab === 'backtest' && (
          <BacktestView onNavigateToSymbol={handleSelectSymbol} />
        )}
        {activeTab === 'researchlab' && <ResearchLabView />}
        {activeTab === 'macro' && <MacroView />}
        {activeTab === 'ideaminer' && <IdeaMinerView />}
        {activeTab === 'eventstudy' && <EventStudyView />}
        {activeTab === 'selfverify' && <SelfVerificationView />}
        {activeTab === 'codal' && (
          <CodalView
            initialSymbol={selectedSymbol || ''}
            onNavigateToSymbol={handleSelectSymbol}
          />
        )}
        {activeTab === 'lmstudio' && <LMStudioView />}
        {activeTab === 'formulalab' && <FormulaLab />}
        {activeTab === 'features' && <FeatureLibrary />}
        {activeTab === 'fundamentals' && <FundamentalsView />}
        {activeTab === 'settings' && <SettingsView />}
      </main>

      {/* Footer */}
      <footer className="app-footer">
        <div>سرور محلی Go 1.26 + Wails v2 IPC | موتور قطعی بدون Eval | عدم نشت آینده Point-in-Time</div>
        <div>نسخه قرارداد خروجی: ۱.۰.۰ | تأیید مالک: انحصاری و الزامی</div>
      </footer>
    </div>
    </ErrorBoundary>
  );
};

export default App;
