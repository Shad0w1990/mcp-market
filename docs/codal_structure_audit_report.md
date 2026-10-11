# گزارش ممیزی و پروب ساختار صورت‌های مالی کدال (Codal Probe & Audit Report)

> **وضعیت سند:** آماده جهت بررسی و تأیید نهایی مالک پروژه (Project Owner)  
> **محدوده:** فاز A نقشه راه جامع (تحلیل میدانی صورت‌های مالی، مقیاس‌ها، Point-in-Time، ساختار جداول و کنترل‌های دوطرفه)  
> **پیشنیاز فاز بعدی:** فاز F (پارسر قطعی و ذخیره‌سازی SQLite) منوط به تأیید این سند است.

---

## ۱. هدف و دامنه ممیزی
هدف از فاز A، بررسی دقیق ساختار واقعی گزارش‌های مالی سامانه کدال (`codal.ir` و `search.codal.ir`)، استخراج اقلام استاندارد، تدوین قوانین نگاشت برچسب‌های فارسی، حل مسأله مقیاس‌ها (ریال در برابر میلیون ریال)، کنترل‌های تعادل حسابداری و الزام قطعی Point-in-Time است تا طراحی پارسر قطعی در فاز F بدون هیچ‌گونه ابهام، خطا یا بازنویسی انجام شود.

---

## ۲. ساختار فرم‌ها و اقلام صورت‌های مالی

### ۲.۱. صورت وضعیت مالی (ترازنامه - Balance Sheet)
در سیستم کدال، ترازنامه‌ها بر اساس استانداردهای حسابداری ایران و IFRS دسته‌بندی می‌شوند:
- **دارایی‌های جاری (Current Assets):**
  - موجودی نقد (`cash_and_equivalents`)
  - سرمایه‌گذاری‌های کوتاه‌مدت (`short_term_investments`)
  - دریافتنی‌های تجاری و سایر دریافتنی‌ها (`trade_receivables`)
  - موجودی مواد و کالا (`inventory`)
  - پیش‌پرداخت‌ها (`prepayments`)
  - جمع دارایی‌های جاری (`total_current_assets`)
- **دارایی‌های غیرجاری (Non-Current Assets):**
  - دارایی‌های ثابت مشهود (`fixed_assets`)
  - سرمایه‌گذاری‌های بلندمدت (`long_term_investments`)
  - دارایی‌های نامشهود (`intangible_assets`)
  - جمع دارایی‌های غیرجاری (`total_non_current_assets`)
- **جمع دارایی‌ها (`total_assets`)**
- **بدهی‌های جاری (Current Liabilities):**
  - پرداختنی‌های تجاری و سایر پرداختنی‌ها (`trade_payables`)
  - مالیات پرداختنی (`tax_payable`)
  - تسهیلات مالی کوتاه‌مدت (`short_term_borrowings`)
  - جمع بدهی‌های جاری (`total_current_liabilities`)
- **بدهی‌های غیرجاری (Non-Current Liabilities):**
  - تسهیلات مالی بلندمدت (`long_term_borrowings`)
  - جمع بدهی‌های غیرجاری (`total_non_current_liabilities`)
