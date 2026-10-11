# مستند ابزارهای بازار TSETMC در سرور IranMarketMCP

**نسخه قرارداد:** ۱.۰.۰ (`schema_version: "1.0.0"`)  
**محیط اجرا:** سازگار با MCP رسمی، LM Studio و مدل‌های زبانی مانند Qwen 3 8B  

---

## ۱. فهرست ابزارهای TSETMC

سرور مجموعاً ۷ ابزار تخصصی بازار سرمایه ایران (TSETMC) را بر بستر پوشش استاندارد قرارداد خروجی ارائه می‌دهد:

| نام ابزار | کارکرد اصلی | پارامترهای ورودی | وضعیت داده |
| :--- | :--- | :--- | :--- |
| `search_symbols` | جست‌وجوی ابزارها و نمادها با تفکیک نماد و نام شرکت | `query` (string, اجباری) | زنده / کش |
| `get_market_overview` | شاخص کل، شاخص هم‌وزن و مشخصات وضعیت بازار بورس/فرابورس | `market_id` (integer, اختیاری: 1 یا 2) | زنده / کش |
| `get_symbol_info` | شناسنامه نماد، تفکیک هویت از قیمت، حجم مبنا و سهام کل | `symbol_or_inscode` (string, اجباری) | زنده / کش |
| `get_symbol_price` | قیمت پایانی، آخرین معامله، حجم، ارزش معاملات و هشدار قیمت تعدیل‌نشده | `symbol_or_inscode` (string, اجباری) | زنده / کش |
| `get_symbol_order_book` | عمق ۵ تایی مظنه‌های خرید و فروش با تفکیک Bids و Asks | `symbol_or_inscode` (string, اجباری) | زنده / کش |
| `get_symbol_client_type` | آمار خریداران و فروشندگان حقیقی و حقوقی و سرانه معاملات | `symbol_or_inscode` (string, اجباری) | زنده / کش |
| `get_symbol_history` | سابقه معاملات روزانه با تاریخ شمسی/میلادی و مرتب‌سازی نزولی | `symbol_or_inscode` (اجباری), `limit` (اختیاری: ۱ تا ۱۰۰) | زنده / کش |

---

## ۲. قرارداد اختصاصی و نمونه‌های واقعی ابزارها

### ۲.۱. `search_symbols`
- **ورودی:**
  ```json
  {
    "query": "فولاد"
  }
  ```
- **خروجی نمونه واقعی:**
  ```json
  {
    "schema_version": "1.0.0",
    "status": "success",
    "data": {
      "query": "فولاد",
      "total_found": 1,
      "results": [
        {
          "ins_code": "46348559193224090",
          "symbol": "فولاد",
          "symbol_original": "فولاد",
          "company_name": "فولاد مبارکه اصفهان",
          "market_flow": "بازار بورس",
          "market_board": "بازار اول (تابلوی اصلی) بورس",
          "isin": "IRO1FOLD0001",
          "is_active": true
        }
      ]
    },
    "meta": {
      "source": "tsetmc.com",
      "fetched_at": "2026-10-11T13:48:27Z",
      "timezone": "Asia/Tehran",
      "calendar": "gregorian",
      "is_cached": false,
      "cache_age_seconds": 0.0,
      "units": {
        "ins_code": "string_numeric_id"
      }
    },
    "warnings": [],
    "error": null
  }
  ```

---

### ۲.۲. `get_market_overview`
- **ورودی:**
  ```json
  {
    "market_id": 1
  }
  ```
