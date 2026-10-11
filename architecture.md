# معماری ماژولار سرور IranMarketMCP
**تاریخ تدوین:** اکتبر ۲۰۲۶ (مهر ۱۴۰۵)  
**نسخه:** ۱.۰.۰  
**نقش:** Senior Software Architect & Data Engineer

---

## ۱. نمای کلی معماری (Architectural Overview)

سامانه **IranMarketMCP** با الگوی معماری شش‌ضلعی (Hexagonal Architecture / Ports & Adapters) طراحی شده است تا منطق تجاری داده‌های مالی از پروتکل‌های ارتباطی (MCP/Stdio/SSE) و زیرساخت‌های تأمین‌کننده خارجی (TSETMC / Codal) کاملاً مجزا و مستقل از وابستگی باشد.

```
       +-------------------------------------------------------------+
       |                         Clients                             |
       |             [ LM Studio ]       [ Claude Desktop / Web ]     |
       +-------------------------------------------------------------+
                                      |
                           JSON-RPC 2.0 (MCP Protocol)
                                      |
+-------------------------------------------------------------------------------+
| IranMarketMCP Core Application                                                |
|                                                                               |
|  [ Inbound Adapter: MCP Transport Layer ]                                    |
|    - Stdio Transport (Windows Safe, stderr logging, UTF-8 pipe)               |
|    - SSE Transport (HTTP Server on localhost:8080/sse)                        |
|                                                                               |
|  [ Application Layer: MCP Tools & Resources Dispatcher ]                     |
|    - get_market_overview          - get_symbol_snapshot                       |
|    - get_symbol_client_type       - get_codal_announcements                   |
|    - search_symbols                                                           |
|                                                                               |
|  [ Domain & Business Layer ]                                                  |
|    - Financial Entities (Market, Symbol, OrderBook, MoneyFlow, CodalLetter)   |
|    - Data Shaping & LLM Context Compressor                                    |
|                                                                               |
|  [ Data Quality & Normalization Pipeline ]                                    |
|    - Persian/Arabic Char Normalizer (ك/ی/فاصله)                                |
|    - Jalali <-> Gregorian Date Resolver                                       |
|    - Outlier & Zero-Divide Guards                                             |
|                                                                               |
|  [ Resilience & Traffic Shaping Layer ]                                       |
|    - Token Bucket Rate Limiter (2 req/sec to prevent IP ban)                  |
|    - Connection Pooled HTTP Client (Keep-Alive, SSL reuse)                    |
|    - In-Memory LRU Cache (Multi-tier TTL)                                     |
|                                                                               |
|  [ Outbound Adapters: External Data Providers ]                               |
|    +-----------------------------+     +-----------------------------+        |
|    |    TSETMC Provider (CDN)    |     |       Codal Provider        |        |
|    +-----------------------------+     +-----------------------------+        |
+-------------------------------------------------------------------------------+
               |                                       |
               v                                       v
      [ cdn.tsetmc.com ]                      [ search.codal.ir ]
```

---

## ۲. تفکیک لایه‌ها و ماژول‌ها (Package & Layer Breakdown)

ساختار پیشنهادی مخزن بر مبنای استاندارد `Standard Go Project Layout`:

```text
d:\GoProjects\mcp-market\
├── cmd/
│   └── mcp-market/
│       └── main.go                 # نقطه ورود اجرایی (CLI flags, Stdio/SSE selector)
├── internal/
│   ├── domain/                     # موجودیت‌های ناب و قوانین بیزینس
│   │   ├── market.go               # وضعیت کلی بازار و شاخص
│   │   ├── symbol.go               # اطلاعات سهام، قیمت‌ها و مظنه‌ها
│   │   ├── client_type.go          # حجم و سرانه حقیقی/حقوقی
│   │   └── codal.go                # اطلاعیه‌ها و گزارش‌های کدال
│   ├── normalizer/                 # پالایش، یکپارچه‌سازی و رفع اعوجاج داده
│   │   ├── persian.go              # تبدیل ک/ی عربی به فارسی و حذف کاراکترهای مخفی
│   │   └── datetime.go             # تبدیل فرمت‌های تاریخ شمسی/میلادی
│   ├── cache/                      # لایه کش با عملکرد بالا
│   │   └── memory.go               # In-Memory Cache با TTL متغیر
│   ├── ratelimit/                  # کنترل ترافیک و پیشگیری از مسدودی
│   │   └── tokenbucket.go          # پیاده‌سازی الگوریتم سطل توکن
│   ├── provider/                   # آداپتورهای واکشی از سرورهای مرجع
│   │   ├── tsetmc/
│   │   │   ├── client.go           # اتصال با کانکشن پولینگ و هدرهای مرورگر
│   │   │   ├── market.go           # دریافت وضعیت شاخص و بازار
│   │   │   ├── symbol.go           # دریافت مظنه، قیمت پایانی و حجم معاملات
│   │   │   └── client_type.go      # استعلام پول حقیقی و حقوقی
│   │   └── codal/
│   │       ├── client.go           # ارتباط امن با search.codal.ir
│   │       └── search.go           # فیلتر و واکشی اطلاعیه‌ها
│   └── mcp/                        # آداپتور سرور پروتکل MCP
│       ├── server.go               # مدیریت چرخه حیات MCP Server
│       ├── tools.go                # ثبت و اجرای Tools برای LLM
│       └── shaper.go               # فشرده‌سازی خروجی برای ابعاد Context Window
```

