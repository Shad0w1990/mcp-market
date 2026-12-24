# نقشه راه طراحی، آموزش و اتصال مدل یادگیری ماشین (ML) به `iran-market` MCP

> **خلاصه اجرایی:** به‌جای یک سیستم مبتنی بر قانون (rule-based) یا شبکه‌های حجیم، یک مدل **کوچک و متمرکز جدولی (tabular)** برای بازار ایران طراحی کنید که فیچرهای نقطه‌درزمان (point-in-time) را از هسته موجود `D:\GoProjects\mcp-market` و ابزارهای `iran-market` MCP دریافت کند و خروجی آن یکی از دو هدف **طبقه‌بندی رژیم بازار** یا **رتبه‌بندی مقطعی سهام (Cross-Sectional Ranking)** به‌صورت احتمال/امتیاز پژوهشی باشد. برای شروع (مسیر کم‌اصطکاک)، با **پایتون + Parquet + مدل سبک PyTorch یا Scikit-Learn** و یک **سرور MCP جانبی سبک** شروع کنید و پس از اثبات پایداری در `Walk-Forward` و `Shadow Mode`، مدل را به `ONNX` صادر کرده و مستقیماً درون `mcp-market.exe` اجرا کنید.

> **قید قانونی و پژوهشی:** تمام خروجی‌های این مدل صرفاً ابزار پژوهشی، احتمالاتی و توصیفی هستند؛ هیچ سیگنال خرید/فروش، حد ضرر/سود یا اجرای خودکار سفارش تولید نمی‌شود. در این مسیر از منطق فعلی `internal/analysis/backtest` (کارمزد، مالیات، قفل صف) و `internal/analysis/formulalab/drift.go` (مهر `SHA-256` و کنترل `Drift`) مجدداً استفاده می‌شود.

---

## ۱. وضعیت فعلی محیط و دارایی‌های قابل استفاده مجدد

### ۱.۱ ابزارهای فعال `iran-market` MCP (تأییدشده روی باینری جدید)
باینری `D:\mcp\bin\mcp-market.exe` (سایز `13,836,288` بایت، `SHA256: C9B960B6...`) جایگزین و ری‌استارت شد و در تست اتصال **۲۷ ابزار** با وضعیت `ready` برگرداند.

### ۱.۲ محیط Python محلی (بررسی‌شده در `Python 3.13`)
| کتابخانه | وضعیت نصب | کاربرد در نقشه راه |
|---|---|---|
| `numpy`, `pandas`, `pyarrow` | نصب است | پردازش برداری و ذخیره/خواندن `Parquet` |
| `torch` | نصب است | طراحی MLP سبک یا RankNet بدون نصب پکیج جدید |
| `onnxruntime` | نصب است | اجرای سریع مدل صادرشده با `ONNX` |
| `joblib`, `pydantic`, `mcp` | نصب است | ذخیره آرتیفکت، اعتبارسنجی اسکیما و اتصال MCP با `stdio` |
| `scikit-learn`, `scipy` | نصب نیست | برای `RandomForest` / `HistGradientBoosting` / `Spearman` (نیاز به `uv pip install scikit-learn scipy`) |
| `lightgbm`, `xgboost`, `onnx` | نصب نیست | اختیاری؛ صرفاً در فاز بهینه‌سازی یا export به `ONNX` |