- **خروجی نمونه واقعی:**
  ```json
  {
    "schema_version": "1.0.0",
    "status": "success",
    "data": {
      "market_id": 1,
      "market_name": "Tehran Stock Exchange (بورس تهران)",
      "session_state": "CLOSED",
      "overall_index": 2154210.4,
      "overall_index_change": 14205.1,
      "overall_index_change_percent": 0.66,
      "equal_weighted_index": 712340.8,
      "equal_weighted_index_change": 3210.5,
      "coverage_description": "Selected macro indices published by Tehran Stock Exchange",
      "indices": [
        {
          "ins_code": "32097828799138957",
          "name": "شاخص کل",
          "value": 2154210.4,
          "change": 14205.1,
          "change_percent": 0.66,
          "as_of": "12:30:00"
        }
      ]
    },
    "meta": {
      "source": "tsetmc.com",
      "fetched_at": "2026-10-11T13:48:27Z",
      "trading_date": "2026-10-11",
      "timezone": "Asia/Tehran",
      "calendar": "gregorian",
      "is_cached": false,
      "cache_age_seconds": 0.0,
      "units": {
        "index_value": "points",
        "change": "points",
        "change_percent": "percentage"
      }
    },
    "warnings": [],
    "error": null
  }
  ```

---

### ۲.۳. `get_symbol_info`
- **ورودی:**
  ```json
  {
    "symbol_or_inscode": "کگل"
  }
  ```
- **خروجی نمونه واقعی:**
  ```json
  {
    "schema_version": "1.0.0",
    "status": "success",
    "data": {
      "identity": {
        "ins_code": "35700344742885862",
        "symbol": "کگل",
        "company_name": "معدنی و صنعتی گل گهر",
        "english_name": "GolGohar Mining and Industrial Co.",
        "isin": "IRO1GOLG0001",
        "sector_code": "13",
        "sector_name": "استخراج کانه‌های فلزی",
        "market_flow": "بورس اوراق بهادار تهران",
        "market_board": "بازار اول (تابلوی اصلی) بورس"
      },
      "market_parameters": {
        "base_volume": 1,
        "total_shares": 430000000000.0,
        "permitted_min_price": 3240.0,
        "permitted_max_price": 3420.0
      },
      "fundamental_indicators": {
        "eps": 420.0,
        "eps_raw": "420",
        "sector_pe": 7.45,
        "psr": 2.12
      },
      "price_limits_history": {
        "week_min_price": 3150.0,
        "week_max_price": 3450.0,
        "year_min_price": 2800.0,
        "year_max_price": 4200.0
      }
    },
    "meta": {
      "source": "tsetmc.com",
      "fetched_at": "2026-10-11T13:48:27Z",
      "timezone": "Asia/Tehran",
      "calendar": "gregorian",
      "is_cached": false,
      "cache_age_seconds": 0.0,
      "units": {
        "price": "IRR",
        "base_volume": "shares",
        "shares_count": "shares"
      }
    },
    "warnings": [],
    "error": null
  }
  ```

---

### ۲.۴. `get_symbol_price`
- **ورودی:**
  ```json
  {
    "symbol_or_inscode": "فولاد"
  }
  ```
- **خروجی نمونه واقعی:**
  ```json
  {
    "schema_version": "1.0.0",
    "status": "success",
    "data": {
      "ins_code": "46348559193224090",
      "symbol": "فولاد",
      "is_adjusted": false,
      "closing_price": 4180.0,
      "last_trade_price": 4220.0,
      "yesterday_price": 4100.0,
      "first_price": 4220.0,
      "price_change": 120.0,
      "price_change_percent": 2.93,
      "closing_price_change": 80.0,
      "closing_price_change_percent": 1.95,
      "day_min_price": 4000.0,
      "day_max_price": 4220.0,
      "trade_volume": 8380424275,
      "trade_value": 35038504504210.0,
      "trade_count": 79969,
      "symbol_state": "مجاز",
      "symbol_state_code": "A",
      "is_halted": false,
      "last_trade_time": "16:46:57"
    },
    "meta": {
      "source": "tsetmc.com",
      "fetched_at": "2026-10-11T13:48:27Z",
      "as_of": "16:46:57",
      "trading_date": "2026-10-11",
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
        "message": "Price values are raw and unadjusted for corporate actions or capital increases (بدون تعدیل)",
        "severity": "info"
      }
    ],
    "error": null
  }
  ```

---

### ۲.۵. `get_symbol_order_book`
- **ورودی:**
  ```json
  {
    "symbol_or_inscode": "35700344742885862"
  }
  ```
