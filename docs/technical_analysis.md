# مستندات موتور تحلیل تکنیکال (Technical Analysis Engine) — فاز ششم

این سند معماری، تعاریف ریاضی، پارامترهای پیش‌فرض، رفتار در شرایط مرزی، و قرارداد ورودی/خروجی ابزار MCP تحلیل تکنیکال (`analyze_symbol_technicals`) در پروژه **IranMarketMCP** را تشریح می‌کند.

---

## ۱. اصول معماری و طراحی

پکیج `internal/analysis/technical` با رعایت اصول زیر پیاده‌سازی شده است:
1. **جداسازی کامل از Providerها و MCP Handlers:** موتور تحلیل صرفاً ساختارهای استانداردشده `Candle` را می‌پذیرد و هیچ‌گونه وابستگی به TSETMC، Codal، شبکه یا سیستم‌عامل ندارد.
2. **محاسبات قطعی (Deterministic) و بدون درخواست شبکه:** هر محاسبه با ورودی یکسان، خروجی ۱۰۰٪ یکسان تولید می‌کند.
3. **جلوگیری از نشت اطلاعات آینده (No Future Leakage):** داده‌ها قبل از پردازش به ترتیب زمانی صعودی ($t=0$ قدیمی‌ترین تا $t=N-1$ جدیدترین) مرتب شده و هر نقطه زمانی صرفاً از کندل‌های پیش از خود یا نقطه جاری استفاده می‌کند.
4. **رفتار صریح با Warm-up و داده‌های ناکافی:** در دوره‌هایی که داده‌ها به حد نصاب یک شاخص نرسیده‌اند، مقدار `null` برگردانده می‌شود؛ هرگز عدد فرضی یا صفر ساختگی درج نمی‌شود.
5. **عدم صدور سیگنال یا مشاوره معاملاتی:** مطابق محدودیت‌های صریح پروژه، هیچ‌گونه سیگنال خرید/فروش، استراتژی خودکار یا توصیه سرمایه‌گذاری تولید نمی‌شود.

---

## ۲. شاخص‌های پیاده‌سازی‌شده و فرمول‌های محاسباتی

### ۲.۱. میانگین متحرک ساده (SMA — Simple Moving Average)
- **فرمول:**
  $$\text{SMA}_t = \frac{1}{n} \sum_{i=0}^{n-1} P_{t-i}$$
- **حداقل داده موردنیاز:** $n$ کندل.
- **مقداردهی اولیه (Seed):** از ایندکس $n-1$ در آرایه کندل‌ها محاسبه می‌شود. مقادیر اندیس‌های $0$ تا $n-2$ برابر `null` هستند.
- **دوره‌های پیش‌فرض:** ۲۰ و ۵۰ روزه.

### ۲.۲. میانگین متحرک نمایی (EMA — Exponential Moving Average)
- **فرمول:**
  $$\alpha = \frac{2}{n + 1}$$
  $$\text{EMA}_t = (P_t \times \alpha) + (\text{EMA}_{t-1} \times (1 - \alpha))$$
- **روش مقداردهی اولیه (Seed):** اولین مقدار در اندیس $n-1$ با میانگین متحرک ساده ($n$ کندل اول) مقداردهی می‌شود:
  $$\text{EMA}_{n-1} = \text{SMA}_n(P_{0 \dots n-1})$$
- **حداقل داده موردنیاز:** $n$ کندل.
- **دوره‌های پیش‌فرض:** ۱۲ و ۲۶ روزه.

### ۲.۳. شاخص قدرت نسبی (RSI — Wilder's Relative Strength Index)
- **فرمول:**
  $$\text{RS} = \frac{\text{AvgGain}_t}{\text{AvgLoss}_t}$$
  $$\text{RSI}_t = 100 - \left(\frac{100}{1 + \text{RS}}\right)$$
- **روش هموارسازی Wilder:**
  - اولین میانگین سود/زیان در اندیس $n$، میانگین ساده تغییرات مثبت و منفی در $n$ روز اول است.
  - گام‌های بعدی:
    $$\text{AvgGain}_t = \frac{\text{AvgGain}_{t-1} \times (n-1) + \text{Gain}_t}{n}$$
    $$\text{AvgLoss}_t = \frac{\text{AvgLoss}_{t-1} \times (n-1) + \text{Loss}_t}{n}$$
