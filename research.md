# گزارش تحقیقات فنی و ارزیابی اکوسیستم: IranMarketMCP
**تاریخ ارزیابی:** اکتبر ۲۰۲۶ (مهر ۱۴۰۵)  
**نقش:** Senior Software Architect & Data Engineer  
**وضعیت:** فاز اول - ارزیابی زیرساخت و امکان‌سنجی (Feasibility & Discovery)

---

## ۱. ارزیابی محیط اجرایی فعلی (Runtime & Environment)

در ارزیابی سیستم‌عامل میزبان (Windows 11 x64) ابزارها و Runtimeهای زیر شناسایی و ارزیابی شدند:
- **Go:** نسخه `go1.26.5 windows/amd64` — آماده برای ساخت کامپایل ایستا (Single Static Binary) بدون وابستگی جانبی.
- **Python:** نسخه `Python 3.13.15` به همراه ابزار مدیریت بسته‌ی `uv`.
- **Node.js:** نسخه `v24.19.0`.
- **LM Studio:** نسخه فعال `0.4.25.0` (در مسیر `C:\Program Files\LM Studio\LM Studio.exe` به همراه کانفیگ در `C:\Users\SHAD0W\.lmstudio\mcp.json`).

---

## ۲. سازگاری LM Studio و پروتکل MCP

### ۲.۱. معماری ارتباطی (Transport Layer)
نرم‌افزار LM Studio از نسخه `0.3.x` به بعد و به‌طور کامل در شاخه `0.4.x` از پروتکل Model Context Protocol (MCP) استاندارد پشتیبانی می‌کند:
1. **ارتباط بر بستر Stdio (Standard Input/Output):**
   - LM Studio پروسه سرور MCP را مستقیماً به عنوان Child Process اجرا کرده و پیام‌های JSON-RPC 2.0 را روی `stdin`/`stdout` تبادل می‌کند.
   - **نکته حساس در ویندوز (Windows Gotcha):** لاگ‌ها یا خروجی‌های غیراستاندارد اگر روی `stdout` ریخته شوند، ساختار JSON-RPC را خراب می‌کنند. کلیه لاگ‌ها باید روی `stderr` هدایت شوند. همچنین انکودینگ استریم در ویندوز باید اجباراً روی `UTF-8` تثبیت شود تا کاراکترهای فارسی دچار مشکل نشوند.
2. **ارتباط بر بستر SSE (Server-Sent Events) / HTTP:**
   - سرور می‌تواند به صورت Daemon روی یک پورت محلی (مانند `http://localhost:8080/sse`) اجرا شود.
   - **مزیت مهندسی:** استقلال از چرخه حیات UI نرم‌افزار LM Studio، امکان اتصال هم‌زمان چند Client (مانند LM Studio، Claude Desktop، اسکریپت‌های تست)، و پایش آسان وضعیت از طریق Health Check endpoint.

### ۲.۲. محدودیت‌ها و ملاحظات مدل‌های زبانی محلی (Local LLMs)
در تعامل LLMهای محلی با داده‌های بورس ایران، چالش‌های زیر احصا شد:
- **Context Window Saturation:** مدل‌های محلی معمولاً دارای پنجره زمینه‌ای بین ۸k تا ۳۲k توکن هستند. ارسال حجم عظیمی از داده‌های خام (مانند کل صف‌های خرید و فروش یا ده‌ها نامه کدال) منجر به سرریز توکن و افت شدید استدلال مدل می‌شود.
  - *راهکار:* طراحی ابزارهایی با خروجی خلاصه و ساختاریافته (Data Shaping / Summary Tools).
- **Tool Calling Reliability:** مدل‌های کوانتایز شده‌ی سبک (مانند مدل‌های ۷B تا ۱۴B) در پردازش پارامترهای تودرتو (Nested JSON Schemas) دچار خطا یا Hallucination می‌شوند.
  - *راهکار:* تعریف ورودی‌های تخت (Flat parameters) و خروجی‌های کامپکت با تایپ مشخص.

---

## ۳. تحلیل و مستندسازی منابع داده (TSETMC & Codal)

کلیه اندپوینت‌ها مستقیماً از روی شبکه محلی تست و اعتبارسنجی شدند.

| منبع | اندپوینت | ساختار و متد | وضعیت تست زنده | زمان پاسخ |
| :--- | :--- | :--- | :--- | :--- |
| **TSETMC Overview** | `https://cdn.tsetmc.com/api/Market/GetMarketOverview/1` | GET / JSON | HTTP 200 (موفق) | ~۱۴۰ میلی‌ثانیه |
| **TSETMC Instrument** | `https://cdn.tsetmc.com/api/Instrument/GetInstrumentInfo/{insCode}` | GET / JSON | HTTP 200 (موفق) | ~۸۲ میلی‌ثانیه |
| **TSETMC Daily History** | `https://cdn.tsetmc.com/api/ClosingPrice/GetClosingPriceDailyList/{insCode}/{count}` | GET / JSON | HTTP 200 (موفق) | ~۸۰ میلی‌ثانیه |
| **TSETMC ClientType** | `https://cdn.tsetmc.com/api/ClientType/GetClientType/{insCode}/1/0` | GET / JSON | HTTP 200 (موفق) | ~۱۰۷ میلی‌ثانیه |
| **TSETMC ClientType All** | `https://cdn.tsetmc.com/api/ClientType/GetClientTypeAll` | GET / JSON | HTTP 200 (موفق) | ~۴۱۲ میلی‌ثانیه (حجم ۵۳۸KB) |
| **TSETMC BestLimits** | `https://cdn.tsetmc.com/api/BestLimits/{insCode}` | GET / JSON | HTTP 200 (موفق) | ~۱۰۰ میلی‌ثانیه |
| **TSETMC ClosingPrice** | `https://cdn.tsetmc.com/api/ClosingPrice/GetClosingPriceInfo/{insCode}` | GET / JSON | HTTP 200 (موفق) | ~۴۶۰ میلی‌ثانیه |
| **TSETMC Old Watch** | `http://old.tsetmc.com/tsev2/data/MarketWatchPlus.aspx` | GET / Raw CSV | HTTP 200 (موفق) | ~۱.۰۹ ثانیه (حجم ۴۲۱KB) |
| **Codal Search API** | `https://search.codal.ir/api/search/v2/q?search=true&Symbol={symbol}` | GET / JSON | HTTP 200 (موفق) | ~۵۹۰ میلی‌ثانیه |
| **Codal Web Portal** | `https://codal.ir` | GET / HTML | HTTP 200 (موفق) | ~۳۳۰ میلی‌ثانیه |