- **خروجی نمونه واقعی:**
  ```json
  {
    "schema_version": "1.0.0",
    "status": "success",
    "data": {
      "ins_code": "35700344742885862",
      "symbol": "کگل",
      "depth": 5,
      "has_orders": true,
      "bids": [
        {
          "level": 1,
          "order_count": 142,
          "volume": 12500000,
          "price": 3240.0
        }
      ],
      "asks": [
        {
          "level": 1,
          "order_count": 89,
          "volume": 8400000,
          "price": 3280.0
        }
      ]
    },
    "meta": {
      "source": "tsetmc.com",
      "fetched_at": "2026-10-11T13:48:27Z",
      "timezone": "Asia/Tehran",
      "calendar": "gregorian",
      "is_cached": false,
      "cache_age_seconds": 0.0,
      "units": {
        "price": "IRR",
        "volume": "shares",
        "count": "orders"
      }
    },
    "warnings": [],
    "error": null
  }
  ```

---

### ۲.۶. `get_symbol_client_type`
- **ورودی:**
  ```json
  {
    "symbol_or_inscode": "35700344742885862"
  }
  ```
- **خروجی نمونه واقعی:**
  ```json
  {
    "schema_version": "1.0.0",
    "status": "success",
    "data": {
      "ins_code": "35700344742885862",
      "symbol": "کگل",
      "individual": {
        "buy_volume": 587935669.0,
        "sell_volume": 767266590.0,
        "buy_count": 2695,
        "sell_count": 1866,
        "net_volume": -179330921.0,
        "per_capita_buy": 218157.9,
        "per_capita_sell": 411182.5
      },
      "institutional": {
        "buy_volume": 501665123.0,
        "sell_volume": 322334202.0,
        "buy_count": 25,
        "sell_count": 21,
        "net_volume": 179330921.0,
        "per_capita_buy": 20066604.9,
        "per_capita_sell": 15349247.7
      },
      "ownership_flow": {
        "individual_ownership_change_shares": -179330921.0,
        "flow_direction": "INDIVIDUAL_TO_INSTITUTIONAL"
      },
      "buyer_power_ratio": 0.53
    },
    "meta": {
      "source": "tsetmc.com",
      "fetched_at": "2026-10-11T13:48:27Z",
      "timezone": "Asia/Tehran",
      "calendar": "gregorian",
      "is_cached": false,
      "cache_age_seconds": 0.0,
      "units": {
        "volume": "shares",
        "count": "persons_or_institutions",
        "value": "IRR"
      }
    },
    "warnings": [],
    "error": null
  }
  ```

---

### ۲.۷. `get_symbol_history`
- **ورودی:**
  ```json
  {
    "symbol_or_inscode": "فولاد",
    "limit": 2
  }
  ```
- **خروجی نمونه واقعی:**
  ```json
  {
    "schema_version": "1.0.0",
    "status": "success",
    "data": {
      "ins_code": "46348559193224090",
      "symbol": "فولاد",
      "is_adjusted": false,
      "sort_order": "descending_by_date",
      "requested_limit": 2,
      "returned_records": 2,
      "records": [
        {
          "date_gregorian": "2026-10-11",
          "date_shamsi": "1405/07/19",
          "closing_price": 4180.0,
          "last_trade_price": 4220.0,
          "yesterday_price": 4100.0,
          "day_min_price": 4000.0,
          "day_max_price": 4220.0,
          "trade_volume": 8380424275,
          "trade_value": 35038504504210.0,
          "trade_count": 79969
        },
        {
          "date_gregorian": "2026-10-10",
          "date_shamsi": "1405/07/18",
          "closing_price": 4100.0,
          "last_trade_price": 4120.0,
          "yesterday_price": 4050.0,
          "day_min_price": 4050.0,
          "day_max_price": 4150.0,
          "trade_volume": 5210000000,
          "trade_value": 21361000000000.0,
          "trade_count": 52100
        }
      ]
    },
    "meta": {
      "source": "tsetmc.com",
      "fetched_at": "2026-10-11T13:48:27Z",
      "trading_date": "2026-10-11",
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
        "message": "Historical price values are raw and unadjusted for capital increases or dividends (بدون تعدیل)",
        "severity": "info"
      }
    ],
    "error": null
  }
  ```