- **رفتار در شرایط مرزی:**
  - بازار کاملاً بدون تغییر ($\text{AvgGain}=0$ و $\text{AvgLoss}=0$): $\text{RSI} = 50.0$
  - روند صعودی یک‌طرفه با صفر افت قیمت ($\text{AvgLoss}=0$ و $\text{AvgGain}>0$): $\text{RSI} = 100.0$
  - روند نزولی یک‌طرفه با صفر رشد قیمت ($\text{AvgGain}=0$ و $\text{AvgLoss}>0$): $\text{RSI} = 0.0$
- **حداقل داده موردنیاز:** $n + 1$ کندل (به دلیل نیاز به $n$ بازه تغییر قیمت).
- **دوره پیش‌فرض:** ۱۴ روزه.

### ۲.۴. مکدی (MACD — Moving Average Convergence Divergence)
- **اجزا:**
  - خط مکدی: $\text{MACD Line} = \text{EMA}_{\text{fast}} - \text{EMA}_{\text{slow}}$
  - خط سیگنال: $\text{Signal Line} = \text{EMA}_{\text{signal}}(\text{MACD Line})$
  - هیستوگرام: $\text{Histogram} = \text{MACD Line} - \text{Signal Line}$
- **حداقل داده موردنیاز:**
  - برای خط مکدی: $\text{slow}$ کندل (پیش‌فرض ۲۶).
  - برای خط سیگنال و هیستوگرام: $\text{slow} + \text{signal} - 1$ کندل (پیش‌فرض ۳۴ کندل).
- **دوره‌های پیش‌فرض:** Fast: 12, Slow: 26, Signal: 9.

### ۲.۵. باندهای بولینگر (Bollinger Bands)
- **اجزا:**
  - باند میانی: $\text{Middle} = \text{SMA}_n(P)$
  - انحراف معیار جامعه (Population Standard Deviation):
    $$\sigma = \sqrt{\frac{1}{n} \sum_{i=0}^{n-1} (P_{t-i} - \text{Middle})^2}$$
  - باند بالایی: $\text{Upper} = \text{Middle} + (k \times \sigma)$
  - باند پایینی: $\text{Lower} = \text{Middle} - (k \times \sigma)$
  - پهنای باند (BandWidth): $\frac{\text{Upper} - \text{Lower}}{\text{Middle}} \times 100$
  - موقعیت نسبی (%B): $\frac{P_t - \text{Lower}}{\text{Upper} - \text{Lower}}$ (در صورت صفر بودن پهنای باند، برابر 0.5 لحاظ می‌شود).
- **حداقل داده موردنیاز:** $n$ کندل.
- **تنظیمات پیش‌فرض:** دوره ۲۰، ضریب انحراف معیار ۲.۰.

### ۲.۶. میانگین دامنه واقعی (ATR — Average True Range)
- **دامنه واقعی (True Range):**
  $$\text{TR}_t = \max(\text{High}_t - \text{Low}_t, |\text{High}_t - \text{Close}_{t-1}|, |\text{Low}_t - \text{Close}_{t-1}|)$$
- **هموارسازی Wilder:** اولین ATR میانگین حسابی $n$ روز اول TR (از روز دوم تا $n+1$) بوده و روزهای بعدی با فرمول وایلدر هموار می‌شوند:
  $$\text{ATR}_t = \frac{\text{ATR}_{t-1} \times (n-1) + \text{TR}_t}{n}$$
- **حداقل داده موردنیاز:** $n + 1$ کندل.
- **دوره پیش‌فرض:** ۱۴ روزه.

### ۲.۷. درصد تغییر دوره‌ای قیمت
- محاسبه درصد تغییر قیمت هر روز نسبت به کندل ماقبل:
  $$\Delta\% = \frac{\text{Close}_t - \text{Close}_{t-1}}{\text{Close}_{t-1}} \times 100$$
