# راهنمای ابزارهای کدال (Codal MCP Tools Specification)

**نسخه قرارداد:** ۱.۰.۰ (`schema_version: "1.0.0"`)  
**سیستم‌عامل و محیط:** Windows 11، LM Studio، مدل محلی Qwen 3 8B  

---

## ۱. نمای کلی و معماری اتصال به سامانه کدال

سامانه کدال (`codal.ir`) پایگاه رسمی ناشران و شرکت‌های بورسی ایران برای انتشار صورت‌های مالی، گزارش‌های فعالیت ماهانه، آگهی‌های مجامع و افشای اطلاعات بااهمیت است.  
در سرور `IranMarketMCP`، خروجی تمامی ابزارهای کدال در قالب پوشش یکپارچه خروجی (`Response[T]`) کپسوله‌سازی شده است تا مدل‌های زبانی محلی بتوانند بدون سردرگمی داده‌های موثق را پردازش کنند.

### اصول کلیدی قرارداد کدال:
1. **امنیت در برابر ضدبات (`IsAttacker` Guard):** محدودسازی درخواست‌ها با الگوریتم Token Bucket و بازگرداندن خطای استاندارد `RATE_LIMITED` در صورت دریافت برچسب امنیتی.
2. **تبدیل تقویم شمسی به میلادی (Pure Go Jalali Engine):** تمامی تاریخ‌های ورودی و خروجی شمسی استانداردسازی شده و متناظر میلادی آنها نیز ارائه می‌شود.
3. **تفکیک داده‌های استخراج‌شده از داده‌های مفقود (Anti-Hallucination):** ابزارها به صراحت اقلام استخراج‌شده را از داده‌هایی که در برچسب‌های متادیتا وجود ندارند تفکیک می‌کنند.
4. **حفظ مقیاس و واحد مبالغ (Scale & Currency Integrity):** مبالغ مالی همگی با ذکر واحد اعلامی ناشر در متادیتا مشخص می‌شوند.
5. **جداسازی فراداده از بدنه:** زمان دریافت از منبع، زمان انتشار اطلاعیه و دوره مالی در فیلدهای جداگانه قرار دارند.

---

## ۲. فهرست ابزارهای MCP کدال

| نام ابزار | کارکرد اصلی | ورودی‌های کلیدی |
| :--- | :--- | :--- |
| `search_codal_disclosures` | جستجوی اطلاعیه‌ها با فیلترهای پیشرفته | نماد، نام شرکت، گروه اطلاعیه، بازه زمانی شمسی، صفحه |
| `get_codal_disclosure` | دریافت مشخصات و لینک‌های یک اطلاعیه | `tracing_no` (شماره پیگیری کدال) |
| `get_codal_financial_reports` | دریافت گزارش‌های مالی دوره‌ای (۳، ۶، ۹ و ۱۲ ماهه) | `symbol`، بازه زمانی، صفحه |
| `get_codal_announcement_summary` | خلاصه ساختاریافته اطلاعیه با تفکیک داده مفقود | `tracing_no` |
| `get_codal_company_reports` | فهرست تمام اطلاعیه‌های منتشرشده یک شرکت | `symbol`، بازه زمانی، صفحه |

---

## ۳. جزییات مشخصات ابزارها و نمونه‌های خروجی با قرارداد جدید

### ۳.۱. ابزار `search_codal_disclosures`
جستجوی رسمی اطلاعیه‌های کدال با فیلترهای استاندارد بورس ایران.

**پارامترهای ورودی:**
- `symbol` (string, اختیاری): نماد بورسی (مانند `فولاد`، `فملی`).
- `company_name` (string, اختیاری): کلمه کلیدی در نام شرکت.
- `category` (int, اختیاری, پیش‌فرض `-1`): گروه اطلاعیه.
- `letter_code` (string, اختیاری): کد فرم کدال (مانند `ن-۳۰`).
- `from_date` (string, اختیاری): تاریخ شروع شمسی (`1403/01/01`).
- `to_date` (string, اختیاری): تاریخ پایان شمسی (`1403/06/31`).
- `page` (int, اختیاری, پیش‌فرض `1`): شماره صفحه.
- `page_size` (int, اختیاری, پیش‌فرض `10`, سقف `20`): تعداد نتایج.
- `audited_only` (bool, اختیاری, پیش‌فرض `false`): فیلتر صرفاً گزارش‌های حسابرسی‌شده.

