# راهنمای جامع اتصال و صحه‌گذاری IranMarketMCP در نرم‌افزار LM Studio

**نسخه:** ۲.۱.۰ (صحه‌گذاری‌شده به صورت سرتاسری — End-to-End Verified)
**تاریخ تدوین و به‌روزرسانی:** اکتبر ۲۰۲۶ (مهر ۱۴۰۵)
**وضعیت:** یکپارچه‌سازی Native MCP و آزمون واقعی Tool Calling با مدل محلی Qwen 3.8 9B Distill

---

## ۱. روش و معماری اتصال (Integration Architecture)

نرم‌افزار **LM Studio (نسخه 0.4.x / 0.4.25)** از پروتکل استاندارد Model Context Protocol (MCP) بر بستر ترنسپورت **STDIO** به صورت بومی پشتیبانی می‌کند.

```text
[ کاربر در چت LM Studio ]
            |
            v
[ مدل محلی Qwen 3.8 9B Distill (GGUF Q4_K_M) ]
            |
            v  (تولید Tool Call با آرگومان‌های JSON)
[ موتور LM Studio mcpBridge ]
            |
            v  (ارسال فریم JSON-RPC tools/call از طریق stdin)
[ پروسه محلی: D:\GoProjects\mcp-market\mcp-market.exe ]
            |
            v  (محاسبه یا دریافت داده از TSETMC / Codal)
[ بازگردانی Universal Envelope از طریق stdout ]
            |
            v
[ ترکیب پاسخ و استدلال نهایی مدل به زبان فارسی ]
```

- **مسیر اجرایی سرور:** `D:\GoProjects\mcp-market\mcp-market.exe`
- **ترنسپورت:** STDIO خالص (تمام لاگ‌ها و پیام‌های تشخیصی منحصراً به `stderr` هدایت می‌شوند).
- **مدل فعال محیط:** `qwen3.8-9b-distill` (فایل `Qwen3.8-9B-Q4_K_M.gguf` با قابلیت‌های Tool Calling و Reasoning فعال).

---

## ۲. مکان و محتوای فایل پیکربندی (Configuration)

فایل پیکربندی سرورهای MCP در سیستم‌عامل ویندوز در مسیر زیر قرار دارد:
```text
C:\Users\<UserName>\.lmstudio\mcp.json
```

### ساختار تنظیمی ثبت‌شده (`mcp.json`):
```json
{
  "mcpServers": {
    "iran-market": {
      "command": "D:\\GoProjects\\mcp-market\\mcp-market.exe",
      "args": [],
      "env": {
        "MCP_SERVER_NAME": "IranMarketMCP",
        "MCP_ENV": "development",
        "MCP_TIMEOUT_SECONDS": "30",
        "MCP_VERBOSE": "false",
        "TSETMC_BASE_URL": "https://cdn.tsetmc.com",
        "CODAL_BASE_URL": "https://search.codal.ir",
        "CODAL_WEB_BASE_URL": "https://codal.ir"
      }
    }
  }
}
```

> [!NOTE]
> نرم‌افزار LM Studio تغییرات فایل `mcp.json` را به طور خودکار رصد کرده و آن را در مسیرهای داخلی `~/.lmstudio/.internal/last-synced-mcp-state.json` و پلاگین `~/.lmstudio/extensions/plugins/mcp/iran-market/` همگام‌سازی می‌نماید.

---

## ۳. تنظیمات بهینه مدل و سخت‌افزار (Model & Context Tuning)

با توجه به مشخصات سیستم میزبان (پردازنده گرافیکی با ۸ گیگابایت VRAM و ۳۲ گیگابایت رم):

1. **بارگذاری مدل (GPU Offloading):**
   - مدل ۹ میلیارد پارامتری `Qwen3.8-9B-Q4_K_M` با وزن تقریبی ۵.۵ گیگابایت به صورت کامل یا حداکثری (تمام ۳۲/۳۶ لایه) روی VRAM بارگذاری می‌شود. این حالت حداکثر سرعت پردازش توکن‌ها (~۴۰ تا ۵۵ توکن بر ثانیه) را فراهم می‌کند.
2. **طول زمینه (Context Length):**
   - مقدار توصیه شده: بین **۸,۱۹۲ تا ۱۶,۳۸۴ توکن**. از تنظیم مقادیر فراتر از ۳۲k به دلیل مصرف تصاعدی حافظه KV Cache در VRAM اجتناب فرمایید.
3. **تنظیم حیاتی `max_tokens` برای مدل‌های استدلالی (Reasoning):**
   - مدل‌های سری Distill/Reasoning (نظیر Qwen 3.8 Distill) صدها توکن آغازین را به تفکر و استدلال (`reasoning_content`) اختصاص می‌دهند.
   - **الزام:** سقف توکن تولیدی (`max_tokens` یا `Max Output Tokens`) همواره باید حداقل **۱,۵۰۰ توکن** تنظیم شود تا مدل پس از پایان تفکر، فضای کافی برای تولید متن خروجی داشته باشد.

---

## ۴. ابزارهای ۱۵ گانه فعال سرور