### ۱.۳ ماژول‌های آماده در `D:\GoProjects\mcp-market` که نباید دوباره نوشته شوند
- **رجیستری فیچرها:** `internal/analysis/features/registry.go` و `fundamentals_features.go` (ده‌ها فیچر تکنیکال، آماری، جریان پول، بنیادی نقطه‌درزمان و `censored_vol_60` با Tobit MLE).
- **دامنه نوسان پویا و سانسور صف:** `internal/analysis/limits/schedule.go` (`±3%` تا `2026-12-21` و `±5%` از `2026-12-22`؛ صندوق‌های اهرمی `±4% → ±6% → ±8%`).
- **نرمال‌سازی بنیادی:** `internal/analysis/fundamentals/normalize.go` (TTM و حذف اقلام غیرتکراری) و `piotroski.go` (`ComputePiotroskiFScore` بدون صفرسازی داده ناقص).
- **اسکرینر مرجع (Benchmark):** `internal/analysis/screener/presets.go` (`builtin_multifactor_descriptive`) به‌عنوان خط پایه (baseline) برای مقایسه با مدل ML.
- **موتور بک‌تست و هزینه‌ها:** `internal/analysis/backtest/types.go` (`DefaultFeeModel`: خرید `0.003712`، فروش + مالیات `0.008800`، اسلیپیج `0.001000`، `EnforceLimitLocks` و `BlockedEntryDates`).
- **ارزیابی پیشرو و پایش رانش:** `internal/analysis/research/walkforward.go` و `internal/analysis/formulalab/drift.go` (`PredictionSnapshot` با `SHA-256`، `SpearmanCorrelation`، `DriftStatus`).

---

## ۲. تعریف دقیق مسئله (دو مسیر متمرکز، بدون زیاده‌روی)

به جای ساخت یک مدل همه‌کاره، مسئله را به **یک** هدف متمرکز (یا دو مدل بسیار کوچک مستقل) بشکنید:

| مشخصه | مسیر A: پیش‌بینی رژیم بازار (Regime Classifier) | مسیر B: رتبه‌بندی مقطعی سهام (Cross-Sectional Ranker) |
|---|---|---|
| **واحد داده (سطر)** | یک روز معاملاتی کل بازار (`t`) | یک جفت `(تاریخ t، نماد s)` |
| **سوال اصلی** | احتمال ورود بازار به وضعیت پرتنش/خنثی/رونددار در `h` روز آینده چقدر است؟ | در روز `t` کدام نمادها در افق `h` روز آینده نسبت به شاخص هم‌وزن رتبه بهتری دارند؟ |
| **برچسب (Label)** | `0: risk_off_stress` (`r_ew(t,t+h) < -3%`)، `1: sideways`، `2: risk_on` (`r_ew(t,t+h) > +3%`) | `y_rank = percentile_rank(ret_close(s,t,t+h) - ret_ew(t,t+h))` در `[0, 1]` |
| **خروجی مدل** | احتمال کالیبره‌شده `[p_off, p_flat, p_on]` + برچسب عدم قطعیت | امتیاز نسبی + رتبه صدکی + درصد پوشش فیچرها (`feature_coverage`) |
| **افق پیشنهادی (`h`)** | `5` یا `10` جلسه معاملاتی | `5` یا `10` جلسه معاملاتی (حداقل بالاتر از نویز ۱ روزه و جبران هزینه رفت‌وبرگشت ~`1.35%`) |
| **نیاز به حجم داده** | متوسط (۱ سطر در روز؛ نیاز به چند سال تاریخچه) | خوب (صدها نماد × صدها روز؛ گزینه بهتر برای یادگیری واقعی در شروع) |

> **پیشنهاد عملی (Ponytail):** اگر هدف شما مقایسه سهام است، **اول مسیر B** را بسازید (تعداد نمونه خیلی بیشتر است و با `builtin_multifactor_descriptive` قابل مقایسه مستقیم است). مسیر A را به‌صورت یک کلاسیفایر ساده باینری (`P(stress_next_5d)`) روی داده تاریخی شاخص، عرض بازار و کلان اضافه کنید و از خروجی آن به‌عنوان ورودی `BlockedEntryDates` در بک‌تست استفاده کنید.

---

## ۳. انتخاب معماری مدل (مقایسه گزینه‌های سبک و مناسب داده جدولی)

در داده‌های روزانه بازار ایران (تعداد محدود نمونه، نویز بالا، سانسور صف‌های خرید/فروش و تغییر ناگهانی دامنه نوسان)، شبکه‌های عمیق سنگین یا Transformer معمولاً روی نویز بیش‌برازش (overfit) می‌کنند.

