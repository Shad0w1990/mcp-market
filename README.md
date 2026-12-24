# IranMarketMCP

[![CI](https://github.com/Shad0w1990/mcp-market/actions/workflows/ci.yml/badge.svg)](https://github.com/Shad0w1990/mcp-market/actions/workflows/ci.yml)

**IranMarketMCP** is a Go **Model Context Protocol (MCP)** server, **Wails v2** desktop terminal, and optional Python **ML ranking sidecar** for Iran's capital market (**TSETMC** & **Codal**). It runs locally with zero cloud dependency, point-in-time data handling, and optional local LLM integration via **LM Studio**.

> **فارسی:** نسخه و راهنمای فارسی در [پایین همین صفحه](#راهنمای-فارسی) قرار دارد.

> **Disclaimer:** Research and analytical tooling only. All outputs (including ML rankings) are descriptive and probabilistic — not financial advice or buy/sell signals.

---

## Components

| Component | Path | Purpose |
| --- | --- | --- |
| MCP Server (`stdio`) | `cmd/mcp-market` | Exposes **27 MCP tools** for TSETMC market data, Codal filings, technical analysis, macro snapshots, event studies, corporate actions, and screening |
| Desktop App (Wails v2 + React/TS) | `cmd/desktop`, `frontend/` | Native Windows desktop dashboard with local LM Studio assistant, backtest engine, formula lab, and golden screener |
| Feature Exporter | `cmd/export-features` | Exports deep TSETMC daily panels (up to 4,000 bars) to `ml/data/` for research and model training |
| ML Sidecar (`stdio` MCP) | `ml/` | Purged walk-forward ranking pipeline (`ridge`, `TinyRankMLP`, `HistGradientBoosting`, `RandomForest`) with SHA-256 verified manifests and ONNX export ([details](ml/README.md)) |

---

## Quick Start

### Prerequisites

- **Go** `1.26.5` (see [go.mod](go.mod))
- **Node.js** + `npm` (for frontend development / builds; `frontend/dist/` is pre-committed for `go:embed`)
- **Wails v2** CLI (optional, only for Windows installer / portable packaging via [build.bat](build.bat))
- **Python 3** (optional, only for `ml/` pipeline)

### Run the MCP Server

```powershell
go build -o mcp-market.exe ./cmd/mcp-market
```

Example MCP client configuration (`stdio`):

```json
{
  "mcpServers": {
    "iran-market": {
      "command": "D:\\path\\to\\mcp-market.exe"
    }
  }
}
```

### Build & Run the Desktop App

```powershell
cd frontend
npm ci
npm run build
cd ..
go build -o iran-market.exe ./cmd/desktop
```

Or use [build.bat](build.bat) on Windows (requires Wails CLI) to produce the Setup installer and Portable `.exe` under `release/` (gitignored; publish binaries via **GitHub Releases**).

### Verify (Build & Tests)

```powershell
go vet ./...
go test ./...
cd frontend; npm test
```

---

## MCP Tools (27)

All tools are registered in [internal/server/server.go](internal/server/server.go) over `stdio` JSON-RPC 2.0:

| Category | Tools |
| --- | --- |
| **System** | `health_check`, `get_server_info` |
| **TSETMC Market** | `search_symbols`, `get_market_overview`, `get_market_breadth`, `get_symbol_info`, `get_symbol_price`, `get_symbol_order_book`, `get_symbol_client_type`, `get_symbol_history`, `get_index_history` |
| **Codal Filings** | `search_codal_disclosures`, `get_codal_disclosure`, `get_codal_financial_reports`, `get_codal_announcement_summary`, `get_codal_company_reports` |
| **Technical & Screener** | `analyze_symbol_technicals`, `screen_stocks` |
| **Events & Corporate Actions** | `record_corporate_action`, `list_corporate_actions`, `record_market_event`, `list_market_events`, `get_event_impact` |
| **Macro & Risk** | `get_macro_snapshot`, `record_macro_override`, `get_asset_macro_sensitivity`, `assess_systemic_risk` |

---

## Documentation

| Document | Topic |
| --- | --- |
| [docs/architecture.md](docs/architecture.md) | Modular architecture and MCP hub |
| [docs/PAGES_AND_MODULES_MANUAL.md](docs/PAGES_AND_MODULES_MANUAL.md) | User manual for all desktop pages and modules (FA) |
| [docs/IranMarket_Manual.pdf](docs/IranMarket_Manual.pdf) | Illustrated 19-page A4 manual PDF (FA) |
| [docs/tsetmc_tools.md](docs/tsetmc_tools.md) | TSETMC MCP tools specification |
| [docs/codal_tools.md](docs/codal_tools.md) | Codal MCP tools specification |
| [docs/technical_analysis.md](docs/technical_analysis.md) | Technical analysis engine |
| [docs/desktop_app.md](docs/desktop_app.md) | Desktop application technical guide |
| [docs/lmstudio_setup.md](docs/lmstudio_setup.md) | Local LM Studio setup & verification |
| [docs/data_quality.md](docs/data_quality.md) | Data quality and point-in-time governance |
| [docs/data_sources.md](docs/data_sources.md) | Upstream data sources |
| [docs/output_contract.md](docs/output_contract.md) | Tool output contract |
| [ml/README.md](ml/README.md) | ML ranking pipeline & MCP sidecar |

---

## راهنمای فارسی

**پلتفرم تخصصی کوانت، دیده‌بان هوشمند، تحلیل بنیادی و تکنیکال بازار سرمایه ایران (بورس و فرابورس)**  
*طراحی‌شده بر پایه معماری Zero-Cloud، بدون نشت زمانی (Point-in-Time)، سرور MCP و دستیار محلی هوش مصنوعی.*

### ویژگی‌های کلیدی

- **گزینش طلایی (Golden Picks):** غربالگری هوشمند بازار بر پایه مدل ۴ عاملی (پول هوشمند، تکنیکال، بنیاد و قابلیت معامله) همراه با فیلتر صف‌های قفل.
- **سرور MCP استاندارد (`stdio`):** ۲۷ ابزار آماده برای داده‌های بازار TSETMC، افشاهای کدال، تحلیل تکنیکال، اقتصاد کلان، رویدادها و غربالگری.
- **دسکتاپ بومی (Go + Wails v2):** رابط کاربری React/TypeScript با ناوبری دو سطحی و اجرای کاملاً محلی.
- **دستیار هوشمند محلی (LM Studio Zero-Cloud):** اتصال به مدل‌های متن‌باز محلی (مثل Qwen و DeepSeek) همراه با راستی‌آزمایی ارقام.
- **موتور بک‌تست بورس تهران:** در نظر گرفتن صف‌های خرید و فروش، کارمزد و مالیات، و تفکیک نقدشوندگی و صنایع.
- **تحلیل بنیادی کدال (Point-in-Time):** امتیاز پیوتروسکی (F-Score)، ارزش ذاتی گراهام، حاشیه ایمنی و کیفیت سود.
- **تحلیل تکنیکال مستقل:** محاسبه SMA، EMA، RSI، MACD، Bollinger Bands، ATR و الگوی کندل‌ها.
- **پایپ‌لاین ML پژوهشی (`ml/`):** رتبه‌بندی purged walk-forward همراه با کنترل نشت زمانی و سرور جانبی MCP.

### مستندات فارسی

- [دانشنامه و راهنمای جامع صفحات و ماژول‌ها](docs/PAGES_AND_MODULES_MANUAL.md)
- [کتابچه راهنمای PDF (۱۹ صفحه A4)](docs/IranMarket_Manual.pdf)
- [معماری کلی سامانه و هاب MCP](docs/architecture.md)
- [راهنمای اتصال به LM Studio](docs/lmstudio_setup.md)
- [ضوابط کنترل کیفیت داده](docs/data_quality.md)

### ساخت از سورس

```powershell
.\build.bat
```

یا به صورت دستی:

```powershell
cd frontend
npm ci
npm run build
cd ..
go build -o iran-market.exe ./cmd/desktop
go build -o mcp-market.exe ./cmd/mcp-market
```

---

## License

[MIT](LICENSE)

