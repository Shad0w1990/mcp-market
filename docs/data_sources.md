# مستند جامع منابع داده: IranMarketMCP
**تاریخ تدوین:** اکتبر ۲۰۲۶ (مهر ۱۴۰۵)  
**نسخه:** ۱.۰.۰  
**نقش:** Senior Software Architect & Data Engineer

---

## ۱. نقشه کلان شناسه‌ها و تفکیک نمادها (Identity Resolution)

در سیستم‌های معاملاتی ایران، سه کلید شناسایی اصلی برای هر سهم وجود دارد:

```
[ نماد فارسی (Ticker) ]  <--->  [ InsCode (TSETMC ID) ]  <--->  [ کد ISIN (12 کاراکتری) ]
      مثال: فولاد                  35700344742885862               IRO1FOLD0001
```

- **InsCode:** شناسه عددی ۱۶ الی ۱۸ رقمی TSETMC که اندپوینت‌های CDN منحصراً با آن کار می‌کنند.
- **ISIN:** استاندارد بین‌المللی که سامانه پس از معاملات و هسته معاملاتی از آن استفاده می‌کند.
- **نماد معاملاتی (Symbol):** نام فارسی مخفف شرکت که کاربر در پرامپت هوش مصنوعی وارد می‌کند.
- **سیاست معماری:** سیستم در زمان شروع (Bootstrap)، جدول تطبیق سریع (Symbol Map) را کش کرده تا ورودی‌های کاربر (مانند "فولاد" یا "كگل") را بدون هزینه شبکه به `InsCode` معادل نگاشت کند.

---

## ۲. کاتالوگ اندپوینت‌های TSETMC (CDN REST API)

تمام درخواست‌ها ملزم به ارسال هدر زیر هستند:
```http
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36
Accept: application/json, text/plain, */*
```

---

### ۲.۱. خلاصه وضعیت کلی بازار (Market Overview)
- **URL:** `https://cdn.tsetmc.com/api/Market/GetMarketOverview/{marketId}`
- **پارامترها:** `marketId`: ۱ (بورس)، ۲ (فرابورس).
- **فیلدهای کلیدی پاسخ:**
  - `marketOverview.indexLastValue`: شاخص کل
  - `marketOverview.indexChange`: میزان تغییر شاخص
  - `marketOverview.marketValue`: ارزش کل بازار
  - `marketOverview.marketTradeCapital`: ارزش معاملات خرد و کل
  - `marketOverview.marketTradeCount`: تعداد کل معاملات

---

### ۲.۲. اطلاعات هویتی و پایه‌ای نماد (Instrument Info)
- **URL:** `https://cdn.tsetmc.com/api/Instrument/GetInstrumentInfo/{insCode}`
- **متد:** `GET`
- **نمونه ساختار واقعی استخراج‌شده:**
```json
{
  "instrumentInfo": {
    "insCode": "35700344742885862",
    "lVal18AFC": "كگل",
    "lVal30": "معدني و صنعتي گل گهر",
    "instrumentID": "IRO1GOLG0001",
    "cIsin": "IRO1GOLG0005",
    "baseVol": 1,
    "zTitad": 655000000000.0,
    "flowTitle": "بازار بورس",
    "cgrValCotTitle": "بازار اول (تابلوی اصلی) بورس",
    "sector": {
      "cSecVal": "13 ",
      "lSecVal": "استخراج کانه هاي فلزي"
    },
    "staticThreshold": {
      "psGelStaMin": 3240.0,
      "psGelStaMax": 3420.0
    },
    "eps": {
      "estimatedEPS": "238",
      "sectorPE": 17.1,
      "psr": 2055.4167
    }
  }
}
```

---

### ۲.۳. اطلاعات آخرین قیمت و وضعیت تابلو (Closing Price Info)
- **URL:** `https://cdn.tsetmc.com/api/ClosingPrice/GetClosingPriceInfo/{insCode}`
- **متد:** `GET`
- **نمونه ساختار واقعی استخراج‌شده:**
```json
{
  "closingPriceInfo": {
    "pClosing": 3300.0,
    "pDrCotVal": 3240.0,
    "priceYesterday": 3330.0,
    "priceFirst": 3400.0,
    "priceMin": 3240.0,
    "priceMax": 3400.0,
    "qTotTran5J": 1089600792.0,
    "qTotCap": 3592995441120.0,
    "zTotTran": 12771.0,
    "instrumentState": {
      "cEtaval": "A ",
      "cEtavalTitle": "مجاز"
    }
  }
}
```
- **شرح فیلدهای کلیدی:**
  - `pClosing`: قیمت پایانی (مبنای محاسبه دامنه نوسان فردا).
  - `pDrCotVal`: قیمت آخرین معامله.
  - `priceYesterday`: قیمت روز قبل.
  - `qTotTran5J`: حجم کل معاملات روز.
  - `qTotCap`: ارزش ریالی معاملات روز.
  - `instrumentState.cEtavalTitle`: وضعیت نماد (`مجاز`، `ممنوع-متوقف`، `ممنوع`).

---