| معیار | `RandomForest` (Scikit-Learn) | `HistGradientBoosting` (Scikit-Learn) | MLP سبک 2 لایه (PyTorch) |
|---|---|---|---|
| **مناسب برای داده محدود** | عالی | عالی | متوسط (نیاز به regularization قوی) |
| **مدیریت داده گمشده (`NaN`)** | نیازمند impute در هر fold | پشتیبانی بومی از `NaN` (خیلی مهم برای کدال!) | نیازمند mask یا impute + ستون `is_missing` |
| **یادگیری تعامل غیرخطی** | خوب و پایدار | بسیار خوب روی داده جدولی | خوب، مناسب برای loss رتبه‌بندی (`Pairwise` / `ListNet`) |
| **سرعت آموزش/استنتاج** | سریع | بسیار سریع | سریع روی CPU |
| **کالیبراسیون و تفسیر** | بالا (`feature_importances_` / `permutation`) | بالا | نیاز به `Calibrator` و تحلیل حساسیت گرادیان/SHAP |
| **نیاز به نصب پکیج جدید** | بله (`scikit-learn`) | بله (`scikit-learn`) | **خیر (`torch` همین الان نصب است)** |

### ۳.۱ معماری پیشنهادی دوگزینه‌ای
- **گزینه ۱ (توصیه‌شده برای اولین نسخه واقعی جدولی — Scikit-Learn):**
  - **مسیر B (رتبه‌بندی):** `HistGradientBoostingRegressor(max_depth=4, max_leaf_nodes=15, learning_rate=0.05, min_samples_leaf=50, l2_regularization=2.0)` (یا `RandomForestRegressor(n_estimators=300, max_depth=6, min_samples_leaf=25)` به‌عنوان مدل دوم برای sanity check و ensemble ساده میانگین).
  - **مسیر A (رژیم):** `LogisticRegression(class_weight="balanced", C=0.5)` به‌عنوان baseline خطی + `RandomForestClassifier(max_depth=4, min_samples_leaf=20, class_weight="balanced")` با کالیبراسیون احتمال در validation.
- **گزینه ۲ (بدون نصب پکیج اضافه — PyTorch Tabular MLP):**
  - ورودی: `d` فیچر نرمال‌شده در داخل `train fold` (`RobustScaler` یا `RankGauss` مقطعی) + بردار mask گمشده بودن.
  - لایه‌ها: `Linear(d, 64) -> LayerNorm -> SiLU -> Dropout(0.3) -> Linear(64, 32) -> LayerNorm -> SiLU -> Dropout(0.2) -> Linear(32, 1)` (حدود ۴ هزار پارامتر — کوچک و ضد بیش‌برازش).
  - تابع خطا: برای رتبه‌بندی مقطعی، `Pairwise MarginRankingLoss` یا `SmoothL1Loss (Huber)` روی هدف `y_rank`؛ برای رژیم بازار، `CrossEntropyLoss` با `label_smoothing=0.05` و وزن کلاس.
  - بهینه‌ساز: `AdamW(lr=1e-3, weight_decay=1e-2)`، `EarlyStopping` روی `Spearman IC` در پنجره validation.

---

## ۴. نگاشت دقیق فیچرهای MCP و `features/registry.go` به ورودی مدل

فقط فیچرهایی که در تاریخ `t` واقعاً در دسترس‌اند وارد بردار ویژگی شوند:

