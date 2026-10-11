# معماری ماژولار سامانه IranMarketMCP
**تاریخ تدوین:** اکتبر ۲۰۲۶ (مهر ۱۴۰۵)  
**نسخه:** ۲.۰.۰ (فازهای ۱ تا ۶ سرور MCP + فاز ۷ اپ دسکتاپ و آزمایشگاه پژوهش)  
**نقش:** Senior Software Architect & Desktop Engineer

---

## ۱. نمای کلی معماری (System Architectural Overview)

سامانه **IranMarketMCP** بر پایه معماری شش‌ضلعی (Hexagonal Architecture / Ports & Adapters) پیاده‌سازی شده است. هسته محاسباتی و ارائه‌دهندگان داده‌های مالی کاملاً مستقل از لایه‌های ترنسپورت (MCP Stdio برای LLMها، و Wails Direct Service Bridge برای اپلیکیشن دسکتاپ ویندوزی) فعالیت می‌کنند.

```text
       +---------------------------------------------------------------------------------+
       |                                   Clients                                       |
       |     [ LM Studio / Claude ] (STDIO)            [ Wails Desktop GUI ] (IPC)       |
       +---------------------------------------------------------------------------------+
                         |                                              |
               JSON-RPC 2.0 (MCP)                             Direct Service Bridge
                         |                                              |
+────────────────────────v──────────────────────────────────────────────v────────────────────────+
| IranMarketMCP Application Core                                                                 |
|                                                                                                |
|  [ Service & Tools Dispatcher Layer ]                                                          |
|    - Diagnostic Tools: health_check, get_server_info                                           |
|    - TSETMC Market Tools: search_symbols, get_market_overview, get_symbol_info,               |
|      get_symbol_price, get_symbol_order_book, get_symbol_client_type, get_symbol_history       |
|    - Codal Disclosure Tools: search_codal_disclosures, get_codal_disclosure,                   |
|      get_codal_financial_reports, get_codal_announcement_summary, get_codal_company_reports    |
|    - Technical Analysis: analyze_symbol_technicals                                             |
|    - Desktop & Intelligence: Screener Engine, Backtest Engine, Research Lab, Idea Miner       |
|                                                                                                |
|  [ Data Normalization & Quality Pipeline ]                                                     |
|    - Persian/Arabic Normalizer (ك/ی/فاصله/اعداد)                                               |
|    - Pure Go Jalali <-> Gregorian Date Resolver (internal/normalizer)                          |
|    - Universal Envelope Contract (Response[T], Status, Meta, Warnings, ErrorInfo)              |
|                                                                                                |
|  [ Resilience & Traffic Shaping Layer ]                                                        |
|    - Token Bucket Rate Limiter (2 req/sec to prevent IP ban)                                   |
|    - Singleton HTTP Client with Connection Pooling & Keep-Alive                                |
|    - In-Memory Cache (Multi-tier TTL) & Local SQLite (%APPDATA% Point-in-Time Store)           |
|                                                                                                |
|  [ Outbound Providers & Analytical Engines ]                                                   |
|    +─────────────────────────────+     +─────────────────────────────+                         |
|    |    TSETMC Provider (CDN)    |     |       Codal Provider        |                         |
|    +─────────────────────────────+     +─────────────────────────────+                         |
|    +─────────────────────────────────────────────────────────────────+                         |
|    |      Pure Deterministic Technical Analysis Engine (internal/analysis/technical)         |
|    +─────────────────────────────────────────────────────────────────+                         |
+────────────────────────────────────────────────────────────────────────────────────────────────+
               |                                       |
               v                                       v
      [ cdn.tsetmc.com ]                      [ search.codal.ir ]
```

---

## ۲. ساختار پکیج‌های پروژه (`internal/` Structure)

ساختار پیاده‌سازی‌شده در مخزن بر اساس استاندارد مهندسی Go به صورت زیر سازمان‌دهی شده است:

