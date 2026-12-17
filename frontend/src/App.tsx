import React, { Suspense, lazy, useEffect, useState } from 'react';
import { ErrorBoundary } from './components/ErrorBoundary';
import { HealthCard } from './components/HealthCard';
import { SymbolSearch } from './components/SymbolSearch';
import { fetchHealth } from './services/wailsBridge';
import { EnvelopeResponse, HealthData } from './types/envelope';

function lazyView<K extends string, P>(
  loader: () => Promise<Record<K, React.ComponentType<P>>>,
  exportName: K
) {
  return lazy(async () => {
    const mod = await loader();
    return { default: mod[exportName] };
  });
}

const BacktestView = lazyView(() => import('./components/BacktestView'), 'BacktestView');
const CodalView = lazyView(() => import('./components/CodalView'), 'CodalView');
const EventStudyView = lazyView(() => import('./components/EventStudyView'), 'EventStudyView');
const FeatureLibrary = lazyView(() => import('./components/FeatureLibrary'), 'FeatureLibrary');
const FormulaLab = lazyView(() => import('./components/FormulaLab'), 'FormulaLab');
const FundamentalsView = lazyView(() => import('./components/FundamentalsView'), 'FundamentalsView');
const GoldenView = lazyView(() => import('./components/GoldenView'), 'GoldenView');
const IdeaMinerView = lazyView(() => import('./components/IdeaMinerView'), 'IdeaMinerView');
const LMStudioView = lazyView(() => import('./components/LMStudioView'), 'LMStudioView');
const MacroView = lazyView(() => import('./components/MacroView'), 'MacroView');
const ResearchLabView = lazyView(() => import('./components/ResearchLabView'), 'ResearchLabView');
const ScreenerView = lazyView(() => import('./components/ScreenerView'), 'ScreenerView');
const SelfVerificationView = lazyView(() => import('./components/SelfVerificationView'), 'SelfVerificationView');
const SettingsView = lazyView(() => import('./components/SettingsView'), 'SettingsView');
const SymbolDetailView = lazyView(() => import('./components/SymbolDetailView'), 'SymbolDetailView');
const TechnicalAnalysisView = lazyView(() => import('./components/TechnicalAnalysisView'), 'TechnicalAnalysisView');
const WatchlistView = lazyView(() => import('./components/WatchlistView'), 'WatchlistView');

type ActiveTab =
  | 'overview'
  | 'golden'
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

interface TabItem {
  id: ActiveTab;
  label: string;
  icon: string;
  isGolden?: boolean;
}

interface NavCategory {
  id: string;
  title: string;
  icon: string;
  tabs: TabItem[];
}

const NAV_CATEGORIES: NavCategory[] = [
  {
    id: 'market',
    title: 'پایش و دیده‌بان بازار',
    icon: '📊',
    tabs: [
      { id: 'overview', label: 'داشبورد سلامت', icon: '📊' },
      { id: 'golden', label: 'گزینش طلایی (Golden)', icon: '🏆', isGolden: true },
      { id: 'watchlist', label: 'دیده‌بان‌ها (Watchlist)', icon: '📋' },
      { id: 'symboldetail', label: 'صفحه نماد', icon: '🔍' },
    ],
  },
  {
    id: 'analysis',
    title: 'تحلیل و فیلترها',
    icon: '🎯',
    tabs: [
      { id: 'screener', label: 'فیلتر و رتبه‌بندی', icon: '🎯' },
      { id: 'technical', label: 'تحلیل تکنیکال', icon: '📈' },
      { id: 'fundamentals', label: 'تحلیل بنیادی (P6)', icon: '📑' },
      { id: 'codal', label: 'اطلاعیه‌های کدال', icon: '📄' },
    ],
  },
  {
    id: 'strategy',
    title: 'استراتژی و آزمایشگاه',
    icon: '🧪',
    tabs: [
      { id: 'backtest', label: 'بکتست و شبیه‌سازی', icon: '⏳' },
      { id: 'researchlab', label: 'آزمایشگاه پژوهش', icon: '🔬' },
      { id: 'formulalab', label: 'فرمول‌لب (P4)', icon: '🧪' },
      { id: 'features', label: 'کتابخانه ویژگی‌ها (P5)', icon: '📚' },
      { id: 'selfverify', label: 'خودسنجی روزانه (P1)', icon: '🎯' },
    ],
  },
  {
    id: 'ai_macro',
    title: 'هوش مصنوعی و سیستم',
    icon: '🤖',
    tabs: [
      { id: 'lmstudio', label: 'دستیار هوشمند (LM Studio)', icon: '🤖' },
      { id: 'macro', label: 'متغیرهای کلان', icon: '🌐' },
      { id: 'ideaminer', label: 'ایده‌کاوی هوشمند', icon: '💡' },
      { id: 'eventstudy', label: 'رویدادها و ریسک', icon: '📅' },
      { id: 'settings', label: 'تنظیمات و سیستم', icon: '⚙️' },
    ],
  },
];