### ۴.۱ فیچرهای سطح بازار (مشترک برای مسیر A و کانتکست مسیر B)
| منبع MCP / پکیج | کلیدهای فیچر | قاعده کیفیت / محدودیت |
|---|---|---|
| `get_market_breadth` | `selling_pressure_score`, تعداد/درصد قفل صف خرید و فروش، `fixed_income`/`gold`/`leveraged`/`equity` خالص حقیقی، `flow_to_turnover_pct`، میانگین حباب `NAV` | محاسبه بر پایه `PClosing`؛ در TSETMC فیلد `I` حقیقی و `N` حقوقی است |
| `get_index_history` | فاصله از ATH اسمی (`drawdown_from_ath_pct`)، واگرایی ۲۰ و ۶۰ روزه شاخص کل و هم‌وزن (`67130298613737946`) | ATH دلاری فقط وقتی وارد شود که تاریخچه زنده `USD_FREE` موجود باشد |
| `get_macro_snapshot` | تغییر درصد و سطح `USD_FREE`, `USD_NIMA`, `free_to_nima_spread_pct`, `GOLD_OUNCE`, `COIN_EMAMI`, `BRENT_OIL`, `COPPER_LME`, `UREA_GLOBAL`, `INFLATION_CPI`, `INTERBANK_RATE` | **ممنوعیت داده مصنوعی:** هر ردیفی با `data_status == "stale"` یا `is_synthetic == true` حذف/ماسک شود؛ `manual` فقط با فلگ جداگانه (`is_manual`) پذیرفته شود |
| `assess_systemic_risk` و `list_market_events` | شمارش رویدادهای تأییدشده (`GEOPOLITICAL_STRESS`, `FISCAL_BUDGET_POLICY`, `FX_POLICY`, `INTEREST_RATE_SHIFT`, `ENERGY_RATIONING`)، `risk_score` | رویدادهای `verification == "reported"` (تأییدنشده) نباید امتیازدهی شوند |
| `limits.BandPct` | `band_pct_at_t` (`0.03` یا `0.05` برای سهام، `0.04/0.06/0.08` برای اهرمی) | برای تطبیق مدل با تغییر دامنه `2026-12-22` (۱ دی ۱۴۰۵) |

### ۴.۲ فیچرهای سطح نماد (اختصاصی مسیر B — کلیدهای واقعی `features/registry.go`)
- **روند:** `sma_20` و `sma_50` (به‌صورت نسبت بدون‌مقیاس مثل `(close - sma_20) / sma_20` و `(sma_20 - sma_50) / sma_50`)، `ema_12`, `ema_26`, `reg_slope_20`, `adx_14`, `plus_di_14`, `minus_di_14`.
- **مومنتوم:** `roc_10`, `roc_20`, `rsi_14`, `stoch_k_14_3`, `stoch_d_14_3`, `cci_20`, `williams_r_14`, `ppo_12_26`, `stoch_rsi_14`.
- **نوسان (با لحاظ سانسور صف):** `atr_14` (نرمال‌شده به `close`)، `realized_vol_20`, `bb_percent_b_20`, `bb_bandwidth_20`, `parkinson_vol_20`, `garman_klass_vol_20`, `ulcer_index_14`, `rolling_mdd_20`, **`censored_vol_60`**.
- **حجم و نقدشوندگی:** `vol_ratio_20`, `vol_zscore_20`, `turnover_ratio`, `amihud_20`, `cmf_20`, `mfi_14`, نسبت فاصله تا `rolling_vwap_20`.
- **ریزساختار بورس ایران:** `buyer_power_ratio`, `net_individual_volume` (نرمال‌شده به میانگین حجم ۲۰ روزه)، `last_to_close_spread`, `return_skewness_20`, `return_kurtosis_20`, `return_autocorr_20`, **`limit_touch_count_20`**, **`limit_lock_count_20`**.
- **حساسیت کلان نماد:** خروجی `get_asset_macro_sensitivity` (`beta_20/60`, `corr_20/60` نسبت به دلار آزاد و طلا؛ فقط روی تاریخ‌های هم‌پوشان زنده).
- **بنیادی نقطه‌درزمان (`fundamentals_features.go`):** `pe_raw`, `pb_raw`, `roe`, `roa`, `gross_margin`, `operating_margin`, `net_margin`, `debt_to_assets`, `debt_to_equity`, `interest_coverage`, `current_ratio`, `asset_turnover`, `accruals_ratio`, `cash_to_net_income`, `yoy_revenue_growth`, `yoy_net_income_growth` و `piotroski_f_score` (در صورت در دسترس بودن دو گزارش کدال متوالی).

### ۴.۳ فیچرهایی که در نسخه ۱ نباید استفاده شوند
- `orderbook_spread_eod`: در رجیستری با `ForwardOnly: true` مشخص شده و تاریخچه ندارد.
- `momentum_12_1`: نیازمند `253` کندل است؛ در شروع با تاریخچه کوتاه مقدار ندارد.
- قیمت خام مطلق (`close`, `sma_20`, `obv` خام): غیرمانا (non-stationary) است؛ همیشه تبدیل به نسبت، درصد یا `rank`/`z-score` مقطعی شود.
- هرگونه مقدار `0` جایگزین‌شده به جای `missing_or_warmup`.