```text
d:\GoProjects\mcp-market\
├── cmd/
│   ├── mcp-market/
│   │   └── main.go                 # نقطه ورود اجرایی سرور MCP (اجرا با STDIO برای LM Studio)
│   └── desktop/                    # نقطه ورود اپ دسکتاپ Wails (فاز ۷)
├── docs/                           # مستندات جامع، قراردادها و راهنماها
│   ├── architecture.md             # معماری کلان سیستم
│   ├── implementation_plan.md      # نقشه راه فازبندی‌شده
│   ├── output_contract.md          # قرارداد یکپارچه Universal Envelope
│   ├── tsetmc_tools.md             # مستندات ابزارهای بازار
│   ├── codal_tools.md              # مستندات ابزارهای کدال
│   ├── technical_analysis.md       # مستندات موتور تحلیل تکنیکال
│   ├── data_quality.md             # مشخصات کیفیت داده و منطقه زمانی
│   ├── data_sources.md             # کاتالوگ اندپوینت‌ها و شناسه‌ها
│   └── lmstudio_setup.md           # راهنمای اتصال به LM Studio
├── internal/
│   ├── analysis/
│   │   └── technical/              # موتور محاسباتی قطعی تحلیل تکنیکال (SMA, EMA, RSI, MACD, BB, ATR, Volume)
│   ├── cache/                      # لایه کش حافظه‌ای Thread-safe با TTL متغیر
│   ├── config/                     # تنظیمات برنامه، نرخ ریت‌لیمیت و آدرس‌ها
│   ├── contract/                   # قرارداد Universal Envelope (`Response[T]`)، خطاها و تست جامع یکپارچگی مستندات
│   ├── normalizer/                 # نرمال‌سازی حروف، ارقام و تبدیل تقویم شمسی/میلادی
│   ├── provider/
│   │   ├── tsetmc/                 # کلاینت اتصال به TSETMC (Connection Pooling، مدل‌ها و سابقه قیمت)
│   │   └── codal/                  # کلاینت سامانه کدال (گارد IsAttacker، فیلترها و استخراج لینک‌ها)
│   ├── ratelimit/                  # محدودکننده نرخ Token Bucket
│   ├── server/                     # راه‌اندازی سرور MCP و ترنسپورت Stdio
│   └── tools/                      # هندلرهای ۱۵ ابزار MCP منطبق بر قرارداد خروجی
└── scratch/                        # اسکریپت‌های آزمون، ممیزی زنده و تست‌های E2E
```

---

## ۳. لایه‌ها و مسئولیت‌های فازهای تکمیل‌شده (فازهای ۱ تا ۶)

### ۳.۱. فازهای ۱ تا ۴: هسته زیرساخت و ابزارهای بازار TSETMC
- **مدیریت ترافیک:** کلاینت HTTP با `MaxIdleConns: 50`، `IdleConnTimeout: 90s`، استفاده مجدد از نشست TLS جهت پیشگیری از خطای SSL Handshake Timeout.
- **کنترل نرخ (Rate Limiting):** سطل توکن با نرخ ۲ درخواست در ثانیه و برست ۴ درخواست به همراه تأخیر محافظه‌کارانه.
- **ابزارهای بازار:** ۷ ابزار شامل جستجوی نماد، خلاصه بازار بورس و فرابورس، شناسنامه سهم، قیمت لحظه‌ای، دفتر سفارش ۵ تایی، آمار حقیقی/حقوقی و تاریخچه روزانه.

### ۳.۲. فاز ۵: سامانه کدال (Codal Disclosures & Financial Reports)
- **گارد ضدبات:** پایش مداوم پرچم `IsAttacker` در پاسخ کدال و اعمال خودکار وقفه و بازگرداندن خطای استاندارد `RATE_LIMITED`.
- **ابزارهای کدال:** ۵ ابزار شامل جستجوی اطلاعیه‌ها با فیلترهای پیشرفته، استعلام اطلاعیه بر اساس شماره پیگیری (`tracing_no`)، صورت‌های مالی ۳ تا ۱۲ ماهه، خلاصه اطلاعیه با تفکیک صریح اقلام مفقود (`missing_data`) و گزارش‌های دوره‌ای شرکت.
- **لینک‌های مستقیم:** استخراج و ساخت لینک‌های قطعی وب، فایل PDF و کاربرگ اکسل محاسباتی (`excel.codal.ir`).