export const App: React.FC = () => {
  const [activeTab, setActiveTab] = useState<ActiveTab>('overview');
  const [activeCategory, setActiveCategory] = useState<string>('market');
  const [selectedSymbol, setSelectedSymbol] = useState<string>('فولاد');
  const [health, setHealth] = useState<EnvelopeResponse<HealthData> | null>(null);
  const [loadingHealth, setLoadingHealth] = useState(false);

  const selectTab = (tab: ActiveTab) => {
    setActiveTab(tab);
    for (const cat of NAV_CATEGORIES) {
      if (cat.tabs.some((t) => t.id === tab)) {
        setActiveCategory(cat.id);
        break;
      }
    }
  };

  const handleSelectSymbol = (sym: string) => {
    setSelectedSymbol(sym);
    selectTab('symboldetail');
  };

  const handleNavigateToTechnical = (sym: string) => {
    setSelectedSymbol(sym);
    selectTab('technical');
  };

  const handleNavigateToCodal = (sym: string) => {
    setSelectedSymbol(sym);
    selectTab('codal');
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

  const currentCategory = NAV_CATEGORIES.find((c) => c.id === activeCategory) || NAV_CATEGORIES[0];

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

      {/* Scroll-Free Categorized Navigation */}
      <nav className="nav-header-card">
        {/* Row 1: Strategic Categories + Permanent Golden Access */}
        <div className="nav-category-row">
          <div className="nav-cat-groups">
            {NAV_CATEGORIES.map((cat) => {
              const isCatActive = activeCategory === cat.id;
              return (
                <button
                  key={cat.id}
                  className={`nav-cat-btn ${isCatActive ? 'active' : ''}`}
                  onClick={() => {
                    setActiveCategory(cat.id);
                    if (!cat.tabs.some((t) => t.id === activeTab)) {
                      setActiveTab(cat.tabs[0].id);
                    }
                  }}
                >
                  <span>{cat.icon}</span>
                  <span>{cat.title}</span>
                </button>
              );
            })}
          </div>

          <button
            className={`nav-golden-badge ${activeTab === 'golden' ? 'active' : ''}`}
            onClick={() => selectTab('golden')}
          >
            🏆 گزینش طلایی (Golden Picks)
          </button>
        </div>

        {/* Row 2: Sub-tabs of Active Category - Single-line Pills */}
        <div className="nav-tabs-row">
          {currentCategory.tabs.map((tab) => {
            const isTabActive = activeTab === tab.id;
            return (
              <button
                key={tab.id}
                className={`nav-tab-pill ${isTabActive ? 'active' : ''} ${tab.isGolden ? 'golden' : ''}`}
                onClick={() => selectTab(tab.id)}
              >
                <span>{tab.icon}</span>
                <span>{tab.id === 'symboldetail' ? `شناسنامه نماد (${selectedSymbol || 'انتخابی'})` : tab.label}</span>
              </button>
            );
          })}
        </div>
      </nav>

      {/* Mandatory Statutory Disclaimer */}
      <div className="disclaimer-banner">
        <strong>⚠️ سلب مسئولیت حقوقی:</strong> کلیه خروجی‌ها و محاسبات صرفاً داده‌های تحلیلی، تاریخی و خام آماری بازار هستند و به هیچ عنوان سیگنال خرید/فروش، هدف قیمتی یا توصیه سرمایه‌گذاری محسوب نمی‌شوند. فعال‌سازی استراتژی‌ها منحصراً نیازمند تأیید صریح مالک در رابط کاربری است.
      </div>

      {/* Main Content Area */}
      <main className="main-content">
        <Suspense
          fallback={
            <div className="loading-state">
              <div className="spinner" />
              <span>در حال بارگذاری نما...</span>
            </div>
          }
        >
        {activeTab === 'overview' && (
          <div className="overview-grid">
            <HealthCard health={health} loading={loadingHealth} onRefresh={loadHealth} />
            <SymbolSearch onSelectSymbol={handleSelectSymbol} />
          </div>
        )}
        {activeTab === 'golden' && <GoldenView onNavigateToSymbol={handleSelectSymbol} />}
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
        </Suspense>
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