---

## ۵. خطرات ویژه بازار ایران و قواعد جلوگیری از نشت داده (Data Leakage)

1. **مبنای قیمت (`PClosing`):** همه بازده‌ها و برچسب‌ها روی `PClosing` (VWAP) محاسبه شوند، نه `LastPrice`.
2. **زمان اثر اطلاعات (`Point-in-Time`):**
   - گزارش‌های کدال بر اساس تاریخ انتشار (`PublishDate`) تراز شوند، نه پایان دوره مالی.
   - داده‌های کلان منتشرشده بعد از `12:30` تهران طبق `TradingSessionEffective` فقط از روز معاملاتی بعد (`NEXT_TRADING_SESSION`) در دسترس مدل قرار گیرند.
3. **اقدامات شرکتی (افزایش سرمایه و سود تقسیمی):** در قیمت خام، بازگشایی پس از مجمع مثل سقوط `-40%` دیده می‌شود. قبل از ساخت برچسب‌ها از پکیج `internal/analysis/adjust` و `list_corporate_actions` برای تعدیل/فیلتر پرش‌های شرکتی استفاده کنید.
4. **محدودیت خرید در صف و نقدشوندگی:** در ارزیابی عملی، اگر نماد در `t+1` قفل صف خرید یا متوقف است، ورود فرضی غیرواقعی است. همین‌طور در آموزش، نمادهای فوق‌العاده کم‌حجم با یک آستانه حداقل ارزش معاملات حذف شوند تا مدل به پامپ‌های غیرقابل‌معامله عادت نکند.
5. **نشت هم‌پوشانی برچسب (Embargo):** اگر افق برچسب `h = 5` روز است، بین پایان پنجره آموزش و شروع پنجره تست حداقل **`embargo = h` روز معاملاتی** فاصله بگذارید (Purged Walk-Forward).
6. **ممنوعیت نرمال‌سازی سراسری:** محاسبه `winsorize` / `mean` / `std` / `imputer` باید فقط روی داده‌های `train fold` فیت شود؛ `test fold` فقط `transform` می‌بیند.
7. **سوگیری بقا (Survivorship Bias):** اگر فقط نمادهای فعال امروز جمع‌آوری شوند، عملکرد تاریخی بیش‌برآورد می‌شود. برای کاهش این سوگیری، تا حد امکان تاریخچه نمادهای متوقف/تعلیق‌شده را هم در آرشیو محلی نگه دارید.

---

## ۶. معماری اتصال مدل ML به `iran-market` MCP

```mermaid
flowchart LR
  subgraph Offline["خط لوله آفلاین (آموزش و اعتبارسنجی)"]
    GO["Go Exporter / Collector\n(features.Registry + TSETMC/Codal/Macro)"]
    PQ["Dataset Store\n(data/*.parquet, point-in-time)"]
    TR["Python Trainer\n(PyTorch یا Scikit-Learn)\nPurged Walk-Forward + Embargo"]
    EV["Verification & Audit\n(Spearman IC, Net Return, Fee=1.35%)"]
    AR["Versioned Artifact\n(model.joblib / .pt / .onnx\n+ manifest.json + SHA-256)"]
    GO --> PQ --> TR --> EV --> AR
  end

  subgraph Online["مسیر استنتاج زنده (Live Inference)"]
    MCP["iran-market MCP\n(27 ابزار فعلی)"]
    ML["فاز ۱: Sidecar Python MCP (iran-market-ml)\nیا فاز ۲: ONNX درون mcp-market.exe"]
    OUT["خروجی توصیفی + عدم قطعیت + پوشش فیچر\n(بدون سیگنال خرید/فروش)"]
    MCP --> ML
    AR --> ML
    ML --> OUT
  end
```

