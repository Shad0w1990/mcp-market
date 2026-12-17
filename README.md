# 🇮🇷 IranMarketMCP ExpertApp

> **پلتفرم تخصصی کوانت، دیده‌بان هوشمند، تحلیل بنیادی و تکنیکال بازار سرمایه ایران (بورس و فرابورس)**  
> *طراحی‌شده بر پایه معماری Zero-Cloud، بدون نشت زمانی (Point-in-Time) و مجهز به دستیار محلی هوش مصنوعی.*

---

## 📚 مستندات و راهنمای جامع سامانه

برای مطالعه راهنمای دقیق و تفصیلی تمامی صفحات، دکمه‌ها، فرمول‌ها و کاربردهای عملیاتی، سند مرجع زیر را مطالعه فرمایید:

📖 **[دانشنامه و راهنمای جامع صفحات و ماژول‌های سامانه (PAGES_AND_MODULES_MANUAL.md)](file:///d:/GoProjects/mcp-market/docs/PAGES_AND_MODULES_MANUAL.md)**  
📕 **[کتابچه راهنما و فایل آموزشی PDF (IranMarket_Manual.pdf)](file:///d:/GoProjects/mcp-market/docs/IranMarket_Manual.pdf)** *(۱۹ صفحه، با جلد اختصاصی، استایل‌بندی مدرن و صفحه بندی A4)*

این سند شامل تشریح ۳ مؤلفه اصلی برای تک‌تک ۱۸ صفحه نرم‌افزار است:
1. **این صفحه چه کارهایی می‌کند؟** (قابلیت‌ها، ورودی‌ها، خروجی‌ها و ابزارها)
2. **به چه دردی می‌خورد؟** (کاربرد عملیاتی، حل مسئله و سناریوی گام‌به‌گام معامله‌گر)
3. **چه معنی می‌دهد؟** (دیکشنری تخصصی، فرمول‌ها، متریک‌ها، بازه‌های بحرانی و نشانه‌ها)

---

## 🌟 ویژگی‌های کلیدی سامانه

- 🏆 **گزینش طلایی (Golden Picks):** غربالگری هوشمند کل بازار بر پایه مدل ترکیبی ۴ عاملی (پول هوشمند ۳۵٪، تکنیکال ۲۵٪، بنیاد ۲۰٪ و قابلیت معامله ۲۰٪) به همراه فیلتر سرسخت صف‌های قفل.
- ⚡ **دسکتاپ بومی و فوق‌العاده سریع:** طراحی‌شده با Go و Wails/Webview در محیط کاملاً Maximize و بدون اسکرول مزاحم با ناوبری ۲ سطحی.
- 🤖 **دستیار هوشمند محلی (LM Studio Zero-Cloud):** اتصال بلادرنگ به مدل‌های زبانی متن‌باز (Qwen, DeepSeek) بدون نیاز به اینترنت، مجهز به راستی‌آزمایی ارقام و حالت تمام‌صفحه.
- ⏳ **موتور قطعی بک‌تست بورس تهران:** شبیه‌سازی کامل ریزساختار بازار، صف‌های خرید و فروش، کارمزد و مالیات، تفکیک دهک‌های ده‌گانه نقدشوندگی (Deciles) و صنایع.
- 📑 **تحلیل بنیادی کدال (Point-in-Time):** امتیاز سلامت مالی پیوتروسکی (F-Score 0-9)، ارزش ذاتی بنجامین گراهام، حاشیه ایمنی و سنجش کیفیت سود (CFO vs Net Income).
- 📈 **تحلیل تکنیکال مستقل:** محاسبه دقیق اندیکاتورهای SMA, EMA, RSI, MACD, Bollinger Bands, ATR و آناتومی سایه‌ها و بدنه‌های کندل‌ها.

---

## 🚀 نحوه اجرا و استفاده

### نسخه باینری دسکتاپ (آماده اجرا):
نسخه‌های کامپایل‌شده در پوشه `release/` قرار دارند:
- **نسخه پرتابل (بدون نیاز به نصب):** [`release/IranMarket-Portable.exe`](file:///d:/GoProjects/mcp-market/release/IranMarket-Portable.exe)
- **فایل نصب‌کننده استاندارد ویندوز:** [`release/IranMarket-Setup.exe`](file:///d:/GoProjects/mcp-market/release/IranMarket-Setup.exe)

### ساخت از سورس (Build from Source):
برای کامپایل مجدد نسخه دسکتاپ از فایل بچ آماده استفاده کنید:
```powershell
.\build.bat
```
یا اجرای دستی:
```powershell
cd frontend
npm run build
cd ..
go build -o iran-market.exe ./cmd/desktop
```

---

## 📂 ساختار ماژول‌ها و داکیومنت‌ها

- [`docs/PAGES_AND_MODULES_MANUAL.md`](file:///d:/GoProjects/mcp-market/docs/PAGES_AND_MODULES_MANUAL.md): راهنمای کاربری و دانشنامه ۱۸ صفحه.
- [`docs/golden_screener_architecture.md`](file:///d:/GoProjects/mcp-market/docs/golden_screener_architecture.md): معماری موتور گزینش طلایی و فرمول‌های ۴ عاملی.
- [`docs/architecture.md`](file:///d:/GoProjects/mcp-market/docs/architecture.md): معماری کلی سیستم و هاب MCP.
- [`docs/lmstudio_setup.md`](file:///d:/GoProjects/mcp-market/docs/lmstudio_setup.md): راهنمای راه‌اندازی و اتصال سرور محلی LM Studio.
- [`docs/data_quality.md`](file:///d:/GoProjects/mcp-market/docs/data_quality.md): ضوابط کنترل کیفیت داده و ممیزی عدم نشت زمانی.