### ۳.۳. فاز ۶: موتور تحلیل تکنیکال (Technical Analysis Engine)
- **طراحی قطعی و بدون شبکه:** پکیج `internal/analysis/technical` ساختار خالص `Candle` را به عنوان ورودی دریافت کرده و هیچ وابستگی به اینترنت ندارد.
- **اندیکاتورها:** SMA، EMA، RSI وایلدر، MACD، باندهای بولینگر (%B و BandWidth)، دامنه واقعی میانگین (ATR) و حجم معاملات به همراه میانگین ۲۰ روزه.
- **سیاست Warm-up و Nullability:** در دوره‌های ناکافی (مانند محاسبه SMA 50 با ۴۰ کندل)، مقدار شاخص با `null` صریح مشخص شده و دلیل آن در `warmup_notes` درج می‌شود.
- **خط قرمز مطلق:** عدم صدور هرگونه سیگنال معاملاتی یا امتیازدهی مالی؛ الحاق اجباری متن سلب مسئولیت (`disclaimer`).

---

## ۴. معماری فاز ۷: اپ دسکتاپ و آزمایشگاه پژوهش روش

### ۴.۱. لایه رابط گرافیکی (Wails v2 Desktop GUI)
- توسعه با **TypeScript + React + Vite** با رندرینگ بومی WebView2 ویندوز ۱۱.
- پشتیبانی کامل از چینش راست‌به‌چپ (RTL)، تایپوگرافی فارسی با فونت استاندارد وزیرمتن (Vazirmatn)، و انتخاب ارقام فارسی یا لاتین.
- عدم فریز رابط کاربری: کلیه فراخوانی‌ها به صورت غیرهمگام (Async) همراه با انیمیشن Loading، مدیریت خطا و قابلیت لغو عملیات پیاده‌سازی می‌شوند.

### ۴.۲. ارتباط مستقیم با پکیج‌ها (Direct Service Bridge)
- اپلیکیشن دسکتاپ پکیج‌های `internal/` را مستقیماً از طریق متدهای اکسپورت‌شده Go فراخوانی می‌کند (بدون باز کردن پورت HTTP محلی و بدون واسطه STDIO).
- خروجی تمامی متدها بدون استثنا درون ساختار یکپارچه `contract.Response[T]` ارائه می‌شود.

### ۴.۳. انباشت داده‌های محلی و پایگاه داده تاریخی (SQLite Point-in-Time Store)
- مسیر ذخیره‌سازی: `%APPDATA%\IranMarketMCP\`.
- فایل‌های تنظیمات و دیدهبان در قالب JSON ذخیره می‌شوند (`settings.json`, `watchlist.json`).
- پایگاه داده تاریخی (`market_history.db`) با فرمت SQLite و حالت WAL (Write-Ahead Logging) و الگوی Single Writer جهت انباشت بدون نشت آینده داده‌های بازار و رویدادهای کدال.
- قابلیت جمع‌آوری مستقل و بدون واسطه GUI در قالب حالت Headless (`mcp-market collect`) قابل زمان‌بندی در Windows Task Scheduler.

### ۴.۴. ماژول هوشمند و آزمایشگاه پژوهش روش
- **اتصال به LM Studio:** ارتباط با مدل محلی (پیش‌فرض `qwen3.8-9b-distill`) از طریق API سازگار با OpenAI.
- **تفکیک مسئولیت ریاضی و کلامی:** تمامی محاسبات، بکتست، فیلتر و رتبه‌بندی Screener منحصراً توسط کدهای قطعی Go انجام می‌شود؛ مدل زبانی تنها وظیفه توضیح کلامی، خلاصه فشرده، و پیشنهاد فرضیه با اسکیمای معتبر JSON را بر عهده دارد.
- **فیلتر عبارات توصیه‌ای:** متن تولیدی مدل زبانی قبل از نمایش در UI اعتبارسنجی شده تا عاری از هرگونه توصیه یا سیگنال خرید/فروش باشد.
