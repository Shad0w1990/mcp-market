package tsetmc

// RawIndexB1Item represents an item in GetIndexB1LastAll/SelectedIndexes response.
type RawIndexB1Item struct {
	InsCode     string  `json:"insCode"`
	LVal30      string  `json:"lVal30"`        // Name of index (e.g. شاخص کل / شاخص کل هم وزن)
	XDrNivJIdx0 float64 `json:"xDrNivJIdx004"` // Current index value
	IndexChange float64 `json:"indexChange"`   // Change amount
	XVarIdxJRfV float64 `json:"xVarIdxJRfV"`   // Change percentage
	HEven       int     `json:"hEven"`         // Time HHMMSS
}

// RawIndexB1Response represents GetIndexB1LastAll/SelectedIndexes JSON.
type RawIndexB1Response struct {
	IndexB1 []RawIndexB1Item `json:"indexB1"`
}

// RawInstrumentSearchItem represents an item in GetInstrumentSearch response.
type RawInstrumentSearchItem struct {
	InsCode        string  `json:"insCode"`
	LVal18AFC      string  `json:"lVal18AFC"` // Symbol (e.g. كگل / فولاد)
	LVal30         string  `json:"lVal30"`    // Full Company Name
	CIsin          *string `json:"cIsin"`
	InstrumentID   *string `json:"instrumentID"`
	Flow           int     `json:"flow"`
	FlowTitle      string  `json:"flowTitle"`
	CgrValCotTitle string  `json:"cgrValCotTitle"` // Market board
	BaseVol        int64   `json:"baseVol"`
	ZTitad         float64 `json:"zTitad"`
}

// RawInstrumentSearchResponse represents GetInstrumentSearch JSON.
type RawInstrumentSearchResponse struct {
	InstrumentSearch []RawInstrumentSearchItem `json:"instrumentSearch"`
}

// RawInstrumentInfoResponse represents GetInstrumentInfo JSON.
type RawInstrumentInfoResponse struct {
	InstrumentInfo struct {
		InsCode        string  `json:"insCode"`
		LVal18AFC      string  `json:"lVal18AFC"` // Symbol
		LVal30         string  `json:"lVal30"`    // Company Name
		LVal18         string  `json:"lVal18"`    // English name
		InstrumentID   string  `json:"instrumentID"`
		CIsin          string  `json:"cIsin"`
		BaseVol        int64   `json:"baseVol"`
		ZTitad         float64 `json:"zTitad"`
		FlowTitle      string  `json:"flowTitle"`
		CgrValCotTitle string  `json:"cgrValCotTitle"`
		Sector         *struct {
			CSecVal string `json:"cSecVal"`
			LSecVal string `json:"lSecVal"`
		} `json:"sector"`
		StaticThreshold *struct {
			PsGelStaMin float64 `json:"psGelStaMin"`
			PsGelStaMax float64 `json:"psGelStaMax"`
		} `json:"staticThreshold"`
		EPS *struct {
			EstimatedEPS any      `json:"estimatedEPS"`
			SectorPE     *float64 `json:"sectorPE"`
			PSR          *float64 `json:"psr"`
		} `json:"eps"`
		MinWeek float64 `json:"minWeek"`
		MaxWeek float64 `json:"maxWeek"`
		MinYear float64 `json:"minYear"`
		MaxYear float64 `json:"maxYear"`
	} `json:"instrumentInfo"`
}

