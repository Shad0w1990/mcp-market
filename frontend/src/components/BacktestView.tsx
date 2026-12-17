import React, { useEffect, useState } from 'react';
import {
  fetchBacktestStrategiesIPC,
  runBacktestIPC,
} from '../services/wailsBridge';
import {
  BacktestRequest,
  BacktestResult,
  FeeModel,
  StrategyInfo,
} from '../types/envelope';

interface BacktestViewProps {
  onNavigateToSymbol?: (symbol: string) => void;
}

export const BacktestView: React.FC<BacktestViewProps> = ({ onNavigateToSymbol }) => {
  const [strategies, setStrategies] = useState<StrategyInfo[]>([]);
  const [selectedStrategyId, setSelectedStrategyId] = useState<string>('sma_crossover');
  const [loadingStrategies, setLoadingStrategies] = useState<boolean>(false);

  // Configuration State
  const [initialCapital, setInitialCapital] = useState<number>(1_000_000_000);
  const [maxPositions, setMaxPositions] = useState<number>(5);
  const [allocationPct, setAllocationPct] = useState<number>(0.2);
  const [enforceLimitLocks, setEnforceLimitLocks] = useState<boolean>(true);
  const [enforceSuspension, setEnforceSuspension] = useState<boolean>(true);
  const [symbolsInput, setSymbolsInput] = useState<string>('فولاد, فملی, شپنا, خساپا, وبملت');

  const [feeModel, setFeeModel] = useState<FeeModel>({
    buy_fee_rate: 0.003712,
    sell_fee_rate: 0.008800,
    slippage_rate: 0.001000,
    daily_price_limit_pct: 0.050000,
  });

  const [strategyParams, setStrategyParams] = useState<Record<string, number>>({
    fast_period: 10,
    slow_period: 30,
  });

  // Execution & Result State
  const [running, setRunning] = useState<boolean>(false);
  const [result, setResult] = useState<BacktestResult | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [activeTab, setActiveTab] = useState<'equity' | 'sectors' | 'liquidity' | 'trades'>('equity');
  const [tradeFilter, setTradeFilter] = useState<string>('');

  useEffect(() => {
    loadStrategies();
  }, []);

  const loadStrategies = async () => {
    setLoadingStrategies(true);
    try {
      const resp = await fetchBacktestStrategiesIPC();
      if (resp.status === 'success' && resp.data) {
        setStrategies(resp.data);
        if (Array.isArray(resp.data) && resp.data.length > 0) {
          const first = resp.data[0];
          setSelectedStrategyId(first.id);
          setStrategyParams(first.default_params || {});
        }
      }
    } catch (e: any) {
      console.error('Failed to load backtest strategies:', e);
    } finally {
      setLoadingStrategies(false);
    }
  };

  const handleStrategyChange = (stratId: string) => {
    setSelectedStrategyId(stratId);
    const found = strategies.find((s) => s.id === stratId);
    if (found && found.default_params) {
      setStrategyParams(found.default_params);
    }
  };

  const handleParamChange = (paramKey: string, val: number) => {
    setStrategyParams((prev) => ({
      ...prev,
      [paramKey]: val,
    }));
  };

  const handleRunBacktest = async () => {
    setRunning(true);
    setErrorMsg(null);

    const parsedSymbols = symbolsInput
      .split(/[,;\s]+/)
      .map((s) => s.trim())
      .filter((s) => s.length > 0);

    const req: BacktestRequest = {
      strategy_id: selectedStrategyId,
      initial_capital: initialCapital,
      max_positions: maxPositions,
      allocation_pct: allocationPct,
      enforce_limit_locks: enforceLimitLocks,
      enforce_suspension: enforceSuspension,
      symbols: parsedSymbols,
      fee_model: feeModel,
      parameters: strategyParams,
    };

    try {
      const resp = await runBacktestIPC(req);
      if (resp.status === 'success' && resp.data) {
        setResult(resp.data);
      } else {
        setErrorMsg(resp.error?.message || 'خطا در شبیه‌سازی بک‌تست');
      }
    } catch (e: any) {
      setErrorMsg(e?.message || 'خطا در ارتباط با موتور بک‌تست دسکتاپ');
    } finally {
      setRunning(false);
    }
  };

  // Filtered trades
  const filteredTrades = (result?.trades || []).filter((t) => {
    if (!tradeFilter.trim()) return true;
    const q = tradeFilter.trim().toLowerCase();
    return (
      t.symbol.toLowerCase().includes(q) ||
      t.sector.toLowerCase().includes(q) ||
      t.id.toLowerCase().includes(q)
    );
  });

  // Render SVG Equity Curve
  const renderEquityChart = () => {
    if (!result || !result.equity_curve || result.equity_curve.length < 2) {
      return (
        <div className="h-64 flex items-center justify-center text-slate-500 text-xs">
          داده‌های کافی برای ترسیم نمودار یافت نشد
        </div>
      );
    }

    const data = result.equity_curve;
    const width = 800;
    const height = 250;
    const padLeft = 85;
    const padRight = 30;
    const padTop = 20;
    const padBottom = 30;

    const equities = data.map((d) => d.total_equity);
    const benchmarks = data.map((d) => d.benchmark_value);
    const allVals = [...equities, ...benchmarks];

    const minVal = Math.min(...allVals) * 0.98;
    const maxVal = Math.max(...allVals) * 1.02;
    const range = maxVal - minVal || 1;

    const chartWidth = width - padLeft - padRight;
    const chartHeight = height - padTop - padBottom;

    const pointsEq = data.map((d, idx) => {
      const x = padLeft + (idx / (data.length - 1)) * chartWidth;
      const y = padTop + chartHeight - ((d.total_equity - minVal) / range) * chartHeight;
      return `${x},${y}`;
    });

    const pointsBm = data.map((d, idx) => {
      const x = padLeft + (idx / (data.length - 1)) * chartWidth;
      const y = padTop + chartHeight - ((d.benchmark_value - minVal) / range) * chartHeight;
      return `${x},${y}`;
    });

    const formatYVal = (val: number) => {
      if (val >= 1e12) return `${(val / 1e12).toFixed(2)} همت`;
      if (val >= 1e9) return `${(val / 1e9).toFixed(1)} م.م ریال`;
      if (val >= 1e6) return `${(val / 1e6).toFixed(0)} م ریال`;
      return val.toLocaleString('fa-IR');
    };

    const midVal = (minVal + maxVal) / 2;
    const yTop = padTop;
    const yMid = padTop + chartHeight / 2;
    const yBottom = padTop + chartHeight;

    return (
      <div className="space-y-2">
        <div className="flex items-center justify-between text-xs text-slate-400 px-2">
          <div className="flex items-center gap-4">
            <div className="flex items-center gap-1.5">
              <span className="w-3 h-0.5 bg-sky-400 inline-block"></span>
              <span className="text-sky-300 font-semibold">ارزش پرتفوی استراتژی (Strategy Equity)</span>
            </div>
            <div className="flex items-center gap-1.5">
              <span className="w-3 h-0.5 bg-amber-400 inline-block border-dashed"></span>
              <span className="text-amber-300 font-semibold">شاخص هم‌وزن بازار (Benchmark)</span>
            </div>
          </div>
          <span className="font-mono text-[11px] text-slate-400">تعداد روزها: {data.length} روز کاری</span>
        </div>

        <div className="bg-slate-900/90 border border-slate-700/60 rounded-xl p-3 shadow-inner overflow-hidden">
          <svg viewBox={`0 0 ${width} ${height}`} className="w-full h-64 overflow-visible">
            {/* Grid lines & Y-axis scale labels */}
            <line x1={padLeft} y1={yTop} x2={width - padRight} y2={yTop} stroke="#334155" strokeDasharray="3 3" />
            <text x={padLeft - 10} y={yTop + 4} textAnchor="end" fill="#94a3b8" fontSize="10" fontFamily="sans-serif">
              {formatYVal(maxVal)}
            </text>

            <line x1={padLeft} y1={yMid} x2={width - padRight} y2={yMid} stroke="#334155" strokeDasharray="3 3" />
            <text x={padLeft - 10} y={yMid + 4} textAnchor="end" fill="#94a3b8" fontSize="10" fontFamily="sans-serif">
              {formatYVal(midVal)}
            </text>

            <line x1={padLeft} y1={yBottom} x2={width - padRight} y2={yBottom} stroke="#334155" strokeDasharray="3 3" />
            <text x={padLeft - 10} y={yBottom + 4} textAnchor="end" fill="#94a3b8" fontSize="10" fontFamily="sans-serif">
              {formatYVal(minVal)}
            </text>

            {/* Benchmark Path */}
            <polyline
              fill="none"
              stroke="#fbbf24"
              strokeWidth="2"
              strokeDasharray="4 4"
              opacity="0.8"
              points={pointsBm.join(' ')}
            />

            {/* Strategy Equity Path */}
            <polyline
              fill="none"
              stroke="#38bdf8"
              strokeWidth="2.5"
              points={pointsEq.join(' ')}
            />

            {/* X-axis date labels */}
            <text x={padLeft} y={height - 6} textAnchor="start" fill="#64748b" fontSize="10" fontFamily="monospace">
              {data[0]?.date || ''}
            </text>
            <text x={padLeft + chartWidth / 2} y={height - 6} textAnchor="middle" fill="#64748b" fontSize="10" fontFamily="monospace">
              {data[Math.floor(data.length / 2)]?.date || ''}
            </text>
            <text x={width - padRight} y={height - 6} textAnchor="end" fill="#64748b" fontSize="10" fontFamily="monospace">
              {data[data.length - 1]?.date || ''}
            </text>
          </svg>
        </div>
      </div>
    );
  };

  const selectedStrategy = strategies.find((s) => s.id === selectedStrategyId);

  return (
    <div className="space-y-6 text-slate-100 pb-12" dir="rtl">
      {/* Top Banner & Control Bar */}
      <div className="bg-slate-800/80 backdrop-blur border border-slate-700/60 rounded-xl p-5 shadow-lg">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div className="space-y-1">
            <div className="flex items-center gap-3">
              <span className="text-2xl">⏳</span>
              <h2 className="text-xl font-bold text-white tracking-tight">
                موتور قطعی بک‌تست و شبیه‌سازی تاریخی (TSE Backtest Engine)
              </h2>
              <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-sky-500/20 text-sky-400 border border-sky-500/30">
                100% قطعی • بدون نشت آینده • رعایت قفل صفوف و کارمزد
              </span>
            </div>
            <p className="text-xs text-slate-400">
              تولید سیگنال در پایان روز t • اجرای سفارش در روز t+1 با اعمال قفل صف خرید/فروش، توقف نماد، اسلیپیج و کارمزد استاندارد بورس
            </p>
          </div>

          <button
            onClick={handleRunBacktest}
            disabled={running || loadingStrategies}
            className="px-6 py-3 bg-gradient-to-r from-sky-600 to-indigo-600 hover:from-sky-500 hover:to-indigo-500 text-white rounded-lg text-sm font-semibold transition-all shadow-lg shadow-sky-600/25 flex items-center gap-2 disabled:opacity-50"
          >
            {running ? (
              <>
                <span className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></span>
                در حال اجرای شبیه‌سازی...
              </>
            ) : (
              <>
                <span>▶️</span>
                اجرای بک‌تست تاریخی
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

      {/* Configuration & Parameters Grid */}
      <div className="bg-slate-850 bg-slate-900/80 border border-slate-700/70 rounded-xl p-5 shadow-md">
        <h3 className="text-sm font-bold text-slate-200 mb-4 flex items-center gap-2">
          <span>⚙️</span>
          تنظیمات استراتژی و مدل ریزساختار معاملات
        </h3>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          {/* Strategy Selector */}
          <div>
            <label className="block text-xs text-slate-400 mb-1">استراتژی معاملاتی:</label>
            <select
              value={selectedStrategyId}
              onChange={(e) => handleStrategyChange(e.target.value)}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-sky-500"
            >
              {strategies.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </select>
            {selectedStrategy && (
              <p className="text-[11px] text-slate-500 mt-1 line-clamp-2 leading-relaxed">
                {selectedStrategy.description}
              </p>
            )}
          </div>

          {/* Initial Capital */}
          <div>
            <label className="block text-xs text-slate-400 mb-1">سرمایه اولیه (ریال):</label>
            <input
              type="number"
              dir="ltr"
              value={initialCapital}
              onChange={(e) => setInitialCapital(parseFloat(e.target.value) || 100_000_000)}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-xs font-mono text-slate-100 focus:outline-none focus:border-sky-500"
            />
            <span className="text-[10px] text-slate-500 block mt-1">
              معادل: {(initialCapital / 10_000_000).toLocaleString('fa-IR')} میلیون تومان
            </span>
          </div>

          {/* Universe Symbols */}
          <div>
            <label className="block text-xs text-slate-400 mb-1">دنیای نمادها (Universe):</label>
            <input
              type="text"
              value={symbolsInput}
              onChange={(e) => setSymbolsInput(e.target.value)}
              placeholder="فولاد, فملی, شپنا, خساپا, وبملت"
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-sky-500"
            />
            <span className="text-[10px] text-slate-500 block mt-1">
              در صورت نبود داده، از Sample Universe استفاده می‌شود
            </span>
          </div>

          {/* Max Positions & Allocation */}
          <div>
            <label className="block text-xs text-slate-400 mb-1">
              حداکثر موقعیت همزمان: {maxPositions} (تخصیص {Math.round(allocationPct * 100)}٪)
            </label>
            <input
              type="range"
              min={1}
              max={10}
              value={maxPositions}
              onChange={(e) => {
                const mp = parseInt(e.target.value) || 1;
                setMaxPositions(mp);
                setAllocationPct(1.0 / mp);
              }}
              className="w-full accent-sky-500 cursor-pointer"
            />
          </div>
        </div>

        {/* TSE Micro-structure Guards & Fees */}
        <div className="mt-4 pt-4 border-t border-slate-800 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 items-center">
          <label className="flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
            <input
              type="checkbox"
              checked={enforceLimitLocks}
              onChange={(e) => setEnforceLimitLocks(e.target.checked)}
              className="rounded border-slate-700 text-sky-600 focus:ring-0 cursor-pointer w-4 h-4"
            />
            <span>قفل صفوف خرید/فروش (رد سفارش در صف قفل)</span>
          </label>

          <label className="flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
            <input
              type="checkbox"
              checked={enforceSuspension}
              onChange={(e) => setEnforceSuspension(e.target.checked)}
              className="rounded border-slate-700 text-sky-600 focus:ring-0 cursor-pointer w-4 h-4"
            />
            <span>توقف نماد (رد سفارش در حجم صفر/نماد متوقف)</span>
          </label>

          <div>
            <span className="text-[11px] text-slate-400 block mb-1">
              کارمزد خرید ({feeModel.buy_fee_rate * 100}٪) و فروش ({feeModel.sell_fee_rate * 100}٪):
            </span>
            <div className="flex gap-2">
              <input
                type="number"
                step="0.0001"
                dir="ltr"
                value={feeModel.buy_fee_rate}
                onChange={(e) => setFeeModel({ ...feeModel, buy_fee_rate: parseFloat(e.target.value) || 0 })}
                className="w-1/2 bg-slate-800 border border-slate-700 rounded px-2 py-1 text-xs font-mono text-slate-200"
                title="کارمزد خرید"
              />
              <input
                type="number"
                step="0.0001"
                dir="ltr"
                value={feeModel.sell_fee_rate}
                onChange={(e) => setFeeModel({ ...feeModel, sell_fee_rate: parseFloat(e.target.value) || 0 })}
                className="w-1/2 bg-slate-800 border border-slate-700 rounded px-2 py-1 text-xs font-mono text-slate-200"
                title="کارمزد فروش و مالیات"
              />
            </div>
          </div>

          {/* Dynamic Strategy Params */}
          <div>
            <span className="text-[11px] text-slate-400 block mb-1">پارامترهای متغیر استراتژی:</span>
            <div className="flex gap-2">
              {Object.keys(strategyParams).map((pKey) => (
                <div key={pKey} className="flex-1">
                  <input
                    type="number"
                    dir="ltr"
                    value={strategyParams[pKey]}
                    onChange={(e) => handleParamChange(pKey, parseFloat(e.target.value) || 0)}
                    placeholder={pKey}
                    title={pKey}
                    className="w-full bg-slate-800 border border-slate-700 rounded px-2 py-1 text-xs font-mono text-emerald-300"
                  />
                  <span className="text-[9px] text-slate-500 block truncate">{pKey}</span>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>

      {/* Results Dashboard */}
      {result && (
        <div className="space-y-6">
          {/* Key Metrics Cards */}
          <div className="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-3">
            {/* Total Return */}
            <div className="bg-slate-800/90 border border-slate-700/60 rounded-xl p-3.5 shadow-sm">
              <span className="text-[11px] text-slate-400 block">بازده کل استراتژی</span>
              <div
                className={`text-lg font-bold font-mono mt-1 ${
                  result.metrics.total_return_pct >= 0 ? 'text-emerald-400' : 'text-rose-400'
                }`}
              >
                {result.metrics.total_return_pct >= 0 ? '+' : ''}
                {result.metrics.total_return_pct.toFixed(2)}٪
              </div>
              <span className="text-[10px] text-slate-500 block mt-0.5">
                CAGR: {result.metrics.cagr.toFixed(1)}٪
              </span>
            </div>

            {/* Benchmark Return */}
            <div className="bg-slate-800/90 border border-slate-700/60 rounded-xl p-3.5 shadow-sm">
              <span className="text-[11px] text-slate-400 block">بازده شاخص بازار</span>
              <div
                className={`text-lg font-bold font-mono mt-1 ${
                  result.metrics.benchmark_return_pct >= 0 ? 'text-emerald-400' : 'text-rose-400'
                }`}
              >
                {result.metrics.benchmark_return_pct >= 0 ? '+' : ''}
                {result.metrics.benchmark_return_pct.toFixed(2)}٪
              </div>
              <span className="text-[10px] text-slate-500 block mt-0.5">
                آلفا: {result.metrics.alpha.toFixed(1)}٪ | بتا: {result.metrics.beta.toFixed(2)}
              </span>
            </div>

            {/* Sharpe & Sortino */}
            <div className="bg-slate-800/90 border border-slate-700/60 rounded-xl p-3.5 shadow-sm">
              <span className="text-[11px] text-slate-400 block">نسبت شارپ (Sharpe)</span>
              <div className="text-lg font-bold font-mono text-sky-400 mt-1">
                {result.metrics.sharpe_ratio.toFixed(2)}
              </div>
              <span className="text-[10px] text-slate-500 block mt-0.5">
                سورتینو: {result.metrics.sortino_ratio.toFixed(2)}
              </span>
            </div>

            {/* Max Drawdown */}
            <div className="bg-slate-800/90 border border-slate-700/60 rounded-xl p-3.5 shadow-sm">
              <span className="text-[11px] text-slate-400 block">حداکثر افت (Max DD)</span>
              <div className="text-lg font-bold font-mono text-rose-400 mt-1">
                -{result.metrics.max_drawdown_pct.toFixed(2)}٪
              </div>
              <span className="text-[10px] text-slate-500 block mt-0.5">
                طول افت: {result.metrics.max_drawdown_days} روز
              </span>
            </div>

            {/* Win Rate & Profit Factor */}
            <div className="bg-slate-800/90 border border-slate-700/60 rounded-xl p-3.5 shadow-sm">
              <span className="text-[11px] text-slate-400 block">نرخ برد (Win Rate)</span>
              <div className="text-lg font-bold font-mono text-emerald-400 mt-1">
                {result.metrics.win_rate_pct.toFixed(1)}٪
              </div>
              <span className="text-[10px] text-slate-500 block mt-0.5">
                Profit Factor: {result.metrics.profit_factor.toFixed(2)}
              </span>
            </div>

            {/* Trades Count & Fees */}
            <div className="bg-slate-800/90 border border-slate-700/60 rounded-xl p-3.5 shadow-sm">
              <span className="text-[11px] text-slate-400 block">تعداد معاملات بسته</span>
              <div className="text-lg font-bold font-mono text-slate-100 mt-1">
                {result.metrics.total_trades}
              </div>
              <span className="text-[10px] text-slate-500 block mt-0.5">
                کارمزد: {(result.metrics.total_fees_paid / 10_000_000).toFixed(2)} م تومان
              </span>
            </div>
          </div>

          {/* Visualization & Breakdown Tabs */}
          <div className="bg-slate-800/90 backdrop-blur border border-slate-700/70 rounded-xl overflow-hidden shadow-lg">
            <div className="flex items-center gap-2 border-b border-slate-700/60 p-2 bg-slate-900/60">
              <button
                onClick={() => setActiveTab('equity')}
                className={`px-4 py-2 rounded-lg text-xs font-semibold transition-all ${
                  activeTab === 'equity'
                    ? 'bg-sky-600 text-white shadow'
                    : 'text-slate-400 hover:text-slate-200'
                }`}
              >
                📈 نمودار منحنی دارایی (Equity Curve)
              </button>
              <button
                onClick={() => setActiveTab('trades')}
                className={`px-4 py-2 rounded-lg text-xs font-semibold transition-all ${
                  activeTab === 'trades'
                    ? 'bg-sky-600 text-white shadow'
                    : 'text-slate-400 hover:text-slate-200'
                }`}
              >
                📋 تاریخچه و لاگ معاملات ({result.trades?.length || 0})
              </button>
              <button
                onClick={() => setActiveTab('sectors')}
                className={`px-4 py-2 rounded-lg text-xs font-semibold transition-all ${
                  activeTab === 'sectors'
                    ? 'bg-sky-600 text-white shadow'
                    : 'text-slate-400 hover:text-slate-200'
                }`}
              >
                🏭 تفکیک بر پایه صنایع ({result.sector_breakdown?.length || 0})
              </button>
              <button
                onClick={() => setActiveTab('liquidity')}
                className={`px-4 py-2 rounded-lg text-xs font-semibold transition-all ${
                  activeTab === 'liquidity'
                    ? 'bg-sky-600 text-white shadow'
                    : 'text-slate-400 hover:text-slate-200'
                }`}
              >
                💧 دهک‌های ده‌گانه نقدشوندگی (Deciles)
              </button>
            </div>

            <div className="p-5">
              {/* Tab 1: Equity Curve */}
              {activeTab === 'equity' && renderEquityChart()}

              {/* Tab 2: Trade History */}
              {activeTab === 'trades' && (
                <div className="space-y-3">
                  <div className="flex items-center justify-between gap-4">
                    <input
                      type="text"
                      value={tradeFilter}
                      onChange={(e) => setTradeFilter(e.target.value)}
                      placeholder="جستجو در نماد، صنعت یا شناسه معامله..."
                      className="w-72 bg-slate-900 border border-slate-700 rounded-lg px-3 py-1.5 text-xs text-slate-100 placeholder-slate-500 focus:outline-none focus:border-sky-500"
                    />
                    <span className="text-xs text-slate-400 font-mono">
                      نمایش {filteredTrades.length} از {(result.trades?.length || 0)} معامله
                    </span>
                  </div>

                  <div className="overflow-x-auto rounded-lg border border-slate-700/60 max-h-96 overflow-y-auto">
                    <table className="w-full text-right text-xs">
                      <thead className="bg-slate-900 text-slate-400 font-semibold sticky top-0">
                        <tr>
                          <th className="p-2.5">شناسه</th>
                          <th className="p-2.5">نماد</th>
                          <th className="p-2.5">صنعت</th>
                          <th className="p-2.5">جهت</th>
                          <th className="p-2.5">تاریخ</th>
                          <th className="p-2.5">قیمت اجرا</th>
                          <th className="p-2.5">تعداد سهم</th>
                          <th className="p-2.5">ارزش ناخالص</th>
                          <th className="p-2.5">کارمزد</th>
                          <th className="p-2.5">سود/زیان (ریال)</th>
                          <th className="p-2.5">دلیل سیگنال</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-slate-800 text-slate-200">
                        {filteredTrades.map((tr) => (
                          <tr key={tr.id} className="hover:bg-slate-750 transition-colors">
                            <td className="p-2.5 font-mono text-slate-400">{tr.id}</td>
                            <td
                              className="p-2.5 font-bold text-sky-400 cursor-pointer hover:underline"
                              onClick={() => onNavigateToSymbol && onNavigateToSymbol(tr.symbol)}
                            >
                              {tr.symbol}
                            </td>
                            <td className="p-2.5 text-slate-400">{tr.sector}</td>
                            <td className="p-2.5">
                              <span
                                className={`px-2 py-0.5 rounded text-[10px] font-semibold ${
                                  tr.side === 'BUY'
                                    ? 'bg-emerald-500/20 text-emerald-400 border border-emerald-500/30'
                                    : 'bg-rose-500/20 text-rose-400 border border-rose-500/30'
                                }`}
                              >
                                {tr.side === 'BUY' ? 'خرید' : 'فروش'}
                              </span>
                            </td>
                            <td className="p-2.5 font-mono">{tr.date}</td>
                            <td className="p-2.5 font-mono">{tr.price.toLocaleString('fa-IR')}</td>
                            <td className="p-2.5 font-mono">{tr.shares.toLocaleString('fa-IR')}</td>
                            <td className="p-2.5 font-mono">{tr.gross_amount.toLocaleString('fa-IR')}</td>
                            <td className="p-2.5 font-mono text-slate-400">{Math.round(tr.fee).toLocaleString('fa-IR')}</td>
                            <td className="p-2.5 font-mono">
                              {tr.pnl !== undefined ? (
                                <span className={tr.pnl >= 0 ? 'text-emerald-400 font-bold' : 'text-rose-400 font-bold'}>
                                  {tr.pnl >= 0 ? '+' : ''}
                                  {Math.round(tr.pnl).toLocaleString('fa-IR')} (
                                  {tr.pnl_pct ? tr.pnl_pct.toFixed(1) : '0'}٪)
                                </span>
                              ) : (
                                <span className="text-slate-500">-</span>
                              )}
                            </td>
                            <td className="p-2.5 text-slate-400 truncate max-w-xs" title={tr.reason}>
                              {tr.reason}
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                </div>
              )}

              {/* Tab 3: Sector Breakdown */}
              {activeTab === 'sectors' && (
                <div className="overflow-x-auto rounded-lg border border-slate-700/60">
                  <table className="w-full text-right text-xs">
                    <thead className="bg-slate-900 text-slate-400 font-semibold">
                      <tr>
                        <th className="p-3">صنعت</th>
                        <th className="p-3">تعداد معاملات</th>
                        <th className="p-3">معاملات برنده</th>
                        <th className="p-3">نرخ برد (Win Rate)</th>
                        <th className="p-3">سود/زیان محقق‌شده (ریال)</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-800 text-slate-200">
                      {(result.sector_breakdown || []).map((sb, idx) => (
                        <tr key={idx} className="hover:bg-slate-750">
                          <td className="p-3 font-semibold text-slate-100">{sb.sector}</td>
                          <td className="p-3 font-mono">{sb.total_trades}</td>
                          <td className="p-3 font-mono text-emerald-400">{sb.winning_count}</td>
                          <td className="p-3 font-mono font-bold text-sky-400">{sb.win_rate_pct.toFixed(1)}٪</td>
                          <td
                            className={`p-3 font-mono font-bold ${
                              sb.realized_pnl >= 0 ? 'text-emerald-400' : 'text-rose-400'
                            }`}
                          >
                            {sb.realized_pnl >= 0 ? '+' : ''}
                            {Math.round(sb.realized_pnl).toLocaleString('fa-IR')}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}

              {/* Tab 4: Liquidity Deciles */}
              {activeTab === 'liquidity' && (
                <div className="space-y-4">
                  <p className="text-xs text-slate-400 leading-relaxed">
                    تحلیل دهک‌های ده‌گانه نقدشوندگی (Deciles): دهک ۱ کمترین ارزش معاملات بازار و دهک ۱۰ بیشترین نقدشوندگی را نشان می‌دهد. استراتژی‌های کمی واقعی باید پایداری خود را در دهک‌های نقدشونده اثبات کنند تا از تورش بقا و نقدشوندگی کاذب جلوگیری شود.
                  </p>
                  <div className="grid grid-cols-2 md:grid-cols-5 gap-3">
                    {(result.liquidity_breakdown || []).map((lb) => (
                      <div
                        key={lb.decile}
                        className="bg-slate-900/80 border border-slate-700/60 rounded-lg p-3 text-center space-y-1"
                      >
                        <span className="text-[11px] font-semibold text-slate-400">دهک {lb.decile}</span>
                        <div className="text-xs font-mono text-slate-300">
                          {lb.total_trades} معامله
                        </div>
                        <div className="text-xs font-mono text-emerald-400 font-bold">
                          برد: {lb.win_rate_pct.toFixed(0)}٪
                        </div>
                        <div
                          className={`text-[11px] font-mono ${
                            lb.realized_pnl >= 0 ? 'text-emerald-400' : 'text-rose-400'
                          }`}
                        >
                          {lb.realized_pnl !== 0
                            ? `${(lb.realized_pnl / 1_000_000).toFixed(1)} م`
                            : '۰'}
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>
          </div>

          {/* Statutory Disclaimer Banner */}
          <div className="bg-slate-900/90 border border-slate-700/50 rounded-xl p-4 text-xs text-slate-400 leading-relaxed shadow-sm">
            <div className="flex items-start gap-2.5">
              <span className="text-base text-amber-400">⚖️</span>
              <div>
                <span className="font-semibold text-slate-300">سلب مسئولیت قانونی و الزامات رگولاتوری: </span>
                {result.statutory_disclaimer}
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