**نمونه خروجی استاندارد:**
```json
{
  "schema_version": "1.0.0",
  "status": "success",
  "data": {
    "page": 1,
    "total_results": 2,
    "total_pages": 1,
    "count": 1,
    "results": [
      {
        "tracing_no": 1605314,
        "symbol": "فولاد",
        "company_name": "فولاد مبارکه اصفهان",
        "title": "اطلاعات و صورت‌های مالی میاندوره‌ای دوره 6 ماهه منتهی به 1403/06/31 (حسابرسی شده)",
        "letter_code": "ن-۳۱",
        "publish_date_shamsi": "1403/07/28 14:35:10",
        "publish_date_gregorian": "2024-10-19T14:35:10+03:30",
        "sent_date_shamsi": "1403/07/28 14:32:00",
        "sent_date_gregorian": "2024-10-19T14:32:00+03:30",
        "financial_period_shamsi": "1403/06/31",
        "financial_period_iso": "2024-09-21",
        "web_url": "https://codal.ir/Reports/Decision.aspx?LetterSerial=1289456&rt=0&let=6",
        "pdf_url": "https://codal.ir/Reports/DownloadFile.aspx?id=1289456&type=pdf",
        "excel_url": "https://codal.ir/Reports/DownloadFile.aspx?id=1289456&type=excel",
        "has_html": true,
        "has_pdf": true,
        "has_excel": true,
        "is_audited": true,
        "is_estimate": false,
        "under_supervision": false,
        "attachment_type": "multiple",
        "extraction_capability": "Metadata available. Direct HTML web report view available. Structured Excel data export available. PDF archival copy available."
      }
    ]
  },
  "meta": {
    "source": "codal.ir",
    "fetched_at": "2026-10-11T13:48:27Z",
    "timezone": "Asia/Tehran",
    "calendar": "solar_hijri",
    "is_cached": false,
    "cache_age_seconds": 0
  },
  "warnings": [],
  "error": null
}
```

---

### ۳.۲. ابزار `get_codal_disclosure`
دریافت مشخصات و لینک‌های رسمی یک اطلاعیه خاص بر اساس شماره پیگیری (`tracing_no`).

**پارامترهای ورودی:**
- `tracing_no` (int, اجباری): شماره پیگیری کدال (مانند `1605314`).

**نمونه خروجی استاندارد:**
```json
{
  "schema_version": "1.0.0",
  "status": "success",
  "data": {
    "tracing_no": 1605314,
    "symbol": "فولاد",
    "company_name": "فولاد مبارکه اصفهان",
    "title": "اطلاعات و صورت‌های مالی میاندوره‌ای دوره 6 ماهه منتهی به 1403/06/31 (حسابرسی شده)",
    "letter_code": "ن-۳۱",
    "publish_date_shamsi": "1403/07/28 14:35:10",
    "publish_date_gregorian": "2024-10-19T14:35:10+03:30",
    "sent_date_shamsi": "1403/07/28 14:32:00",
    "sent_date_gregorian": "2024-10-19T14:32:00+03:30",
    "financial_period_shamsi": "1403/06/31",
    "financial_period_iso": "2024-09-21",
    "web_url": "https://codal.ir/Reports/Decision.aspx?LetterSerial=1289456&rt=0&let=6",
    "pdf_url": "https://codal.ir/Reports/DownloadFile.aspx?id=1289456&type=pdf",
    "excel_url": "https://codal.ir/Reports/DownloadFile.aspx?id=1289456&type=excel",
    "has_html": true,
    "has_pdf": true,
    "has_excel": true,
    "is_audited": true,
    "is_estimate": false,
    "under_supervision": false,
    "attachment_type": "multiple",
    "extraction_capability": "Metadata available. Direct HTML web report view available. Structured Excel data export available. PDF archival copy available."
  },
  "meta": {
    "source": "codal.ir",
    "fetched_at": "2026-10-11T13:48:27Z",
    "timezone": "Asia/Tehran",
    "calendar": "solar_hijri",
    "is_cached": false,
    "cache_age_seconds": 0
  },
  "warnings": [],
  "error": null
}
```

---

### ۳.۳. ابزار `get_codal_financial_reports`
دریافت سابقه صورت‌های مالی دوره‌ای ۳، ۶، ۹ و ۱۲ ماهه شرکت.

**پارامترهای ورودی:**
- `symbol` (string, اجباری): نماد بورسی.
- `from_date` (string, اختیاری): تاریخ شروع شمسی.
- `to_date` (string, اختیاری): تاریخ پایان شمسی.
- `page` (int, اختیاری, پیش‌فرض `1`): شماره صفحه.

**نمونه خروجی استاندارد:**
```json
{
  "schema_version": "1.0.0",
  "status": "success",
  "data": {
    "symbol": "فولاد",
    "company_name": "فولاد مبارکه اصفهان",
    "total_found": 8,
    "page": 1,
    "reports": [
      {
        "tracing_no": 1605314,
        "title": "اطلاعات و صورت‌های مالی میاندوره‌ای دوره 6 ماهه منتهی به 1403/06/31 (حسابرسی شده)",
        "report_period": "6-Month (Interim)",
        "financial_period_shamsi": "1403/06/31",
        "financial_period_iso": "2024-09-21",
        "publish_date_shamsi": "1403/07/28 14:35:10",
        "publish_date_gregorian": "2024-10-19T14:35:10+03:30",
        "is_audited": true,
        "currency": "IRR (Iranian Rial)",
        "web_url": "https://codal.ir/Reports/Decision.aspx?LetterSerial=1289456&rt=0&let=6",
        "excel_url": "https://excel.codal.ir/service/Excel/GetAll/1289456/0"
      }
    ]
  },
  "meta": {
    "source": "codal.ir",
    "fetched_at": "2026-10-11T13:48:27Z",
    "timezone": "Asia/Tehran",
    "calendar": "solar_hijri",
    "units": {
      "financial_values": "as_stated_in_codal_report"
    }
  },
  "warnings": [],
  "error": null
}
```