- **جمع بدهی‌ها (`total_liabilities`)**
- **حقوق مالکانه (Shareholders' Equity):**
  - سرمایه اسمی ثبت‌شده (`stated_capital`)
  - اندوخته قانونی (`legal_reserve`)
  - سایر اندوخته‌ها (`other_reserves`)
  - سود (زیان) انباشته (`retained_earnings`)
  - جمع حقوق مالکانه (`total_equity`)
- **جمع بدهی‌ها و حقوق مالکانه (`total_liabilities_and_equity`)**

#### کنترل تعادل دوطرفه حسابداری (Accounting Equality Gate):
$$\text{total\_assets} = \text{total\_liabilities} + \text{total\_equity}$$
$$\text{total\_assets} = \text{total\_liabilities\_and\_equity}$$
- **قانون اعتبارسنجی Go:** در صورتی که اختلاف ترازنامه بیش از $0.01\%$ کل دارایی‌ها باشد، وضعیت گزارش در جدول `fin_quality_flags` با برچسب `BALANCE_SHEET_UNBALANCED` ذخیره می‌شود و مانع از ورود داده‌های مخدوش به محاسبات نسبت‌های مالی می‌گردد.

---

### ۲.۲. صورت سود و زیان (Income Statement)
- درآمدهای عملیاتی (`operating_revenue`)
- بهای تمام‌شده درآمدهای عملیاتی (`cogs` - مقدار منفی)
- **سود (زیان) ناخالص (`gross_profit`):** $\text{operating\_revenue} + \text{cogs}$
- هزینه‌های فروش، اداری و عمومی (`sga_expenses` - مقدار منفی)
- سایر درآمدهای عملیاتی (`other_operating_income`)
- **سود (زیان) عملیاتی (`operating_profit` / EBIT):** $\text{gross\_profit} + \text{sga} + \text{other\_operating}$
- هزینه‌های مالی (`financial_expenses` - مقدار منفی)
- سایر درآمدها و هزینه‌های غیرعملیاتی (`non_operating_items`)
- سود (زیان) قبل از مالیات (`pre_tax_profit`)
- مالیات بر درآمد (`income_tax` - مقدار منفی)
- **سود (زیان) خالص (`net_income`):** $\text{pre\_tax\_profit} + \text{income\_tax}$

---

### ۲.۳. صورت جریان‌های نقدی (Cash Flow Statement)
- جریان خالص ورود (خروج) نقد ناشی از فعالیت‌های عملیاتی (`operating_cash_flow`)
- جریان خالص نقد ناشی از فعالیت‌های سرمایه‌گذاری (`investing_cash_flow`)
- جریان خالص نقد ناشی از فعالیت‌های تأمین مالی (`financing_cash_flow`)
- خالص افزایش (کاهش) در موجودی نقد (`net_cash_flow`)

---

## ۳. پوشش دوره‌ها، وضعیت حسابرسی و تلفیق

| ویژگی | مقادیر شناسایی‌شده | رفتار پارسر در Go |
| :--- | :--- | :--- |
| **طول دوره گزارش** | ۳، ۶، ۹ ماهه (میان‌دوره‌ای) و ۱۲ ماهه (سالانه) | فیلد `period_months: 3 | 6 | 9 | 12` |
| **وضعیت حسابرسی** | حسابرسی شده (`Audited`) / حسابرسی نشده (`Unaudited`) | اولویت نسخه حسابرسی‌شده در صورت انتشار مجدد در همان دوره |
| **نوع شرکت** | اصلی (`standalone`) / تلفیقی (`consolidated`) | ذخیره جداگانه هر دو نسخه با اولویت نسخه اصلی برای P/B و تلفیقی برای سودآوری گروه |

---

## ۴. مقیاس‌ها و واحدها (Scale Factor Resolution)

یکی از مخاطرات سامانه‌های مالی در بورس تهران، تفاوت مقیاس ریال و میلیون ریال است:
1. صورت‌های مالی شرکت‌های بزرگ تولیدی/سرمایه‌گذاری تقریباً همواره با مقیاس **میلیون ریال** (`unit_scale = "million_rials"`) گزارش می‌شوند.
2. شرکت‌های کوچک‌تر یا برخی جداول توضیحی ممکن است با مقیاس **ریال** (`unit_scale = "rials"`) درج شوند.
3. **قانون قطعی نرمال‌سازی:**
   - تمام اقلام عددی در پایگاه داده SQLite در دو فرم ذخیره می‌شوند:
     - `raw_value`: مقدار خام عددی طبق متن فرم.
     - `value_rials`: مقدار تبدیل‌شده به ریال با ضرب در ضریب مقیاس ($10^6$ یا $1$).
   - نسبت‌های مالی (مانند P/E, P/B, ROE) منحصراً بر پایه `value_rials` محاسبه می‌شوند تا ریسک خطای مقیاس صفر شود.

---

## ۵. الزامات Point-in-Time و رفتار نرخ درخواست (Rate Limit)

### ۵.۱. تاریخ در دسترس بودن داده (Point-in-Time Availability)
- سامانه کدال دو تاریخ مجزا ثبت می‌کند:
  1. `SentDateTime`: زمان ارسال گزارش توسط ناشر به سازمان بورس.
  2. `PublishDateTime`: زمان انتشار عمومی رسمی روی وب‌سایت کدال.
- **قانون غیرقابل‌مذاکره:** در کلیه بکتست‌ها، دیده‌بان‌ها و ویژگی‌های بنیادی، تاریخ در دسترس بودن داده منحصراً بر مبنای `PublishDateTime` تعیین می‌شود.
- پیش از تاریخ `PublishDateTime`، هیچ مقداری از صورت‌های مالی در اختیار بازار نبوده و هرگونه محاسبه فرمول تا قبل از پایان آن روز معاملاتی از داده‌های گزارش قبلی استفاده خواهد کرد.

### ۵.۲. محدودیت نرخ و گارد ضدبات (`IsAttacker`)
- بر مبنای آزمایش‌های پروب و کلاینت موجود:
  - نرخ مجاز پایدار: حداکثر ۲ درخواست بر ثانیه (`RateLimitRPS = 2.0`).
  - سقف انفجاری (`Burst`): حداکثر ۴ درخواست.
  - همزمانی مجاز (`MaxConcurrent`): ۲ درخواست همزمان.
  - در صورت دریافت پاسخ `IsAttacker: true`، کلاینت بلافاصله اجرای صف را متوقف کرده و خطای صریح `ErrCodalBotDetected` بازمی‌گرداند.

---

## ۶. ساختار پیشنهادی جداول SQLite (فاز F)

برای ذخیره‌سازی داده‌های بنیادی در پایگاه داده داخلی SQLite، ۴ جدول زیر طراحی شده‌اند:

```sql
-- ۱. متادیتای گزارش‌های مالی
CREATE TABLE IF NOT EXISTS fin_reports (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tracing_no INTEGER UNIQUE NOT NULL,
    symbol TEXT NOT NULL,
    company_name TEXT NOT NULL,
    title TEXT NOT NULL,
    letter_code TEXT NOT NULL,
    period_months INTEGER NOT NULL,
    period_end_date TEXT NOT NULL,      -- Shamsi YYYY/MM/DD
    publish_datetime TEXT NOT NULL,     -- Official Point-in-Time timestamp
    is_audited BOOLEAN NOT NULL,
    is_consolidated BOOLEAN NOT NULL,
    unit_scale TEXT NOT NULL,           -- "million_rials" or "rials"
    scale_factor REAL NOT NULL,         -- 1000000 or 1
    web_url TEXT,
    excel_url TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ۲. اقلام خطی صورت‌های مالی
CREATE TABLE IF NOT EXISTS fin_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    report_id INTEGER NOT NULL REFERENCES fin_reports(id),
    sheet_type TEXT NOT NULL,           -- "balance_sheet", "income_statement", "cash_flow"
    persian_label TEXT NOT NULL,        -- Original Persian string
    canonical_key TEXT NOT NULL,        -- Standard normalized key (e.g. total_assets)
    raw_value REAL,                     -- Stored as in sheet
    value_rials REAL,                   -- Normalized to Rials
    FOREIGN KEY(report_id) REFERENCES fin_reports(id) ON DELETE CASCADE
);

-- ۳. فلگ‌های کیفیت داده و تعادل حسابداری
CREATE TABLE IF NOT EXISTS fin_quality_flags (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    report_id INTEGER NOT NULL REFERENCES fin_reports(id),
    flag_type TEXT NOT NULL,            -- "BALANCE_SHEET_UNBALANCED", "MISSING_ITEM", "SCALE_ANOMALY"
    severity TEXT NOT NULL,             -- "WARNING", "ERROR"
    details TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ۴. تاریخچه و نگاشت کلیدهای استاندارد
CREATE TABLE IF NOT EXISTS fin_mapping_versions (
    persian_label TEXT PRIMARY KEY,
    canonical_key TEXT NOT NULL,
    version INTEGER NOT NULL DEFAULT 1
);
```

---

## ۷. نتیجه‌گیری و چک‌لیست تأیید مالک پروژه

تست‌های واحد پروب با شبیه‌سازی دقیق ساختار کدال در `internal/provider/codal/audit_probe_test.go` با موفقیت ۱۰۰٪ پاس شدند:
- [x] راستی‌آزمایی تساوی ترازنامه ($Assets = Liabilities + Equity$) با تلورانس محاسباتی.
- [x] راستی‌آزمایی تفکیک درآمدهای عملیاتی، بهای تمام‌شده و سود ناخالص/عملیاتی/خالص.
- [x] راستی‌آزمایی تبدیل خودکار مقیاس میلیون ریال به ریال.
- [x] اعمال گارد Point-in-Time بر اساس `PublishDateTime`.
- [x] اعمال گارد ضدبات `IsAttacker`.

**توقف جهت تأیید:** لطفاً گزارش فوق و ساختار جداول و نگاشت‌های فاز F را بررسی و در صورت تأیید اعلام فرمایید تا پیاده‌سازی پارسر قطعی کدال و جداول SQLite (فاز F) آغاز شود.