### ۶.۱ مقایسه الگوهای اتصال
| الگو | توضیح | مزیت | عیب | پیشنهاد |
|---|---|---|---|---|
| **۱. Python MCP Sidecar (`stdio`)** | یک سرور مستقل `iran-market-ml` که `model.joblib`/`.pt` را می‌خواند و فیچر را از `iran-market` می‌گیرد | راه‌اندازی سریع، سازگار با `mcp` و `torch` نصب‌شده، بدون تغییر در باینری Go | دو پروسس مستقل در تنظیمات OpenBot | **توصیه برای فاز ۱ (MVP)** |
| **۲. Export به `ONNX` درون Go** | آموزش در پایتون، ذخیره `.onnx`، اجرا درون `mcp-market.exe` با `onnxruntime` | یک باینری واحد، تأخیر میلی‌ثانیه‌ای، صفر وابستگی پایتون در کاربر نهایی | پیاده‌سازی بیشتر در Go و تست تبدیل `ONNX` | **توصیه برای فاز ۲ (تثبیت‌شده)** |
| **۳. HTTP Microservice محلی** | FastAPI روی `127.0.0.1` که Go به آن درخواست می‌زند | جداسازی کامل | پورت باز، مدیریت سرویس جداگانه در ویندوز | فقط اگر داشبورد وب/دسکتاپ چندمصرف‌کننده داشته باشید |

### ۶.۲ قرارداد آرتیفکت (`manifest.json`)
هر مدل آموزش‌دیده باید کنار فایل وزن‌ها، یک `manifest.json` مهرشده داشته باشد تا هنگام اجرا هیچ عدم تطابق فیچری (feature skew) رخ ندهد:
```json
{
  "model_id": "tse_ranker_v1",
  "task": "cross_sectional_rank",
  "framework": "sklearn_hgb",
  "horizon_days": 5,
  "feature_schema_version": "1.0",
  "features": [
    "rsi_14", "macd_hist", "mfi_14", "close_to_vwap20_pct",
    "censored_vol_60", "buyer_power_ratio", "limit_lock_count_20",
    "amihud_20", "pe_raw", "roe", "band_pct_at_t"
  ],
  "train_range": { "start": "2024-01-01", "end": "2026-10-01" },
  "embargo_days": 5,
  "cv_metrics": { "mean_spearman_ic": 0.0, "rolling_ic_pos_ratio": 0.0, "net_spread_5d_pct": 0.0 },
  "artifact_sha256": "<sha256_of_model_file>",
  "is_shadow_mode": true
}
```

### ۶.۳ ابزارهای پیشنهادی سمت MCP
- **`ml_model_status`**: نمایش `model_id`، محدوده آموزش، وضعیت `drift` (`HEALTHY`/`MONITORING`/`DRIFT_DETECTED`)، و آخرین معیارهای برون‌نمونه‌ای.
- **`ml_predict_regime`**: دریافت اسنپ‌شات زنده از `get_market_breadth`، `get_index_history`، `get_macro_snapshot` و `assess_systemic_risk` و برگرداندن احتمال رژیم‌ها + لیست فیچرهای گمشده/کهنه (`excluded_stale_features`).
- **`ml_rank_stocks`**: دریافت لیست کاندیدهای نقدشونده از `screen_stocks` (به‌علاوه فیچرهای غنی‌شده) و برگرداندن `top_n` نماد با `predicted_rank_score`، `feature_coverage`، `missing_features` و `statutory_disclaimer`. (در صورت افت `feature_coverage < 0.6` یا وجود `DRIFT_DETECTED`، هشدار صریح در خروجی درج شود.)

---

## ۷. برنامه اجرایی گام‌به‌گام (فاز ۰ تا ۶)