### مراجع و پروژه‌های مرجع قابل اتکا (با URL)
1. **مخزن داده‌های بازار بورس (TSE Market Data):**  
   [BabakEslami/tse-market-data](https://github.com/BabakEslami/tse-market-data) — مستندات فنی اندپوینت‌های `cdn.tsetmc.com` و کدهای داخلی.
2. **پروژه کلاینت TSE در نودجی‌اس:**  
   [m-ahmadi/tse-client](https://github.com/m-ahmadi/tse-client) — نحوه بازیابی و بازسازی تاریخچه و حجم معاملات.
3. **پروژه پایتون Finpy-TSE:**  
   [finpy-tse](https://github.com/sadrasabouri/finpy-tse) — فرمول‌های تطبیق داده، تعدیل قیمت بر مبنای سود تقسیمی و افزایش سرمایه.
4. **اندپوینت سرچ رسمی کدال:**  
   `https://search.codal.ir/api/search/v2/q` — ساختار پارامترهای اطلاعیه‌ها، صورت‌های مالی و افشای اطلاعات.

---

## ۴. یافته‌های حیاتی تست‌های زنده و موانع فنی (Roadblocks & Findings)

در جریان اجرای تست‌های بلادرنگ با اسکریپت‌های پروب، موارد حیاتی زیر کشف شدند:

### ۴.۱. مکانیزم شناسایی بات و خزنده‌ها در کدال (`IsAttacker`)
در پاسخ JSON اندپوینت `search.codal.ir`، فیلدی صریح به نام `"IsAttacker": false` بازگردانده می‌شود. این نشان‌دهنده وجود لایه تحلیل رفتار (Behavioral Bot Detection) است. در صورت ارسال درخواست‌های مکرر، پرسرعت، یا بدون User-Agent معتبر مرورگر، این مقدار `true` شده و IP مسدود می‌شود.

### ۴.۲. بروز تایم‌اوت SSL Handshake در درخواست‌های متوالی TSETMC
هنگام فراخوانی متوالی و بدون وقفه اندپوینت‌های `cdn.tsetmc.com`، خطای زیر رخ داد:
```text
<urlopen error _ssl.c:1015: The handshake operation timed out>
```
**تحلیل علت:** زیرساخت CDN شرکت مدیریت فناوری بورس دارای Rate Limiting سخت‌گیرانه روی برقراری کانکشن‌های جدید SSL (TLS renegotiation/handshake) است.  
**راهکار معماری:**
1. استفاده از HTTP Connection Pooling و Keep-Alive یکپارچه.
2. پیاده‌سازی مکانیزم Token Bucket Rate Limiter با وقفه حداقل ۲۰۰ تا ۵۰۰ میلی‌ثانیه بین درخواست‌های مجزا.
3. ترجیح استفاده از متدهای جامع مانند `GetClientTypeAll` به جای ارسال صدها درخواست تفکیکی برای تک‌تک نمادها.

### ۴.۳. الزام هدر User-Agent استاندارد
هر دو سرور TSETMC و Codal درخواست‌های حاوی User-Agent پیش‌فرض کتابخانه‌ها (مانند Go http client یا Python urllib/requests) را رد یا مسدود می‌کنند. هدر User-Agent شبیه‌ساز مرورگر مدرن اجباری است.

### ۴.۴. ناهمخوانی حروف عربی و فارسی در نمادها (Arabic/Persian Character Normalization)
در داده‌های بازگشتی TSETMC، کاراکترهای "ك" (عربی) و "ي" (عربی) استفاده می‌شوند (مثلاً `كگل` به جای `کگل`). اگر جستجوی کاربر در MCP با حروف فارسی ("ک" و "ی") باشد، جستجوی مستقیم شکست خواهد خورد. لایه نرمال‌سازی نویسه‌ها (String Normalizer) الزامی است.

### ۴.۵. انکودینگ خروجی ترمینال در ویندوز (Windows-1256 / UTF-8)
کنسول پیش‌فرض ویندوز ۱۱ ممکن است از کدپیج ۱۲۵۶ استفاده کند که در چاپ رشته‌های ترکیبی فارسی/یونی‌کد خطای CharMap Encode می‌دهد. سرور MCP باید بدون وابستگی به Console CodePage، استریم ورودی/خروجی خود را روی UTF-8 قطعی قرار دهد.