- کندل اول همواره `null` است.

### ۲.۸. تحلیل حجم (Volume Analysis)
- میانگین متحرک ساده حجم با دوره پیش‌فرض ۲۰ روزه.
- نسبت حجم روز جاری به میانگین حجم ۲۰ روزه ($\text{Volume Ratio}$).

---

## ۳. منبع قیمت در بازار بورس ایران (Closing vs Last Trade)

در بورس تهران دو مفهوم قیمت وجود دارد:
1. **قیمت پایانی (`PClosing` / Closing Price):** میانگین وزنی معاملات روز با لحاظ حجم مبنا که مبنای دامنه نوسان روز بعد است. تحلیل‌گران تکنیکال بورس تهران عموماً از قیمت پایانی به عنوان قیمت بسته شدن استفاده می‌کنند.
2. **آخرین قیمت معامله (`PDrCotVal` / Last Trade Price):** آخرین معامله انجام‌شده در ساعت ۱۲:۳۰.

ابزار `analyze_symbol_technicals` به صورت پیش‌فرض از `closing` استفاده می‌کند، اما از طریق پارامتر `price_source: "last_trade"` اجازه محاسبه روی آخرین معامله را نیز می‌دهد.

---

## ۴. محدودیت داده‌های خام و بدون تعدیل (Unadjusted Data)

> [!WARNING]
> داده‌های دریافتی از هسته TSETMC از نوع قیمت‌های خام روزانه هستند و به صورت خودکار تعدیل افزایش سرمایه یا سود نقدی (DPS) روی آنها اعمال نشده است. در تاریخ‌های مجمع و بازگشایی نمادها، گپ‌های قیمتی ساختاری در داده‌ها دیده می‌شود. این موضوع همیشه با هشدار `UNADJUSTED_PRICE` در پاسخ متادیتا منعکس می‌گردد.

---

## ۵. مشخصات ابزار MCP: `analyze_symbol_technicals`

### ۵.۱. پارامترهای ورودی

| نام پارامتر | نوع | الزامی؟ | پیش‌فرض | توضیحات |
| :--- | :--- | :---: | :---: | :--- |
| `symbol_or_inscode` | string | بله | - | نماد فارسی (مانند فولاد، خودرو) یا InsCode عددی |
| `limit` | integer | خیر | 60 | تعداد کندل‌های دریافتی (بین ۱۵ تا ۳۰۰) |
| `price_source` | string | خیر | "closing" | انتخاب منبع قیمت: `"closing"` یا `"last_trade"` |
| `rsi_period` | integer | خیر | 14 | دوره محاسباتی RSI |
| `bb_period` | integer | خیر | 20 | دوره باندهای بولینگر |
| `bb_std_mult` | number | خیر | 2.0 | ضریب انحراف معیار بولینگر |
| `macd_fast` | integer | خیر | 12 | دوره EMA سریع مکدی |
| `macd_slow` | integer | خیر | 26 | دوره EMA کند مکدی |
| `macd_signal` | integer | خیر | 9 | دوره خط سیگنال مکدی |
| `atr_period` | integer | خیر | 14 | دوره محاسباتی ATR |
| `volume_sma_period` | integer | خیر | 20 | دوره میانگین متحرک حجم |

### ۵.۲. ساختار خروجی و نمونه واقعی تاییدشده (نماد فولاد - ۴۰ کندل)

پاسخ کاملاً در چارچوب استاندارد `Response[AnalysisResult]` کپسوله‌سازی می‌شود. نمونه زیر خروجی واقعی و تاییدشده ابزار برای نماد فولاد با سابقه ۴۰ کندل تا تاریخ `2026-10-10` است:

```json
{
  "schema_version": "1.0.0",
  "status": "success",
  "data": {
    "symbol": "فولاد",
    "ins_code": "46348559193224090",
    "candle_count": 40,
    "is_adjusted": false,
    "price_source_used": "closing",
    "config_used": {
      "sma_periods": [20, 50],
      "ema_periods": [12, 26],
      "rsi_period": 14,
      "macd_fast": 12,
      "macd_slow": 26,
      "macd_signal": 9,
      "bb_period": 20,
      "bb_std_dev_mult": 2.0,
      "atr_period": 14,
      "volume_sma_period": 20,
      "price_source": "closing"
    },
    "latest": {
      "date": "2026-10-10",
      "date_shamsi": "1405/07/18",
      "close": 4100.0,
      "price_change_percent": 2.756892230576441,
      "sma": {
        "sma_20": 3472.0,
        "sma_50": null
      },
      "ema": {
        "ema_12": 3687.234880033953,
        "ema_26": 3356.456393256546
      },
      "rsi": 88.1078776543268,
      "macd": {
        "macd": 330.77848677740667,
        "signal": 298.2364892453773,
        "histogram": 32.54199753202937
      },
      "bollinger_bands": {
        "middle": 3472.0,
        "upper": 4050.3058014580174,
        "lower": 2893.6941985419826,
        "bandwidth": 33.312546166936485,
        "percent_b": 1.0429653294301164
      },
      "atr": 120.55338333373456,
      "volume": {
        "current_volume": 923535683,
        "average_volume": 4021767871.9,
        "volume_ratio": 0.2296342584694464
      }
    },
    "recent_series": [
      {
        "date": "2026-10-10",
        "date_shamsi": "1405/07/18",
        "close": 4100.0,
        "price_change_percent": 2.756892230576441,
        "sma": {
          "sma_20": 3472.0,
          "sma_50": null
        },
        "ema": {
          "ema_12": 3687.234880033953,
          "ema_26": 3356.456393256546
        },
        "rsi": 88.1078776543268,
        "macd": {
          "macd": 330.77848677740667,
          "signal": 298.2364892453773,
          "histogram": 32.54199753202937
        },
        "bollinger_bands": {
          "middle": 3472.0,
          "upper": 4050.3058014580174,
          "lower": 2893.6941985419826,
          "bandwidth": 33.312546166936485,
          "percent_b": 1.0429653294301164
        },
        "atr": 120.55338333373456,
        "volume": {
          "current_volume": 923535683,
          "average_volume": 4021767871.9,
          "volume_ratio": 0.2296342584694464
        }
      }
    ],
    "warmup_notes": [
      "SMA 50 requires at least 50 candles (received 40); value is null.",
      "Data source provides raw unadjusted prices. Corporate actions cause price discontinuities."
    ],
    "disclaimer": "محاسبات ارائه‌شده صرفاً مقادیر شاخص‌های تکنیکال بر پایه قیمت‌های خام تاریخی است و به هیچ عنوان سیگنال خرید، فروش یا پیشنهاد سرمایه‌گذاری نمی‌باشد."
  },
  "meta": {
    "source": "tsetmc.com",
    "fetched_at": "2026-10-11T15:20:00Z",
    "timezone": "Asia/Tehran",
    "calendar": "gregorian",
    "is_cached": false,
    "cache_age_seconds": 0.0,
    "units": {
      "price": "IRR",
      "volume": "shares",
      "value": "IRR"
    }
  },
  "warnings": [
    {
      "code": "UNADJUSTED_PRICE",
      "message": "Historical prices are raw and unadjusted for capital increases or dividends (بدون تعدیل). Price drops due to corporate actions are not adjusted.",
      "severity": "info"
    }
  ],
  "error": null
}
```

### ۵.۳. مدیریت داده‌های نامعتبر بالادستی و هشدارها
در صورتی که داده‌های دریافتی از TSETMC دارای رکوردهای مخدوش (مانند قیمت منفی، صفر، یا فاقد تاریخ) باشند، موتور آنها را بدون هشدار نادیده نمی‌گیرد؛ بلکه تعداد رکوردهای رد شده را شمارش کرده و هشدار `SKIPPED_INVALID_RECORDS` با شدت `warning` در آرایه `warnings` درج می‌کند. همچنین چنانچه تعداد کندل‌های معتبر برای یک شاخص (مانند SMA 50 در یک سری ۴۰ تایی) کافی نباشد، مقدار آن `null` بوده و توضیح شفاف در `warmup_notes` ذکر می‌گردد.