---

### ۳.۴. ابزار `get_codal_announcement_summary`
دریافت خلاصه امن و ساختاریافته اطلاعیه با تفکیک صریح داده‌های موجود از بخش‌های مفقود.

**پارامترهای ورودی:**
- `tracing_no` (int, اجباری): شماره پیگیری کدال.

**نمونه خروجی استاندارد با هشدارهای استخراج:**
```json
{
  "schema_version": "1.0.0",
  "status": "success",
  "data": {
    "tracing_no": 1605314,
    "symbol": "فولاد",
    "company_name": "فولاد مبارکه اصفهان",
    "title": "گزارش فعالیت ماهانه دوره 1 ماهه منتهی به 1403/06/31",
    "letter_code": "ن-30",
    "category": "گزارش فعالیت ماهانه",
    "publish_date_shamsi": "1403/07/28 14:35:10",
    "publish_date_gregorian": "2024-10-19T14:35:10+03:30",
    "web_url": "https://codal.ir/Reports/Decision.aspx?LetterSerial=1289456&rt=0&let=6",
    "verified_metadata": {
      "is_audited": false,
      "under_supervision": false
    },
    "missing_data": [
      "Auditor's detailed notes and qualifications are not present in search metadata",
      "Exact segment breakdown requires parsing interactive Excel attachment"
    ],
    "available_attachments": [
      {
        "type": "excel",
        "url": "https://excel.codal.ir/service/Excel/GetAll/1289456/0",
        "description": "Full interactive tabular workbook containing detailed disclosures"
      }
    ],
    "safety_notice": "Extracted strictly from verified Codal metadata; missing raw sub-tables are explicitly flagged."
  },
  "meta": {
    "source": "codal.ir",
    "fetched_at": "2026-10-11T13:48:27Z",
    "timezone": "Asia/Tehran",
    "calendar": "solar_hijri"
  },
  "warnings": [
    {
      "code": "MISSING_SECTION",
      "message": "Missing or unextractable section: Auditor's detailed notes and qualifications are not present in search metadata",
      "severity": "info"
    },
    {
      "code": "MISSING_SECTION",
      "message": "Missing or unextractable section: Exact segment breakdown requires parsing interactive Excel attachment",
      "severity": "info"
    }
  ],
  "error": null
}
```

---

### ۳.۵. ابزار `get_codal_company_reports`
فهرست کلیه گزارش‌ها و افشاهای یک شرکت در یک بازه زمانی.

**پارامترهای ورودی:**
- `symbol` (string, اجباری): نماد شرکت.
- `from_date` (string, اختیاری): تاریخ شروع شمسی.
- `to_date` (string, اختیاری): تاریخ پایان شمسی.
- `page` (int, اختیاری, پیش‌فرض `1`): شماره صفحه.

**نمونه خروجی استاندارد:**
```json
{
  "schema_version": "1.0.0",
  "status": "success",
  "data": {
    "symbol": "فولاد",
    "company_name": "فولاد مبارکه اصفهان",
    "total_found": 45,
    "page": 1,
    "disclosures": [
      {
        "tracing_no": 1605314,
        "symbol": "فولاد",
        "company_name": "فولاد مبارکه اصفهان",
        "title": "گزارش فعالیت ماهانه دوره 1 ماهه منتهی به 1403/06/31",
        "letter_code": "ن-30",
        "publish_date_shamsi": "1403/07/28 14:35:10",
        "publish_date_gregorian": "2024-10-19T14:35:10+03:30",
        "web_url": "https://codal.ir/Reports/Decision.aspx?LetterSerial=1289456&rt=0&let=6",
        "pdf_url": "https://codal.ir/Reports/DownloadFile.aspx?hs=1289456&ft=1005",
        "excel_url": "https://excel.codal.ir/service/Excel/GetAll/1289456/0",
        "has_html": true,
        "has_pdf": true,
        "has_excel": true,
        "is_audited": false,
        "is_estimate": false,
        "under_supervision": false,
        "attachment_type": "multiple",
        "extraction_capability": "Metadata verified. Direct web view available. Raw attachments downloadable."
      }
    ]
  },
  "meta": {
    "source": "codal.ir",
    "fetched_at": "2026-10-11T13:48:27Z",
    "timezone": "Asia/Tehran",
    "calendar": "solar_hijri"
  },
  "warnings": [],
  "error": null
}
```
