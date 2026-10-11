import { Component, ErrorInfo, ReactNode } from 'react';

interface Props {
  children: ReactNode;
}

interface State {
  hasError: boolean;
  error: Error | null;
  errorInfo: ErrorInfo | null;
}

export class ErrorBoundary extends Component<Props, State> {
  constructor(props: Props) {
    super(props);
    this.state = {
      hasError: false,
      error: null,
      errorInfo: null,
    };
  }

  static getDerivedStateFromError(error: Error): State {
    return {
      hasError: true,
      error,
      errorInfo: null,
    };
  }

  componentDidCatch(error: Error, errorInfo: ErrorInfo) {
    console.error('ErrorBoundary caught unhandled frontend error:', error, errorInfo);
    this.setState({
      error,
      errorInfo,
    });
  }

  handleReload = () => {
    window.location.reload();
  };

  handleResetState = () => {
    this.setState({
      hasError: false,
      error: null,
      errorInfo: null,
    });
  };

  render() {
    if (this.state.hasError) {
      return (
        <div
          dir="rtl"
          className="min-h-screen bg-slate-950 text-gray-100 flex items-center justify-center p-6 font-sans"
        >
          <div className="max-w-2xl w-full bg-slate-900 border border-rose-800/80 rounded-3xl p-8 shadow-2xl space-y-6">
            <div className="flex items-center gap-4 border-b border-slate-800 pb-5">
              <span className="text-4xl">🛡️</span>
              <div>
                <h1 className="text-xl font-black text-rose-300">
                  خطای محلی در رابط کاربری (Local Offline Error Boundary)
                </h1>
                <p className="text-xs text-gray-400 mt-1">
                  سیستم در حالت ۱۰۰٪ آفلاین متوقف شد؛ هیچ داده یا خطایی به ابر یا سرورهای خارجی ارسال نگردید.
                </p>
              </div>
            </div>

            <div className="bg-slate-950/80 p-4 rounded-2xl border border-slate-800 text-xs font-mono text-rose-300 overflow-x-auto space-y-2">
              <div className="font-bold">پیام خطا:</div>
              <div className="text-gray-200">{this.state.error?.message || 'خطای ناشناخته رخ داد.'}</div>
              {this.state.errorInfo?.componentStack && (
                <div className="pt-2 border-t border-slate-850 text-[11px] text-gray-500 max-h-36 overflow-y-auto">
                  {this.state.errorInfo.componentStack}
                </div>
              )}
            </div>

            <div className="flex flex-col sm:flex-row items-center justify-between gap-3 pt-2">
              <span className="text-[11px] text-gray-500 font-mono">
                Schema: v1.0.0 | Offline Guard: Active
              </span>
              <div className="flex items-center gap-2">
                <button
                  onClick={this.handleResetState}
                  className="px-4 py-2 bg-slate-800 hover:bg-slate-700 text-gray-200 rounded-xl text-xs font-bold transition"
                >
                  بازنشانی نما
                </button>
                <button
                  onClick={this.handleReload}
                  className="px-5 py-2 bg-rose-600 hover:bg-rose-500 text-white rounded-xl text-xs font-bold shadow transition"
                >
                  بارگذاری مجدد نرم‌افزار 🔄
                </button>
              </div>
            </div>
          </div>
        </div>
      );
    }

    return this.props.children;
  }
}