// RawClosingPriceInfoResponse represents GetClosingPriceInfo JSON.
type RawClosingPriceInfoResponse struct {
	ClosingPriceInfo struct {
		InsCode         string  `json:"insCode"`
		PClosing        float64 `json:"pClosing"`       // Closing price
		PDrCotVal       float64 `json:"pDrCotVal"`      // Last trade price
		PriceYesterday  float64 `json:"priceYesterday"` // Yesterday price
		PriceFirst      float64 `json:"priceFirst"`     // First price
		PriceMin        float64 `json:"priceMin"`       // Min price of day
		PriceMax        float64 `json:"priceMax"`       // Max price of day
		QTotTran5J      float64 `json:"qTotTran5J"`     // Trade volume
		QTotCap         float64 `json:"qTotCap"`        // Trade value
		ZTotTran        float64 `json:"zTotTran"`       // Trade count
		DEven           int     `json:"dEven"`          // Date YYYYMMDD
		HEven           int     `json:"hEven"`          // Time HHMMSS
		PriceChange     float64 `json:"priceChange"`
		InstrumentState *struct {
			CEtaval      string `json:"cEtaval"`
			CEtavalTitle string `json:"cEtavalTitle"` // e.g. "مجاز", "ممنوع-متوقف"
		} `json:"instrumentState"`
	} `json:"closingPriceInfo"`
}

// RawBestLimitsItem represents an orderbook depth row.
type RawBestLimitsItem struct {
	Number    int     `json:"number"`
	QTitMeDem int64   `json:"qTitMeDem"` // Demand / Buy volume
	ZOrdMeDem int64   `json:"zOrdMeDem"` // Demand / Buy order count
	PMeDem    float64 `json:"pMeDem"`    // Demand / Buy price
	PMeOf     float64 `json:"pMeOf"`     // Offer / Sell price
	QTitMeOf  int64   `json:"qTitMeOf"`  // Offer / Sell volume
	ZOrdMeOf  int64   `json:"zOrdMeOf"`  // Offer / Sell order count
}

// RawBestLimitsResponse represents GetBestLimits JSON.
type RawBestLimitsResponse struct {
	BestLimits []RawBestLimitsItem `json:"bestLimits"`
}

// RawClientTypeResponse represents GetClientType/{insCode}/1/0 JSON.
type RawClientTypeResponse struct {
	ClientType struct {
		BuyIVolume  float64 `json:"buy_I_Volume"`  // Individual buy volume
		BuyNVolume  float64 `json:"buy_N_Volume"`  // Institutional buy volume
		BuyCountI   int64   `json:"buy_CountI"`    // Individual buy trades count
		BuyCountN   int64   `json:"buy_CountN"`    // Institutional buy trades count
		SellIVolume float64 `json:"sell_I_Volume"` // Individual sell volume
		SellNVolume float64 `json:"sell_N_Volume"` // Institutional sell volume
		SellCountI  int64   `json:"sell_CountI"`   // Individual sell trades count
		SellCountN  int64   `json:"sell_CountN"`   // Institutional sell trades count
	} `json:"clientType"`
}

// RawDailyHistoryItem represents an entry in GetClosingPriceDailyList JSON.
type RawDailyHistoryItem struct {
	InsCode        string  `json:"insCode"`
	DEven          int     `json:"dEven"`          // Date YYYYMMDD
	PClosing       float64 `json:"pClosing"`       // Closing price
	PDrCotVal      float64 `json:"pDrCotVal"`      // Last trade price
	PriceFirst     float64 `json:"priceFirst"`     // First price
	PriceYesterday float64 `json:"priceYesterday"` // Yesterday price
	PriceMin       float64 `json:"priceMin"`       // Min price
	PriceMax       float64 `json:"priceMax"`       // Max price
	QTotTran5J     float64 `json:"qTotTran5J"`     // Trade volume
	QTotCap        float64 `json:"qTotCap"`        // Trade value
	ZTotTran       float64 `json:"zTotTran"`       // Trade count
}

// RawDailyHistoryResponse represents GetClosingPriceDailyList JSON.
// Supports both "closingPriceDaily" (real TSETMC API key) and "closingPriceDailyList" (fixture key).
type RawDailyHistoryResponse struct {
	ClosingPriceDailyList []RawDailyHistoryItem `json:"closingPriceDailyList"`
	ClosingPriceDaily     []RawDailyHistoryItem `json:"closingPriceDaily"`
}