| ردیف | نام ابزار (Tool Identifier) | حوزه | شرح کاربرد |
| :---: | :--- | :---: | :--- |
| ۱ | `health_check` | تشخیصی | بررسی سلامت، زمان کارکرد و وضعیت پروسه |
| ۲ | `get_server_info` | تشخیصی | مشخصات متادیتا، نسخه و قابلیت‌های سرور |
| ۳ | `search_symbols` | TSETMC | جستجوی نمادها و نام شرکت‌ها و تطبیق `InsCode` |
| ۴ | `get_market_overview` | TSETMC | شاخص‌های کل، هم‌وزن و وضعیت عمومی بورس و فرابورس |
| ۵ | `get_symbol_info` | TSETMC | شناسنامه نماد، حجم مبنا، شناور و مشخصات پایه |
| ۶ | `get_symbol_price` | TSETMC | قیمت پایانی، آخرین معامله، حجم و ارزش ریالی |
| ۷ | `get_symbol_order_book` | TSETMC | عمق ۵ تایی دفتر سفارش‌ها (مظنه‌های خرید و فروش) |
| ۸ | `get_symbol_client_type` | TSETMC | جریان ورود/خروج پول و سرانه خریدار/فروشنده حقیقی و حقوقی |
| ۹ | `get_symbol_history` | TSETMC | سابقه روزانه قیمت و معاملات با تاریخ شمسی و میلادی |
| ۱۰ | `search_codal_disclosures` | کدال | جستجوی اطلاعیه‌های منتشره با فیلتر نماد و تاریخ |
| ۱۱ | `get_codal_disclosure` | کدال | مشخصات کامل و لینک‌های وب/PDF اطلاعیه با کد پیگیری |
| ۱۲ | `get_codal_financial_reports` | کدال | صورت‌های مالی دوره‌ای ۳، ۶، ۹ و ۱۲ ماهه شرکت |
| ۱۳ | `get_codal_announcement_summary` | کدال | خلاصه ساختاریافته اطلاعیه با تفکیک اقلام مفقود |
| ۱۴ | `get_codal_company_reports` | کدال | فهرست کلیه گزارش‌های منتشرشده یک شرکت در سامانه کدال |
| ۱۵ | `analyze_symbol_technicals` | تکنیکال | محاسبه قطعی شاخص‌های SMA, EMA, RSI, MACD, BB, ATR, Volume |

---

## ۵. آزمون‌های خودکار صحه‌گذاری یکپارچگی

جهت صحه‌گذاری خودکار اتصال در محیط خط فرمان:

```powershell
# ۱. اعتبارسنجی کامل پروتکل STDIO سرور
python scratch/test_all_tools_stdio.py

# ۲. آزمون سرتاسری فراخوانی ابزار از طریق مدل محلی LM Studio
python scratch/test_lmstudio_e2e.py
```

### دستاوردهای ثبت‌شده در آزمون سرتاسری (`test_lmstudio_e2e.py`):
- ارسال درخواست تشخیصی فارسی -> مدل ابزار `health_check` را فراخوانی کرده و خروجی زنده را در قالب جدول ساختاریافته ارائه می‌دهد.
- ارسال درخواست جستجوی نماد -> مدل ابزار `search_symbols` را با ورودی `{"query": "فولاد"}` صدا زده و شرکت فولاد مبارکه اصفهان را با `InsCode: 46348559193224090` شناسایی و گزارش می‌کند.
- مدیریت خطای مقاوم -> ارسال پارامترهای نامعتبر با کد `INVALID_ARGUMENT` بدون بروز توقف یا Crash در پروسه سرور پردازش می‌شود.

---

## ۶. نحوه استفاده در رابط کاربری LM Studio (GUI Steps)

1. نرم‌افزار LM Studio را باز کنید.
2. به بخش **Chat** بروید.
3. مدل **qwen3.8-9b-distill** را انتخاب و بارگذاری فرمایید.
4. در پنل چت، گزینه **Tools / MCP** را بررسی و اطمینان حاصل کنید سوئیچ سرور **iran-market** فعال (Active) باشد.
5. یکی از پرامپت‌های نمونه زیر را ارسال نمایید:
   - *«وضعیت سلامت سرور را با health_check بررسی کن.»*
   - *«وضعیت معاملات امروز نماد فولاد را با get_symbol_price گزارش بده.»*
   - *«شاخص‌های تکنیکال RSI و بولینگر نماد فولاد را با analyze_symbol_technicals محاسبه کن.»*

---

## ۷. عیب‌یابی و حالات شکست احتمالی (Troubleshooting)

| نشانه خطا | علت ریشه‌ای | راهکار رفع مشکل |
| :--- | :--- | :--- |
| مدل هیچ ابزاری را فراخوانی نمی‌کند | غیرفعال بودن تیک Tools در چت LM Studio | در نوار ابزار پیام چت، آیکون ابزارها را باز کرده و سرور `iran-market` را فعال کنید. |
| پاسخ مدل خالی می‌ماند اما لاگ استدلال پر است | اتمام سقف `max_tokens` در فاز تفکر مدل | در تنظیمات مدل یا پارامترهای خروجی، مقدار `max_tokens` را حداقل روی ۱۵۰۰ قرار دهید. |
| خطای JSON-RPC Framing یا قطع ارتباط پروسه | نشت لاگ به `stdout` | سرور ما منحصراً از `stderr` استفاده می‌کند. اطمینان حاصل کنید اسکریپت یا Wrapper متفرقه‌ای روی `stdout` متن نریزد. |
| خطای HTTP 403 در ابزارهای TSETMC | تغییر یا مخدوش شدن هدر `User-Agent` | سرور به صورت پیش‌فرض هدر مرورگر مدرن تزریق می‌کند؛ تنظیمات پیش‌فرض شبکه را تغییر ندهید. |

---

## ۸. بازگشت به وضعیت اولیه (Rollback / Disconnect)

جهت قطع ارتباط یا حذف سرور از LM Studio:
1. فایل پشتیبان ذخیره‌شده را بازگردانید:
   ```powershell
   Copy-Item "$HOME\.lmstudio\mcp.json.bak" "$HOME\.lmstudio\mcp.json" -Force
   ```
2. یا کلید `"iran-market"` را از بخش `"mcpServers"` در فایل `~/.lmstudio/mcp.json` حذف نمایید.