### فاز ۰ — انتخاب استک و ساختار پوشه
- [ ] تصمیم روی استک اولیه: استفاده مستقیم از `torch` نصب‌شده **یا** نصب `uv pip install scikit-learn scipy`.
- [ ] ایجاد مسیر مستقل `D:\GoProjects\mcp-market\ml\` شامل: `collect.py`، `dataset.py`، `train.py`، `evaluate.py`، `server_ml.py` و `artifacts/` (اضافه کردن فایل‌های حجیم `.parquet`/`.pt` به `.gitignore`).
- **معیار اتمام:** اجرای یک smoke script بدون خطا و تعریف `horizon_days = 5`.

### فاز ۱ — ساخت دیتاست نقطه‌درزمان (`Parquet`)
- [ ] ترجیحاً یک دستور ساده Go (`cmd/export-features`) بسازید تا مستقیم از `features.DefaultRegistry()`، `limits.BandPct` و `adjust` خروجی `features_daily.parquet` یا `jsonl` بسازد و نیاز به بازنویسی اندیکاتورها در پایتون نباشد (**DRY**).
- [ ] در کنار آن، اسکریپت `collect.py` می‌تواند از طریق `mcp` SDK به `D:\mcp\bin\mcp-market.exe` (`stdio`) وصل شود و داده‌های زنده روزانه را به شکل `snapshot_YYYY-MM-DD.parquet` ذخیره کند (با رعایت `rate limit` و عدم استفاده از `is_synthetic: true`).
- **معیار اتمام:** فایل `Parquet` بدون تداخل تاریخ انتشار کدال/کلان، با قیمت `PClosing` و ستون‌های `band_pct_at_t` و `is_limit_locked`.

### فاز ۲ — ساخت برچسب‌ها، خط پایه (Baseline) و Purged Split
- [ ] پیاده‌سازی تابع برچسب‌گذاری برای مسیر B (`y_rank_5d` مازاد بر هم‌وزن) و مسیر A (`y_stress_5d`).
- [ ] ساخت تابع تقسیم `purged_walk_forward_splits(dates, train_days=120, test_days=20, step_days=20, embargo_days=5)` منطبق با `internal/analysis/research/walkforward.go`.
- [ ] اندازه‌گیری دو خط پایه قبل از هر مدل ML: (۱) انتخاب تصادفی با seed ثابت، (۲) امتیازده فعلی `builtin_multifactor_descriptive`.
- **معیار اتمام:** گزارش `Baseline IC` و بازده خالص پس از کسر هزینه `DefaultFeeModel()` (`~1.35%`).

### فاز ۳ — آموزش مدل کوچک و متمرکز
- [ ] پیاده‌سازی اسکلت آموزش (یک فایل تمیز، بدون فریم‌ورک اضافه):

**نمونه مینیمال Scikit-Learn (مسیر B — پس از نصب `scikit-learn`):**
```python
from sklearn.ensemble import HistGradientBoostingRegressor
import numpy as np

# X_train: DataFrame with NaN preserved (no fake zeros); y_train: cross-sectional rank in [0, 1]
model = HistGradientBoostingRegressor(
    loss="squared_error",
    max_depth=4,
    max_leaf_nodes=15,
    learning_rate=0.05,
    min_samples_leaf=50,
    l2_regularization=2.0,
    random_state=42,
)
model.fit(X_train, y_train)
preds = model.predict(X_test)  # Relative score only; rank cross-sectionally per day
```

**نمونه مینیمال PyTorch (مسیر B — آماده اجرا با `torch` نصب‌شده):**
```python
import torch
import torch.nn as nn

class TinyRankMLP(nn.Module):
    def __init__(self, in_dim: int):
        super().__init__()
        self.net = nn.Sequential(
            nn.Linear(in_dim, 64),
            nn.LayerNorm(64),
            nn.SiLU(),
            nn.Dropout(0.30),
            nn.Linear(64, 32),
            nn.LayerNorm(32),
            nn.SiLU(),
            nn.Dropout(0.20),
            nn.Linear(32, 1),
        )

    def forward(self, x: torch.Tensor) -> torch.Tensor:
        return self.net(x).squeeze(-1)

