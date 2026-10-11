package tsetmc

// FixtureMarketOverviewJSON provides sample JSON for GetIndexB1LastAll/SelectedIndexes/1.
const FixtureMarketOverviewJSON = `{
  "indexB1": [
    {
      "insCode": "32097828799138957",
      "lVal30": "شاخص کل",
      "xDrNivJIdx004": 2165219.0,
      "indexChange": -7305.23,
      "xVarIdxJRfV": -0.3363,
      "hEven": 123000
    },
    {
      "insCode": "67130298613737946",
      "lVal30": "شاخص کل (هم وزن)",
      "xDrNivJIdx004": 725400.1,
      "indexChange": -1520.4,
      "xVarIdxJRfV": -0.2091,
      "hEven": 123000
    },
    {
      "insCode": "49579049405614711",
      "lVal30": "شاخص آزاد شناور",
      "xDrNivJIdx004": 2750300.5,
      "indexChange": -9100.0,
      "xVarIdxJRfV": -0.33,
      "hEven": 123000
    }
  ]
}`

// FixtureInstrumentSearchJSON provides sample JSON for GetInstrumentSearch.
const FixtureInstrumentSearchJSON = `{
  "instrumentSearch": [
    {
      "insCode": "35700344742885862",
      "lVal18AFC": "كگل",
      "lVal30": "معدني و صنعتي گل گهر",
      "flow": 1,
      "flowTitle": "بازار بورس",
      "cgrValCotTitle": "بازار اول (تابلوی اصلی) بورس",
      "cIsin": "IRO1GOLG0005",
      "instrumentID": "IRO1GOLG0001",
      "baseVol": 1,
      "zTitad": 655000000000.0
    },
    {
      "insCode": "46348559193224090",
      "lVal18AFC": "فولاد",
      "lVal30": "فولاد مبارکه اصفهان",
      "flow": 1,
      "flowTitle": "بازار بورس",
      "cgrValCotTitle": "بازار اول (تابلوی اصلی) بورس",
      "cIsin": "IRO1FOLD0001",
      "instrumentID": "IRO1FOLD0001",
      "baseVol": 1,
      "zTitad": 1080000000000.0
    }
  ]
}`

// FixtureInstrumentInfoJSON provides sample JSON for GetInstrumentInfo.
const FixtureInstrumentInfoJSON = `{
  "instrumentInfo": {
    "insCode": "35700344742885862",
    "lVal18AFC": "كگل",
    "lVal30": "معدني و صنعتي گل گهر",
    "lVal18": "Gol-E-Gohar.",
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
      "psr": 2055.4
    },
    "minWeek": 3100.0,
    "maxWeek": 3330.0,
    "minYear": 1862.0,
    "maxYear": 3330.0
  }
}`

// FixtureClosingPriceInfoJSON provides sample JSON for GetClosingPriceInfo.
const FixtureClosingPriceInfoJSON = `{
  "closingPriceInfo": {
    "insCode": "35700344742885862",
    "pClosing": 3300.0,
    "pDrCotVal": 3240.0,
    "priceYesterday": 3330.0,
    "priceFirst": 3400.0,
    "priceMin": 3240.0,
    "priceMax": 3400.0,
    "qTotTran5J": 1089600792.0,
    "qTotCap": 3592995441120.0,
    "zTotTran": 12771.0,
    "dEven": 20261011,
    "hEven": 123000,
    "priceChange": -30.0,
    "instrumentState": {
      "cEtaval": "A ",
      "cEtavalTitle": "مجاز"
    }
  }
}`

// FixtureBestLimitsJSON provides sample JSON for GetBestLimits.
const FixtureBestLimitsJSON = `{
  "bestLimits": [
    {
      "number": 1,
      "qTitMeDem": 81556,
      "zOrdMeDem": 1,
      "pMeDem": 3240.0,
      "pMeOf": 3280.0,
      "zOrdMeOf": 1,
      "qTitMeOf": 10000
    },
    {
      "number": 2,
      "qTitMeDem": 2500,
      "zOrdMeDem": 1,
      "pMeDem": 3230.0,
      "pMeOf": 3290.0,
      "zOrdMeOf": 9,
      "qTitMeOf": 1236603
    }
  ]
}`

// FixtureClientTypeJSON provides sample JSON for GetClientType.
const FixtureClientTypeJSON = `{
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
}`

// FixtureDailyHistoryJSON provides sample JSON for GetClosingPriceDailyList.
const FixtureDailyHistoryJSON = `{
  "closingPriceDailyList": [
    {
      "insCode": "35700344742885862",
      "dEven": 20261011,
      "pClosing": 3300.0,
      "pDrCotVal": 3240.0,
      "priceFirst": 3400.0,
      "priceYesterday": 3330.0,
      "priceMin": 3240.0,
      "priceMax": 3400.0,
      "qTotTran5J": 1089600792.0,
      "qTotCap": 3592995441120.0,
      "zTotTran": 12771.0
    },
    {
      "insCode": "35700344742885862",
      "dEven": 20261010,
      "pClosing": 3330.0,
      "pDrCotVal": 3320.0,
      "priceFirst": 3300.0,
      "priceYesterday": 3310.0,
      "priceMin": 3290.0,
      "priceMax": 3340.0,
      "qTotTran5J": 950000000.0,
      "qTotCap": 3150000000000.0,
      "zTotTran": 11200.0
    }
  ]
}`