---

## ۳. کنترل ترافیک و تاب‌آوری (Traffic Shaping & Resilience)

با توجه به نتایج تست‌های زنده فاز اول و خطای `SSL handshake timeout` در درخواست‌های سریع:

1. **مدیریت کانکشن‌های HTTP (Keep-Alive & Connection Pooling):**
   - ایجاد یک `http.Client` یگانه (Singleton) به جای ساخت کلاینت‌های مجزا در هر درخواست.
   - تنظیم `MaxIdleConns: 50`، `IdleConnTimeout: 90s`، `MaxIdleConnsPerHost: 10` جهت بازاستفاده از نشست TLS و ممانعت از ارسال مکرر Handshake.
2. **الگوریتم Token Bucket Rate Limiter:**
   - نرخ پایه: حداکثر ۲ تا ۳ درخواست در ثانیه برای هر هاست مبدأ (`cdn.tsetmc.com` و `search.codal.ir`).
   - ظرفیت سطل (Burst): حداکثر ۴ درخواست هم‌زمان، به همراه تأخیر مصنوعی ۲۰۰ میلی‌ثانیه‌ای بین درخواست‌ها.
3. **لایه کش حافظه چندسطحی (Multi-Tier Caching):**
   - **قیمت‌های تابلوی زنده (Live Quotes):** ۱۰ ثانیه کش در ساعات بازار، ۲ ساعت در ساعات تعطیلی.
   - **اطلاعات هویتی و پایه‌ای نماد (Instrument Metadata):** ۲۴ ساعت کش (تقریباً ایستا).
   - **فهرست اطلاعیه‌های کدال:** ۱۵ دقیقه کش به تفکیک هر نماد.
   - **شاخص کل:** ۱ دقیقه کش در ساعات بازار.

---

## ۴. طراحی قرارداد ابزارهای MCP برای LM Studio (Tool Contracts)

جهت تضمین پاسخ‌دهی دقیق مدل‌های محلی و جلوگیری از سرریز حافظه متنی:

### ۴.۱. ابزار `get_symbol_snapshot`
- **ورودی:** `{ "symbol": "فولاد" }`
- **خروجی:** خلاصه فشرده شامل:
  - آخرین معامله، قیمت پایانی، درصد تغییر روزانه
  - وضعیت نماد (مجاز / متوقف)
  - دامنه مجاز روز (سقف و کف قیمت)
  - حجم و ارزش معاملات به همراه حجم مبنا
  - صف خرید یا فروش (برترین مظنه لول ۱)

### ۴.۲. ابزار `get_symbol_client_type`
- **ورودی:** `{ "symbol": "فولاد" }`
- **خروجی:** 
  - حجم خرید و فروش حقیقی
  - حجم خرید و فروش حقوقی
  - نسبت قدرت خریدار به فروشنده حقیقی (قدرت خریدار)
  - ارزش خالص ورود/خروج پول حقیقی (Real Net Capital Inflow)

### ۴.۳. ابزار `get_market_overview`
- **ورودی:** `{}` (بدون پارامتر)
- **خروجی:**
  - عدد شاخص کل و شاخص هم‌وزن و درصد تغییرات
  - ارزش معاملات خرد کل بازار
  - ارزش کل صف‌های خرید و صف‌های فروش کل بازار

### ۴.۴. ابزار `get_codal_announcements`
- **ورودی:** `{ "symbol": "فولاد", "limit": 5 }`
- **خروجی:**
  - ۵ اطلاعیه اخیر شامل عنوان، کد گزارش، تاریخ شمسی، و لینک مستقیم به گزارش وب و فایل PDF/Excel.

### ۴.۵. ابزار `search_symbols`
- **ورودی:** `{ "query": "پتروشیمی" }`
- **خروجی:** فهرست نمادها و نام کامل شرکت‌ها به همراه `InsCode` جهت شناسایی سریع.