# Use HuberLoss(delta=0.25) on y_rank or pairwise MarginRankingLoss per trading date.
# Standardize/impute inside each train fold only, and pass missingness masks as extra inputs.
```
- **معیار اتمام:** ثبت نتایج همه پنجره‌های `Walk-Forward`، ذخیره `manifest.json` و تأیید عدم وابستگی مدل به یک تک‌دوره یا تک‌نماد.

### فاز ۴ — اعتبارسنجی پیشرو و بک‌تست واقعی بورس ایران
- [ ] تزریق رتبه‌های برون‌نمونه‌ای روزانه (`OOS`) به `internal/analysis/backtest`:
  - `EnforceLimitLocks = true`
  - `EnforceSuspension = true`
  - `DefaultFeeModel()` (خرید `0.003712`، فروش `0.008800`، اسلیپیج `0.001000`)
  - فعال کردن `BlockedEntryDates` برای روزهای پرتنش (خروجی مسیر A یا `assess_systemic_risk`).
- [ ] محاسبه `Spearman Rank IC`، اختلاف دهک بالا و پایین (`LongShortSpreadPct`)، `ExcessReturnOverMarketPct` و `ExcessReturnOverRandomPct` مشابه `formulalab/drift.go`.
- **شرط عبور به فاز ۵ (دروازه کیفیت):**
  - `mean_spearman_ic > 0.02` به‌صورت پایدار در حداقل `6` پنجره متوالی `OOS`.
  - عملکرد بهتر از هم‌وزن و تصادفی **و** قابل‌رقابت با `builtin_multifactor_descriptive` پس از کسر هزینه معاملات.
  - نبود افت شدید `DegradationRatio` (`Test Sharpe / Train Sharpe`).

### فاز ۵ — اتصال به MCP (ساده و مرحله‌ای)
- [ ] **گام ۵.۱ (Sidecar):** پیاده‌سازی `server_ml.py` با `mcp` SDK (حالت `stdio`) و ثبت ۳ ابزار `ml_model_status`، `ml_predict_regime` و `ml_rank_stocks` که از `manifest.json` می‌خوانند و هش `SHA-256` فایل مدل را هنگام بالا آمدن بررسی می‌کنند.
- [ ] **گام ۵.۲ (اختیاری — یکپارچه‌سازی Go):** پس از ثبات، خروجی `ONNX` و افزودن `internal/tools/ml.go` به `mcp-market.exe` تا فقط یک باینری اجرا شود.
- [ ] هر پاسخ MCP باید فیلدهای `model_id`, `feature_coverage`, `excluded_stale_features`, `drift_status` و `statutory_disclaimer` را برگرداند.

### فاز ۶ — حالت سایه (Shadow Mode)، پایش Drift و بازآموزی
- [ ] حداقل ۲۰ تا ۴۰ جلسه معاملاتی، خروجی روزانه مدل را با ساختار `PredictionSnapshot` (مهر `SHA-256` در `formulalab/drift.go`) ذخیره کنید و ۵ یا ۱۰ جلسه بعد بازده واقعی را بسنجید (`Predict-then-Verify`).
- [ ] **قواعد هشدار و توقف:**
  - `Rolling IC` منفی در دو پنجره متوالی → `DRIFT_DETECTED` (مدل از حالت مرجع خارج و فقط هشدار می‌دهد).
  - افت پوشش فیچرهای حیاتی یا ورود نرخ `stale` → عدم صدور امتیاز و اعلام صریح دلیل.
- [ ] **زمان‌بندی بازآموزی:** ماهانه یا بلافاصله بعد از تغییرات ساختاری بزرگ (مثل تغییر دامنه نوسان `1 Dey 1405 / 2026-12-22`).

---

## ۸. مواردی که عمداً در نسخه ۱ کنار گذاشته شده‌اند (YAGNI)
- **MLflow / Weights & Biases / Docker / Kubernetes:** تا وقتی فقط ۱ تا ۲ مدل محلی روی فایل `Parquet` دارید، یک فایل `manifest.json` و `git` کافی است.
- **Transformer / LSTM / LLM Fine-Tuning:** با حجم و نویز داده روزانه بورس ایران بیش‌برازش شدید ایجاد می‌کند و نسبت به مدل جدولی سبک برتری عملی ثابت‌شده‌ای ندارد.
- **معامله‌گری یا صدور سفارش خودکار:** خارج از محدوده و قوانین پروژه (`AGENTS.md`).
- **فراخوانی زنده انبوه کدال در استنتاج:** تا کش دیسک ۲ دوره گزارش مالی اضافه نشده، `piotroski_f_score` باید با فلگ `missing` مدیریت شود نه با صفرسازی یا فشار به ریت‌لیمیت کدال.