### ۲.۴. عمق بازار و مظنه‌های خرید و فروش (Best Limits / Order Book)
- **URL:** `https://cdn.tsetmc.com/api/BestLimits/{insCode}`
- **متد:** `GET`
- **نمونه ساختار واقعی استخراج‌شده (عمق ۵ تایی):**
```json
{
  "bestLimits": [
    {
      "number": 1,
      "zOrdMeDem": 1,
      "qTitMeDem": 81556,
      "pMeDem": 3240.0,
      "pMeOf": 3280.0,
      "qTitMeOf": 10000,
      "zOrdMeOf": 1
    }
  ]
}
```
- **شرح فیلدها:**
  - `number`: ردیف مظنه (۱ تا ۵).
  - `zOrdMeDem`: تعداد خریداران در ردیف.
  - `qTitMeDem`: حجم سفارش خرید.
  - `pMeDem`: قیمت سفارش خرید.
  - `pMeOf`: قیمت سفارش فروش.
  - `qTitMeOf`: حجم سفارش فروش.
  - `zOrdMeOf`: تعداد فروشندگان در ردیف.

---

### ۲.۵. رفتار سهامداران حقیقی و حقوقی (Client Type)
- **URL تک نماد:** `https://cdn.tsetmc.com/api/ClientType/GetClientType/{insCode}/1/0`
- **URL کل بازار:** `https://cdn.tsetmc.com/api/ClientType/GetClientTypeAll`
- **نمونه ساختار واقعی استخراج‌شده:**
```json
{
  "clientType": {
    "buy_I_Volume": 587935669.0,
    "buy_N_Volume": 501665123.0,
    "buy_CountI": 2695,
    "buy_CountN": 25,
    "sell_I_Volume": 767266590.0,
    "sell_N_Volume": 322334202.0,
    "sell_CountI": 1866,
    "sell_CountN": 21
  }
}
```
- **شرح فیلدها:**
  - `I` مخفف Individual (سهامدار حقیقی).
  - `N` مخفف Non-individual / Legal (سهامدار حقوقی).
  - `Volume`: حجم سهام معامله‌شده.
  - `Count`: تعداد افراد معامله‌گر.

---

### ۲.۶. تاریخچه قیمت‌های روزانه (Daily Historical Prices)
- **URL:** `https://cdn.tsetmc.com/api/ClosingPrice/GetClosingPriceDailyList/{insCode}/{count}`
- **پارامترها:** `count`: تعداد روزهای گذشته (مثلاً ۳۰، ۶۰، ۱۰۰، ۳۰۰).
- **خروجی:** آرایه‌ای از رکوردهای روزانه شامل تاریخ (`dEven` با فرمت YYYYMMDD)، قیمت پایانی، آخرین، حجم و ارزش.

---

## ۳. کاتالوگ اندپوینت‌های سامانه کدال (Codal Portal)

---

### ۳.۱. جستجوی اطلاعیه‌ها و گزارش‌های مالی (Search API v2)
- **URL:** `https://search.codal.ir/api/search/v2/q`
- **متد:** `GET`
- **پارامترهای Query String:**
  - `search=true`: فعال‌سازی موتور جستجو.
  - `Symbol`: نماد سهم (مثال: `فولاد`).
  - `LetterType`: نوع اطلاعیه (-۱ برای همه، یا کدهای تخصصی).
  - `Audited`: آیا حسابرسی‌شده باشد؟
  - `NotAudited`: آیا حسابرسی‌نشده باشد؟
  - `PageNumber`: شماره صفحه برای Pagination.
- **نمونه ساختار واقعی استخراج‌شده:**
```json
{
  "Total": 1471,
  "Page": 74,
  "IsAttacker": false,
  "Letters": [
    {
      "TracingNo": 1605314,
      "Symbol": "فولاد",
      "CompanyName": "فولاد مبارکه اصفهان",
      "Title": "گزارش فعالیت ماهانه دوره ۱ ماهه منتهی به  ۱۴۰۵/۰۶/۳۱",
      "LetterCode": "ن-۳۰",
      "PublishDateTime": "۱۴۰۵/۰۷/۰۷ ۱۸:۵۵:۳۴",
      "HasHtml": true,
      "HasExcel": true,
      "HasPdf": true,
      "Url": "/Reports/Decision.aspx?LetterSerial=yDB53PvV4XTHKOOOObOOOckOo9tw%3d%3d&rt=0&let=58&ct=0&ft=-1",
      "PdfUrl": "DownloadFile.aspx?hs=yDB53PvV4XTHKOOOObOOOckOo9tw%3d%3d&ft=1005&let=58",
      "ExcelUrl": "https://excel.codal.ir/service/Excel/GetAll/yDB53PvV4XTHKOOOObOOOckOo9tw%3d%3d/0"
    }
  ]
}
```

---

## ۴. استراتژی واکشی و بهینه‌سازی بار شبکه (Network Polling Policies)

1. **ساعات رسمی بازار (۰۸:۴۵ تا ۱۲:۳۰ روزهای شنبه تا چهارشنبه):**
   - اطلاعات قیمت (`ClosingPriceInfo`) و مظنه‌ها (`BestLimits`): با کش حافظه کوتاه (TTL: ۱۰ الی ۳۰ ثانیه).
   - حجم حقیقی/حقوقی: واکشی از اندپوینت تجمیعی `GetClientTypeAll` هر ۲ تا ۳ دقیقه یک‌بار به جای کوئری روی تک‌تک سهم‌ها.
2. **ساعات غیرمعاملاتی (عصر و شب و روزهای پنج‌شنبه و جمعه):**
   - اطلاعات ثابت نمادها و قیمت‌های پایانی روز در کش محلی (TTL: ۶ ساعت) ذخیره می‌شوند؛ هیچ کوئری تکراری به TSETMC ارسال نمی‌شود.
3. **اطلاعیه‌های کدال:**
   - واکشی بر اساس درخواست صریح مدل (On-Demand) همراه با کش ۱۵ دقیقه‌ای برای هر نماد.
