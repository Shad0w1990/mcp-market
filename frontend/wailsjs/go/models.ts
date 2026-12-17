export namespace backtest {
	
	export class FeeModel {
	    buy_fee_rate: number;
	    sell_fee_rate: number;
	    slippage_rate: number;
	    daily_price_limit_pct: number;
	
	    static createFrom(source: any = {}) {
	        return new FeeModel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.buy_fee_rate = source["buy_fee_rate"];
	        this.sell_fee_rate = source["sell_fee_rate"];
	        this.slippage_rate = source["slippage_rate"];
	        this.daily_price_limit_pct = source["daily_price_limit_pct"];
	    }
	}
	export class BacktestRequest {
	    strategy_id: string;
	    initial_capital: number;
	    start_date?: string;
	    end_date?: string;
	    symbols?: string[];
	    fee_model: FeeModel;
	    max_positions: number;
	    allocation_pct: number;
	    enforce_limit_locks: boolean;
	    enforce_suspension: boolean;
	    parameters?: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new BacktestRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.strategy_id = source["strategy_id"];
	        this.initial_capital = source["initial_capital"];
	        this.start_date = source["start_date"];
	        this.end_date = source["end_date"];
	        this.symbols = source["symbols"];
	        this.fee_model = this.convertValues(source["fee_model"], FeeModel);
	        this.max_positions = source["max_positions"];
	        this.allocation_pct = source["allocation_pct"];
	        this.enforce_limit_locks = source["enforce_limit_locks"];
	        this.enforce_suspension = source["enforce_suspension"];
	        this.parameters = source["parameters"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LiquidityDecilePerformance {
	    decile: number;
	    total_trades: number;
	    winning_count: number;
	    win_rate_pct: number;
	    realized_pnl: number;
	
	    static createFrom(source: any = {}) {
	        return new LiquidityDecilePerformance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.decile = source["decile"];
	        this.total_trades = source["total_trades"];
	        this.winning_count = source["winning_count"];
	        this.win_rate_pct = source["win_rate_pct"];
	        this.realized_pnl = source["realized_pnl"];
	    }
	}
	export class SectorPerformance {
	    sector: string;
	    total_trades: number;
	    winning_count: number;
	    win_rate_pct: number;
	    realized_pnl: number;
	    return_pct: number;
	
	    static createFrom(source: any = {}) {
	        return new SectorPerformance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sector = source["sector"];
	        this.total_trades = source["total_trades"];
	        this.winning_count = source["winning_count"];
	        this.win_rate_pct = source["win_rate_pct"];
	        this.realized_pnl = source["realized_pnl"];
	        this.return_pct = source["return_pct"];
	    }
	}
	export class TradeExecution {
	    id: string;
	    symbol: string;
	    sector: string;
	    side: string;
	    date: string;
	    price: number;
	    shares: number;
	    gross_amount: number;
	    fee: number;
	    net_amount: number;
	    reason: string;
	    pnl?: number;
	    pnl_pct?: number;
	
	    static createFrom(source: any = {}) {
	        return new TradeExecution(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.symbol = source["symbol"];
	        this.sector = source["sector"];
	        this.side = source["side"];
	        this.date = source["date"];
	        this.price = source["price"];
	        this.shares = source["shares"];
	        this.gross_amount = source["gross_amount"];
	        this.fee = source["fee"];
	        this.net_amount = source["net_amount"];
	        this.reason = source["reason"];
	        this.pnl = source["pnl"];
	        this.pnl_pct = source["pnl_pct"];
	    }
	}
	export class DailyEquity {
	    date: string;
	    cash: number;
	    holdings_value: number;
	    total_equity: number;
	    daily_return_pct: number;
	    drawdown_pct: number;
	    benchmark_value: number;
	    benchmark_daily_return: number;
	    active_positions_count: number;
	
	    static createFrom(source: any = {}) {
	        return new DailyEquity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.cash = source["cash"];
	        this.holdings_value = source["holdings_value"];
	        this.total_equity = source["total_equity"];
	        this.daily_return_pct = source["daily_return_pct"];
	        this.drawdown_pct = source["drawdown_pct"];
	        this.benchmark_value = source["benchmark_value"];
	        this.benchmark_daily_return = source["benchmark_daily_return"];
	        this.active_positions_count = source["active_positions_count"];
	    }
	}
	export class PerformanceMetrics {
	    initial_capital: number;
	    final_equity: number;
	    total_return_pct: number;
	    cagr: number;
	    benchmark_return_pct: number;
	    alpha: number;
	    beta: number;
	    sharpe_ratio: number;
	    sortino_ratio: number;
	    max_drawdown_pct: number;
	    max_drawdown_days: number;
	    calmar_ratio: number;
	    total_trades: number;
	    winning_trades: number;
	    losing_trades: number;
	    win_rate_pct: number;
	    profit_factor: number;
	    average_win: number;
	    average_loss: number;
	    total_fees_paid: number;
	
	    static createFrom(source: any = {}) {
	        return new PerformanceMetrics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initial_capital = source["initial_capital"];
	        this.final_equity = source["final_equity"];
	        this.total_return_pct = source["total_return_pct"];
	        this.cagr = source["cagr"];
	        this.benchmark_return_pct = source["benchmark_return_pct"];
	        this.alpha = source["alpha"];
	        this.beta = source["beta"];
	        this.sharpe_ratio = source["sharpe_ratio"];
	        this.sortino_ratio = source["sortino_ratio"];
	        this.max_drawdown_pct = source["max_drawdown_pct"];
	        this.max_drawdown_days = source["max_drawdown_days"];
	        this.calmar_ratio = source["calmar_ratio"];
	        this.total_trades = source["total_trades"];
	        this.winning_trades = source["winning_trades"];
	        this.losing_trades = source["losing_trades"];
	        this.win_rate_pct = source["win_rate_pct"];
	        this.profit_factor = source["profit_factor"];
	        this.average_win = source["average_win"];
	        this.average_loss = source["average_loss"];
	        this.total_fees_paid = source["total_fees_paid"];
	    }
	}
	export class BacktestResult {
	    strategy_id: string;
	    strategy_name: string;
	    config: BacktestRequest;
	    metrics: PerformanceMetrics;
	    equity_curve: DailyEquity[];
	    trades: TradeExecution[];
	    sector_breakdown: SectorPerformance[];
	    liquidity_breakdown: LiquidityDecilePerformance[];
	    statutory_disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new BacktestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.strategy_id = source["strategy_id"];
	        this.strategy_name = source["strategy_name"];
	        this.config = this.convertValues(source["config"], BacktestRequest);
	        this.metrics = this.convertValues(source["metrics"], PerformanceMetrics);
	        this.equity_curve = this.convertValues(source["equity_curve"], DailyEquity);
	        this.trades = this.convertValues(source["trades"], TradeExecution);
	        this.sector_breakdown = this.convertValues(source["sector_breakdown"], SectorPerformance);
	        this.liquidity_breakdown = this.convertValues(source["liquidity_breakdown"], LiquidityDecilePerformance);
	        this.statutory_disclaimer = source["statutory_disclaimer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	

}

export namespace codal {
	
	export class AttachmentInfo {
	    format: string;
	    url: string;
	    extractable: boolean;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new AttachmentInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.format = source["format"];
	        this.url = source["url"];
	        this.extractable = source["extractable"];
	        this.description = source["description"];
	    }
	}
	export class AnnouncementSummary {
	    tracing_no: number;
	    symbol: string;
	    company_name: string;
	    title: string;
	    letter_code: string;
	    category: string;
	    publish_date_shamsi: string;
	    publish_date_gregorian?: string;
	    web_url: string;
	    verified_metadata: Record<string, any>;
	    missing_data: string[];
	    available_attachments: AttachmentInfo[];
	    safety_notice: string;
	    // Go type: time
	    fetched_at: any;
	    from_cache: boolean;
	    cache_age_seconds: number;
	
	    static createFrom(source: any = {}) {
	        return new AnnouncementSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tracing_no = source["tracing_no"];
	        this.symbol = source["symbol"];
	        this.company_name = source["company_name"];
	        this.title = source["title"];
	        this.letter_code = source["letter_code"];
	        this.category = source["category"];
	        this.publish_date_shamsi = source["publish_date_shamsi"];
	        this.publish_date_gregorian = source["publish_date_gregorian"];
	        this.web_url = source["web_url"];
	        this.verified_metadata = source["verified_metadata"];
	        this.missing_data = source["missing_data"];
	        this.available_attachments = this.convertValues(source["available_attachments"], AttachmentInfo);
	        this.safety_notice = source["safety_notice"];
	        this.fetched_at = this.convertValues(source["fetched_at"], null);
	        this.from_cache = source["from_cache"];
	        this.cache_age_seconds = source["cache_age_seconds"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Client {
	
	
	    static createFrom(source: any = {}) {
	        return new Client(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}
	export class Disclosure {
	    tracing_no: number;
	    symbol: string;
	    company_name: string;
	    title: string;
	    letter_code: string;
	    publish_date_shamsi: string;
	    publish_date_gregorian?: string;
	    sent_date_shamsi?: string;
	    sent_date_gregorian?: string;
	    financial_period_shamsi?: string;
	    financial_period_iso?: string;
	    web_url: string;
	    pdf_url?: string;
	    excel_url?: string;
	    has_html: boolean;
	    has_pdf: boolean;
	    has_excel: boolean;
	    is_audited: boolean;
	    is_estimate: boolean;
	    under_supervision: boolean;
	    supervision_desc?: string;
	    attachment_type: string;
	    extraction_capability: string;
	    provenance: Record<string, string>;
	    // Go type: time
	    fetched_at: any;
	    from_cache: boolean;
	    cache_age_seconds: number;
	
	    static createFrom(source: any = {}) {
	        return new Disclosure(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tracing_no = source["tracing_no"];
	        this.symbol = source["symbol"];
	        this.company_name = source["company_name"];
	        this.title = source["title"];
	        this.letter_code = source["letter_code"];
	        this.publish_date_shamsi = source["publish_date_shamsi"];
	        this.publish_date_gregorian = source["publish_date_gregorian"];
	        this.sent_date_shamsi = source["sent_date_shamsi"];
	        this.sent_date_gregorian = source["sent_date_gregorian"];
	        this.financial_period_shamsi = source["financial_period_shamsi"];
	        this.financial_period_iso = source["financial_period_iso"];
	        this.web_url = source["web_url"];
	        this.pdf_url = source["pdf_url"];
	        this.excel_url = source["excel_url"];
	        this.has_html = source["has_html"];
	        this.has_pdf = source["has_pdf"];
	        this.has_excel = source["has_excel"];
	        this.is_audited = source["is_audited"];
	        this.is_estimate = source["is_estimate"];
	        this.under_supervision = source["under_supervision"];
	        this.supervision_desc = source["supervision_desc"];
	        this.attachment_type = source["attachment_type"];
	        this.extraction_capability = source["extraction_capability"];
	        this.provenance = source["provenance"];
	        this.fetched_at = this.convertValues(source["fetched_at"], null);
	        this.from_cache = source["from_cache"];
	        this.cache_age_seconds = source["cache_age_seconds"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CompanyReportsResult {
	    symbol: string;
	    company_name?: string;
	    total_found: number;
	    page: number;
	    disclosures: Disclosure[];
	    // Go type: time
	    fetched_at: any;
	    from_cache: boolean;
	    cache_age_seconds: number;
	
	    static createFrom(source: any = {}) {
	        return new CompanyReportsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.symbol = source["symbol"];
	        this.company_name = source["company_name"];
	        this.total_found = source["total_found"];
	        this.page = source["page"];
	        this.disclosures = this.convertValues(source["disclosures"], Disclosure);
	        this.fetched_at = this.convertValues(source["fetched_at"], null);
	        this.from_cache = source["from_cache"];
	        this.cache_age_seconds = source["cache_age_seconds"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SearchDisclosuresParams {
	    symbol?: string;
	    company_name?: string;
	    category: number;
	    letter_code?: string;
	    from_date?: string;
	    to_date?: string;
	    page: number;
	    page_size?: number;
	    tracing_no?: number;
	    audited_only?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SearchDisclosuresParams(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.symbol = source["symbol"];
	        this.company_name = source["company_name"];
	        this.category = source["category"];
	        this.letter_code = source["letter_code"];
	        this.from_date = source["from_date"];
	        this.to_date = source["to_date"];
	        this.page = source["page"];
	        this.page_size = source["page_size"];
	        this.tracing_no = source["tracing_no"];
	        this.audited_only = source["audited_only"];
	    }
	}
	export class SearchDisclosuresResult {
	    page: number;
	    page_size: number;
	    total_results: number;
	    total_pages: number;
	    count: number;
	    results: Disclosure[];
	    // Go type: time
	    fetched_at: any;
	    from_cache: boolean;
	    cache_age_seconds: number;
	
	    static createFrom(source: any = {}) {
	        return new SearchDisclosuresResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page = source["page"];
	        this.page_size = source["page_size"];
	        this.total_results = source["total_results"];
	        this.total_pages = source["total_pages"];
	        this.count = source["count"];
	        this.results = this.convertValues(source["results"], Disclosure);
	        this.fetched_at = this.convertValues(source["fetched_at"], null);
	        this.from_cache = source["from_cache"];
	        this.cache_age_seconds = source["cache_age_seconds"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace contract {
	
	export class ErrorInfo {
	    code: string;
	    message: string;
	    retryable: boolean;
	    details?: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new ErrorInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.message = source["message"];
	        this.retryable = source["retryable"];
	        this.details = source["details"];
	    }
	}
	export class Meta {
	    source: string;
	    fetched_at: string;
	    as_of?: string;
	    trading_date?: string;
	    timezone: string;
	    calendar: string;
	    is_cached: boolean;
	    cache_age_seconds: number;
	    is_stale: boolean;
	    is_partial: boolean;
	    units?: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new Meta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.fetched_at = source["fetched_at"];
	        this.as_of = source["as_of"];
	        this.trading_date = source["trading_date"];
	        this.timezone = source["timezone"];
	        this.calendar = source["calendar"];
	        this.is_cached = source["is_cached"];
	        this.cache_age_seconds = source["cache_age_seconds"];
	        this.is_stale = source["is_stale"];
	        this.is_partial = source["is_partial"];
	        this.units = source["units"];
	    }
	}
	export class Warning {
	    code: string;
	    message: string;
	    severity?: string;
	
	    static createFrom(source: any = {}) {
	        return new Warning(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.message = source["message"];
	        this.severity = source["severity"];
	    }
	}
	export class Response____mcp_market_internal_analysis_formulalab_ManagedFormula_ {
	    schema_version: string;
	    status: string;
	    data?: formulalab.ManagedFormula[];
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response____mcp_market_internal_analysis_formulalab_ManagedFormula_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], formulalab.ManagedFormula);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response___mcp_market_internal_analysis_events_RiskFlag_ {
	    schema_version: string;
	    status: string;
	    data?: events.RiskFlag[];
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response___mcp_market_internal_analysis_events_RiskFlag_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], events.RiskFlag);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response___mcp_market_internal_analysis_features_FeatureDef_ {
	    schema_version: string;
	    status: string;
	    data?: features.FeatureDef[];
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response___mcp_market_internal_analysis_features_FeatureDef_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], features.FeatureDef);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response___mcp_market_internal_analysis_formulalab_Candidate_ {
	    schema_version: string;
	    status: string;
	    data?: formulalab.Candidate[];
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response___mcp_market_internal_analysis_formulalab_Candidate_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], formulalab.Candidate);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response___mcp_market_internal_analysis_golden_ScoredGoldenSymbol_ {
	    schema_version: string;
	    status: string;
	    data?: golden.ScoredGoldenSymbol[];
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response___mcp_market_internal_analysis_golden_ScoredGoldenSymbol_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], golden.ScoredGoldenSymbol);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response___mcp_market_internal_analysis_ideaminer_IdeaSource_ {
	    schema_version: string;
	    status: string;
	    data?: ideaminer.IdeaSource[];
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response___mcp_market_internal_analysis_ideaminer_IdeaSource_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], ideaminer.IdeaSource);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response___mcp_market_internal_analysis_screener_Preset_ {
	    schema_version: string;
	    status: string;
	    data?: screener.Preset[];
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response___mcp_market_internal_analysis_screener_Preset_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], screener.Preset);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response___mcp_market_internal_desktop_StrategyInfo_ {
	    schema_version: string;
	    status: string;
	    data?: desktop.StrategyInfo[];
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response___mcp_market_internal_desktop_StrategyInfo_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], desktop.StrategyInfo);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response___mcp_market_internal_desktop_WatchlistItemData_ {
	    schema_version: string;
	    status: string;
	    data?: desktop.WatchlistItemData[];
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response___mcp_market_internal_desktop_WatchlistItemData_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], desktop.WatchlistItemData);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response___mcp_market_internal_desktop_Watchlist_ {
	    schema_version: string;
	    status: string;
	    data?: desktop.Watchlist[];
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response___mcp_market_internal_desktop_Watchlist_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], desktop.Watchlist);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_bool_ {
	    schema_version: string;
	    status: string;
	    data?: boolean;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_bool_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = source["data"];
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_backtest_BacktestResult_ {
	    schema_version: string;
	    status: string;
	    data?: backtest.BacktestResult;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_backtest_BacktestResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], backtest.BacktestResult);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_events_EventStudyReport_ {
	    schema_version: string;
	    status: string;
	    data?: events.EventStudyReport;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_events_EventStudyReport_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], events.EventStudyReport);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_formulalab_SelfVerificationReport_ {
	    schema_version: string;
	    status: string;
	    data?: formulalab.SelfVerificationReport;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_formulalab_SelfVerificationReport_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], formulalab.SelfVerificationReport);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_formulalab_llm_AskResponse_ {
	    schema_version: string;
	    status: string;
	    data?: llm.AskResponse;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_formulalab_llm_AskResponse_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], llm.AskResponse);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_formulalab_llm_LMStudioSettings_ {
	    schema_version: string;
	    status: string;
	    data?: llm.LMStudioSettings;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_formulalab_llm_LMStudioSettings_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], llm.LMStudioSettings);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_formulalab_llm_LMStudioStatus_ {
	    schema_version: string;
	    status: string;
	    data?: llm.LMStudioStatus;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_formulalab_llm_LMStudioStatus_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], llm.LMStudioStatus);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_golden_DynamicOptimizationResult_ {
	    schema_version: string;
	    status: string;
	    data?: golden.DynamicOptimizationResult;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_golden_DynamicOptimizationResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], golden.DynamicOptimizationResult);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_golden_GoldenBacktestSummary_ {
	    schema_version: string;
	    status: string;
	    data?: golden.GoldenBacktestSummary;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_golden_GoldenBacktestSummary_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], golden.GoldenBacktestSummary);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_golden_GoldenScreenResult_ {
	    schema_version: string;
	    status: string;
	    data?: golden.GoldenScreenResult;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_golden_GoldenScreenResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], golden.GoldenScreenResult);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_golden_MarketTrendSnapshot_ {
	    schema_version: string;
	    status: string;
	    data?: golden.MarketTrendSnapshot;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_golden_MarketTrendSnapshot_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], golden.MarketTrendSnapshot);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_golden_OptimizationReport_ {
	    schema_version: string;
	    status: string;
	    data?: golden.OptimizationReport;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_golden_OptimizationReport_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], golden.OptimizationReport);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_golden_PriceActionMetrics_ {
	    schema_version: string;
	    status: string;
	    data?: golden.PriceActionMetrics;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_golden_PriceActionMetrics_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], golden.PriceActionMetrics);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_golden_StockPsychologyMetrics_ {
	    schema_version: string;
	    status: string;
	    data?: golden.StockPsychologyMetrics;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_golden_StockPsychologyMetrics_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], golden.StockPsychologyMetrics);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_golden_TrendForecastResult_ {
	    schema_version: string;
	    status: string;
	    data?: golden.TrendForecastResult;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_golden_TrendForecastResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], golden.TrendForecastResult);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_ideaminer_EmbeddingBenchmarkResult_ {
	    schema_version: string;
	    status: string;
	    data?: ideaminer.EmbeddingBenchmarkResult;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_ideaminer_EmbeddingBenchmarkResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], ideaminer.EmbeddingBenchmarkResult);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_ideaminer_MinedIdeasResult_ {
	    schema_version: string;
	    status: string;
	    data?: ideaminer.MinedIdeasResult;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_ideaminer_MinedIdeasResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], ideaminer.MinedIdeasResult);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_macro_MacroSeries_ {
	    schema_version: string;
	    status: string;
	    data?: macro.MacroSeries;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_macro_MacroSeries_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], macro.MacroSeries);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_macro_MacroSnapshot_ {
	    schema_version: string;
	    status: string;
	    data?: macro.MacroSnapshot;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_macro_MacroSnapshot_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], macro.MacroSnapshot);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_screener_Preset_ {
	    schema_version: string;
	    status: string;
	    data?: screener.Preset;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_screener_Preset_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], screener.Preset);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_screener_ScreeningResult_ {
	    schema_version: string;
	    status: string;
	    data?: screener.ScreeningResult;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_screener_ScreeningResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], screener.ScreeningResult);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_analysis_technical_AnalysisResult_ {
	    schema_version: string;
	    status: string;
	    data?: technical.AnalysisResult;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_analysis_technical_AnalysisResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], technical.AnalysisResult);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_desktop_FundamentalsSummary_ {
	    schema_version: string;
	    status: string;
	    data?: desktop.FundamentalsSummary;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_desktop_FundamentalsSummary_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], desktop.FundamentalsSummary);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_desktop_HealthData_ {
	    schema_version: string;
	    status: string;
	    data?: desktop.HealthData;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_desktop_HealthData_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], desktop.HealthData);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_desktop_SymbolDetailsData_ {
	    schema_version: string;
	    status: string;
	    data?: desktop.SymbolDetailsData;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_desktop_SymbolDetailsData_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], desktop.SymbolDetailsData);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_desktop_WalkForwardResponse_ {
	    schema_version: string;
	    status: string;
	    data?: desktop.WalkForwardResponse;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_desktop_WalkForwardResponse_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], desktop.WalkForwardResponse);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_desktop_Watchlist_ {
	    schema_version: string;
	    status: string;
	    data?: desktop.Watchlist;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_desktop_Watchlist_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], desktop.Watchlist);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_provider_codal_AnnouncementSummary_ {
	    schema_version: string;
	    status: string;
	    data?: codal.AnnouncementSummary;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_provider_codal_AnnouncementSummary_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], codal.AnnouncementSummary);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_provider_codal_CompanyReportsResult_ {
	    schema_version: string;
	    status: string;
	    data?: codal.CompanyReportsResult;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_provider_codal_CompanyReportsResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], codal.CompanyReportsResult);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_provider_codal_SearchDisclosuresResult_ {
	    schema_version: string;
	    status: string;
	    data?: codal.SearchDisclosuresResult;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_provider_codal_SearchDisclosuresResult_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], codal.SearchDisclosuresResult);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_mcp_market_internal_provider_tsetmc_SearchSymbolsOutput_ {
	    schema_version: string;
	    status: string;
	    data?: tsetmc.SearchSymbolsOutput;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_mcp_market_internal_provider_tsetmc_SearchSymbolsOutput_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = this.convertValues(source["data"], tsetmc.SearchSymbolsOutput);
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Response_string_ {
	    schema_version: string;
	    status: string;
	    data?: string;
	    meta?: Meta;
	    warnings: Warning[];
	    error?: ErrorInfo;
	
	    static createFrom(source: any = {}) {
	        return new Response_string_(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.status = source["status"];
	        this.data = source["data"];
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.error = this.convertValues(source["error"], ErrorInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace desktop {
	
	export class FundamentalsSummary {
	    symbol: string;
	    is_demo_fixture?: boolean;
	    report?: fundamentals.ParsedReport;
	    asset_breakdown: fundamentals.AssetBreakdown;
	    ratios: fundamentals.FinancialRatios;
	
	    static createFrom(source: any = {}) {
	        return new FundamentalsSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.symbol = source["symbol"];
	        this.is_demo_fixture = source["is_demo_fixture"];
	        this.report = this.convertValues(source["report"], fundamentals.ParsedReport);
	        this.asset_breakdown = this.convertValues(source["asset_breakdown"], fundamentals.AssetBreakdown);
	        this.ratios = this.convertValues(source["ratios"], fundamentals.FinancialRatios);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HealthData {
	    status: string;
	    uptime_seconds: number;
	    memory_alloc_mb: number;
	    total_alloc_mb: number;
	    num_goroutine: number;
	    offline_ready: boolean;
	    app_environment: string;
	    network_mode: string;
	
	    static createFrom(source: any = {}) {
	        return new HealthData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.uptime_seconds = source["uptime_seconds"];
	        this.memory_alloc_mb = source["memory_alloc_mb"];
	        this.total_alloc_mb = source["total_alloc_mb"];
	        this.num_goroutine = source["num_goroutine"];
	        this.offline_ready = source["offline_ready"];
	        this.app_environment = source["app_environment"];
	        this.network_mode = source["network_mode"];
	    }
	}
	export class StrategyInfo {
	    id: string;
	    name: string;
	    description: string;
	    default_params: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new StrategyInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.default_params = source["default_params"];
	    }
	}
	export class SymbolDetailsData {
	    symbol: string;
	    ins_code: string;
	    info?: tsetmc.SymbolInfoOutput;
	    price?: tsetmc.SymbolPriceOutput;
	    order_book?: tsetmc.OrderBookOutput;
	    client_type?: tsetmc.ClientTypeOutput;
	    history?: tsetmc.HistoryDailyRecord[];
	
	    static createFrom(source: any = {}) {
	        return new SymbolDetailsData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.symbol = source["symbol"];
	        this.ins_code = source["ins_code"];
	        this.info = this.convertValues(source["info"], tsetmc.SymbolInfoOutput);
	        this.price = this.convertValues(source["price"], tsetmc.SymbolPriceOutput);
	        this.order_book = this.convertValues(source["order_book"], tsetmc.OrderBookOutput);
	        this.client_type = this.convertValues(source["client_type"], tsetmc.ClientTypeOutput);
	        this.history = this.convertValues(source["history"], tsetmc.HistoryDailyRecord);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class VerifyRequest {
	    formula_id: string;
	    cutoff_date?: string;
	    horizons?: number[];
	    mode?: string;
	    seed?: number;
	
	    static createFrom(source: any = {}) {
	        return new VerifyRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.formula_id = source["formula_id"];
	        this.cutoff_date = source["cutoff_date"];
	        this.horizons = source["horizons"];
	        this.mode = source["mode"];
	        this.seed = source["seed"];
	    }
	}
	export class WalkForwardRequest {
	    hypothesis: research.ResearchHypothesis;
	    config: research.WalkForwardConfig;
	    strategy_id?: string;
	    symbols?: string[];
	
	    static createFrom(source: any = {}) {
	        return new WalkForwardRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hypothesis = this.convertValues(source["hypothesis"], research.ResearchHypothesis);
	        this.config = this.convertValues(source["config"], research.WalkForwardConfig);
	        this.strategy_id = source["strategy_id"];
	        this.symbols = source["symbols"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WalkForwardResponse {
	    result: research.WalkForwardResult;
	    baselines: research.BaselineStrategyMeta[];
	    is_simulated: boolean;
	    data_source: string;
	
	    static createFrom(source: any = {}) {
	        return new WalkForwardResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.result = this.convertValues(source["result"], research.WalkForwardResult);
	        this.baselines = this.convertValues(source["baselines"], research.BaselineStrategyMeta);
	        this.is_simulated = source["is_simulated"];
	        this.data_source = source["data_source"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Watchlist {
	    id: string;
	    name: string;
	    symbols: string[];
	    // Go type: time
	    created_at: any;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new Watchlist(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.symbols = source["symbols"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.updated_at = this.convertValues(source["updated_at"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WatchlistItemData {
	    symbol: string;
	    ins_code?: string;
	    company_name: string;
	    last_price: number;
	    close_price: number;
	    yesterday_price: number;
	    price_change: number;
	    price_change_pct: number;
	    close_change_pct: number;
	    high_price: number;
	    low_price: number;
	    volume: number;
	    value: number;
	    trades_count: number;
	    status: string;
	    buyer_power_ratio?: number;
	    has_error?: boolean;
	    error_message?: string;
	
	    static createFrom(source: any = {}) {
	        return new WatchlistItemData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.symbol = source["symbol"];
	        this.ins_code = source["ins_code"];
	        this.company_name = source["company_name"];
	        this.last_price = source["last_price"];
	        this.close_price = source["close_price"];
	        this.yesterday_price = source["yesterday_price"];
	        this.price_change = source["price_change"];
	        this.price_change_pct = source["price_change_pct"];
	        this.close_change_pct = source["close_change_pct"];
	        this.high_price = source["high_price"];
	        this.low_price = source["low_price"];
	        this.volume = source["volume"];
	        this.value = source["value"];
	        this.trades_count = source["trades_count"];
	        this.status = source["status"];
	        this.buyer_power_ratio = source["buyer_power_ratio"];
	        this.has_error = source["has_error"];
	        this.error_message = source["error_message"];
	    }
	}

}

export namespace events {
	
	export class Engine {
	
	
	    static createFrom(source: any = {}) {
	        return new Engine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}
	export class HistoricalEvent {
	    id: string;
	    title: string;
	    category: string;
	    // Go type: time
	    date: any;
	    sector: string;
	    affected_symbols: string[];
	    event_window_days: number;
	    abnormal_return_pct: number;
	    cumulative_abnormal_return_pct: number;
	    is_overlapping: boolean;
	    sample_count: number;
	    is_statistically_significant: boolean;
	
	    static createFrom(source: any = {}) {
	        return new HistoricalEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.category = source["category"];
	        this.date = this.convertValues(source["date"], null);
	        this.sector = source["sector"];
	        this.affected_symbols = source["affected_symbols"];
	        this.event_window_days = source["event_window_days"];
	        this.abnormal_return_pct = source["abnormal_return_pct"];
	        this.cumulative_abnormal_return_pct = source["cumulative_abnormal_return_pct"];
	        this.is_overlapping = source["is_overlapping"];
	        this.sample_count = source["sample_count"];
	        this.is_statistically_significant = source["is_statistically_significant"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RiskFlag {
	    id: string;
	    title: string;
	    type: string;
	    severity: string;
	    // Go type: time
	    active_since: any;
	    effective_trading_session: string;
	    is_stress_test_only: boolean;
	    scenario_description: string;
	    estimated_market_shock_pct: number;
	
	    static createFrom(source: any = {}) {
	        return new RiskFlag(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.type = source["type"];
	        this.severity = source["severity"];
	        this.active_since = this.convertValues(source["active_since"], null);
	        this.effective_trading_session = source["effective_trading_session"];
	        this.is_stress_test_only = source["is_stress_test_only"];
	        this.scenario_description = source["scenario_description"];
	        this.estimated_market_shock_pct = source["estimated_market_shock_pct"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class EventStudySummary {
	    category: string;
	    title: string;
	    event_count: number;
	    mean_car: number;
	    median_car: number;
	    win_rate_pct: number;
	    overlapping_count: number;
	    sample_warning?: string;
	
	    static createFrom(source: any = {}) {
	        return new EventStudySummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.category = source["category"];
	        this.title = source["title"];
	        this.event_count = source["event_count"];
	        this.mean_car = source["mean_car"];
	        this.median_car = source["median_car"];
	        this.win_rate_pct = source["win_rate_pct"];
	        this.overlapping_count = source["overlapping_count"];
	        this.sample_warning = source["sample_warning"];
	    }
	}
	export class EventStudyReport {
	    studies: EventStudySummary[];
	    active_risk_flags: RiskFlag[];
	    recent_events: HistoricalEvent[];
	    statutory_disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new EventStudyReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.studies = this.convertValues(source["studies"], EventStudySummary);
	        this.active_risk_flags = this.convertValues(source["active_risk_flags"], RiskFlag);
	        this.recent_events = this.convertValues(source["recent_events"], HistoricalEvent);
	        this.statutory_disclaimer = source["statutory_disclaimer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	

}

export namespace features {
	
	export class FeatureDef {
	    id: string;
	    name: string;
	    category: string;
	    warmup_bars: number;
	    unit: string;
	    description: string;
	    forward_only?: boolean;
	    tags?: string[];
	
	    static createFrom(source: any = {}) {
	        return new FeatureDef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.category = source["category"];
	        this.warmup_bars = source["warmup_bars"];
	        this.unit = source["unit"];
	        this.description = source["description"];
	        this.forward_only = source["forward_only"];
	        this.tags = source["tags"];
	    }
	}

}

export namespace formula {
	
	export class Formula {
	    id?: string;
	    name?: string;
	    description?: string;
	    root: any;
	
	    static createFrom(source: any = {}) {
	        return new Formula(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.root = source["root"];
	    }
	}

}

export namespace formulalab {
	
	export class HorizonStats {
	    horizon: number;
	    mean_ic: number;
	    std_ic: number;
	    icir: number;
	    t_stat: number;
	    p_value: number;
	    positive_ic_ratio: number;
	    top_quantile_return: number;
	    bot_quantile_return: number;
	    quantile_spread: number;
	    valid_days_count: number;
	
	    static createFrom(source: any = {}) {
	        return new HorizonStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.horizon = source["horizon"];
	        this.mean_ic = source["mean_ic"];
	        this.std_ic = source["std_ic"];
	        this.icir = source["icir"];
	        this.t_stat = source["t_stat"];
	        this.p_value = source["p_value"];
	        this.positive_ic_ratio = source["positive_ic_ratio"];
	        this.top_quantile_return = source["top_quantile_return"];
	        this.bot_quantile_return = source["bot_quantile_return"];
	        this.quantile_spread = source["quantile_spread"];
	        this.valid_days_count = source["valid_days_count"];
	    }
	}
	export class EvaluationResult {
	    formula_id: string;
	    formula_name: string;
	    node_count: number;
	    horizons: Record<number, HorizonStats>;
	    primary_horizon: number;
	    primary_icir: number;
	    penalized_score: number;
	    deflated_sharpe: number;
	    bootstrap_p_value: number;
	    negative_control_pass: boolean;
	    positive_control_pass: boolean;
	    holdout_stats?: HorizonStats;
	    holdout_passed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new EvaluationResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.formula_id = source["formula_id"];
	        this.formula_name = source["formula_name"];
	        this.node_count = source["node_count"];
	        this.horizons = this.convertValues(source["horizons"], HorizonStats, true);
	        this.primary_horizon = source["primary_horizon"];
	        this.primary_icir = source["primary_icir"];
	        this.penalized_score = source["penalized_score"];
	        this.deflated_sharpe = source["deflated_sharpe"];
	        this.bootstrap_p_value = source["bootstrap_p_value"];
	        this.negative_control_pass = source["negative_control_pass"];
	        this.positive_control_pass = source["positive_control_pass"];
	        this.holdout_stats = this.convertValues(source["holdout_stats"], HorizonStats);
	        this.holdout_passed = source["holdout_passed"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Candidate {
	    formula?: formula.Formula;
	    result?: EvaluationResult;
	
	    static createFrom(source: any = {}) {
	        return new Candidate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.formula = this.convertValues(source["formula"], formula.Formula);
	        this.result = this.convertValues(source["result"], EvaluationResult);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class LifecycleManager {
	
	
	    static createFrom(source: any = {}) {
	        return new LifecycleManager(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}
	export class ManagedFormula {
	    id: string;
	    name: string;
	    formula?: formula.Formula;
	    frozen_ast_json: string;
	    status: string;
	    validation_result?: EvaluationResult;
	    paper_days_completed: number;
	    min_paper_days: number;
	    // Go type: time
	    created_at: any;
	    // Go type: time
	    activated_at?: any;
	    // Go type: time
	    retired_at?: any;
	    rolling_ic: number;
	    drift_warning: boolean;
	    drift_details?: string;
	
	    static createFrom(source: any = {}) {
	        return new ManagedFormula(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.formula = this.convertValues(source["formula"], formula.Formula);
	        this.frozen_ast_json = source["frozen_ast_json"];
	        this.status = source["status"];
	        this.validation_result = this.convertValues(source["validation_result"], EvaluationResult);
	        this.paper_days_completed = source["paper_days_completed"];
	        this.min_paper_days = source["min_paper_days"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.activated_at = this.convertValues(source["activated_at"], null);
	        this.retired_at = this.convertValues(source["retired_at"], null);
	        this.rolling_ic = source["rolling_ic"];
	        this.drift_warning = source["drift_warning"];
	        this.drift_details = source["drift_details"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class VerificationMetric {
	    horizon_days: number;
	    target_date: string;
	    spearman_correlation: number;
	    top_decile_return_pct: number;
	    bottom_decile_return_pct: number;
	    long_short_spread_pct: number;
	    equal_weight_market_return_pct: number;
	    excess_return_over_market_pct: number;
	    random_selection_return_pct: number;
	    excess_return_over_random_pct: number;
	    symbols_evaluated: number;
	    realized_returns?: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new VerificationMetric(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.horizon_days = source["horizon_days"];
	        this.target_date = source["target_date"];
	        this.spearman_correlation = source["spearman_correlation"];
	        this.top_decile_return_pct = source["top_decile_return_pct"];
	        this.bottom_decile_return_pct = source["bottom_decile_return_pct"];
	        this.long_short_spread_pct = source["long_short_spread_pct"];
	        this.equal_weight_market_return_pct = source["equal_weight_market_return_pct"];
	        this.excess_return_over_market_pct = source["excess_return_over_market_pct"];
	        this.random_selection_return_pct = source["random_selection_return_pct"];
	        this.excess_return_over_random_pct = source["excess_return_over_random_pct"];
	        this.symbols_evaluated = source["symbols_evaluated"];
	        this.realized_returns = source["realized_returns"];
	    }
	}
	export class SelfVerificationReport {
	    formula_id: string;
	    formula_name: string;
	    mode: string;
	    cutoff_date: string;
	    snapshot_hash: string;
	    horizons: Record<number, VerificationMetric>;
	    rolling_ic: number;
	    drift_status: string;
	    drift_warning: boolean;
	    drift_details?: string;
	    // Go type: time
	    verified_at: any;
	    statutory_disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new SelfVerificationReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.formula_id = source["formula_id"];
	        this.formula_name = source["formula_name"];
	        this.mode = source["mode"];
	        this.cutoff_date = source["cutoff_date"];
	        this.snapshot_hash = source["snapshot_hash"];
	        this.horizons = this.convertValues(source["horizons"], VerificationMetric, true);
	        this.rolling_ic = source["rolling_ic"];
	        this.drift_status = source["drift_status"];
	        this.drift_warning = source["drift_warning"];
	        this.drift_details = source["drift_details"];
	        this.verified_at = this.convertValues(source["verified_at"], null);
	        this.statutory_disclaimer = source["statutory_disclaimer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace fundamentals {
	
	export class AssetBreakdown {
	    cash_and_equivalents_pct?: number;
	    short_term_invest_pct?: number;
	    receivables_pct?: number;
	    inventory_pct?: number;
	    prepayments_pct?: number;
	    fixed_assets_pct?: number;
	    long_term_invest_pct?: number;
	    other_assets_pct?: number;
	    total_assets_rials?: number;
	
	    static createFrom(source: any = {}) {
	        return new AssetBreakdown(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cash_and_equivalents_pct = source["cash_and_equivalents_pct"];
	        this.short_term_invest_pct = source["short_term_invest_pct"];
	        this.receivables_pct = source["receivables_pct"];
	        this.inventory_pct = source["inventory_pct"];
	        this.prepayments_pct = source["prepayments_pct"];
	        this.fixed_assets_pct = source["fixed_assets_pct"];
	        this.long_term_invest_pct = source["long_term_invest_pct"];
	        this.other_assets_pct = source["other_assets_pct"];
	        this.total_assets_rials = source["total_assets_rials"];
	    }
	}
	export class FinancialRatios {
	    symbol: string;
	    period_months: number;
	    period_end_date: string;
	    industry_type: string;
	    price_basis_note?: string;
	    current_ratio?: number;
	    quick_ratio?: number;
	    cash_ratio?: number;
	    debt_to_assets?: number;
	    debt_to_equity?: number;
	    financial_leverage?: number;
	    interest_coverage?: number;
	    asset_turnover?: number;
	    receivables_days?: number;
	    inventory_days?: number;
	    gross_margin?: number;
	    operating_margin?: number;
	    net_margin?: number;
	    roa?: number;
	    roe?: number;
	    book_value_per_share?: number;
	    price_to_book?: number;
	    eps?: number;
	    price_to_earnings?: number;
	    accruals_ratio?: number;
	    cash_to_net_income?: number;
	    yoy_revenue_growth?: number;
	    yoy_net_income_growth?: number;
	
	    static createFrom(source: any = {}) {
	        return new FinancialRatios(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.symbol = source["symbol"];
	        this.period_months = source["period_months"];
	        this.period_end_date = source["period_end_date"];
	        this.industry_type = source["industry_type"];
	        this.price_basis_note = source["price_basis_note"];
	        this.current_ratio = source["current_ratio"];
	        this.quick_ratio = source["quick_ratio"];
	        this.cash_ratio = source["cash_ratio"];
	        this.debt_to_assets = source["debt_to_assets"];
	        this.debt_to_equity = source["debt_to_equity"];
	        this.financial_leverage = source["financial_leverage"];
	        this.interest_coverage = source["interest_coverage"];
	        this.asset_turnover = source["asset_turnover"];
	        this.receivables_days = source["receivables_days"];
	        this.inventory_days = source["inventory_days"];
	        this.gross_margin = source["gross_margin"];
	        this.operating_margin = source["operating_margin"];
	        this.net_margin = source["net_margin"];
	        this.roa = source["roa"];
	        this.roe = source["roe"];
	        this.book_value_per_share = source["book_value_per_share"];
	        this.price_to_book = source["price_to_book"];
	        this.eps = source["eps"];
	        this.price_to_earnings = source["price_to_earnings"];
	        this.accruals_ratio = source["accruals_ratio"];
	        this.cash_to_net_income = source["cash_to_net_income"];
	        this.yoy_revenue_growth = source["yoy_revenue_growth"];
	        this.yoy_net_income_growth = source["yoy_net_income_growth"];
	    }
	}
	export class LineItem {
	    id?: number;
	    report_id: number;
	    sheet_type: string;
	    persian_label: string;
	    canonical_key: string;
	    raw_value?: number;
	    value_rials?: number;
	    note_no?: string;
	
	    static createFrom(source: any = {}) {
	        return new LineItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.report_id = source["report_id"];
	        this.sheet_type = source["sheet_type"];
	        this.persian_label = source["persian_label"];
	        this.canonical_key = source["canonical_key"];
	        this.raw_value = source["raw_value"];
	        this.value_rials = source["value_rials"];
	        this.note_no = source["note_no"];
	    }
	}
	export class QualityFlag {
	    id?: number;
	    report_id: number;
	    flag_type: string;
	    severity: string;
	    details: string;
	    // Go type: time
	    created_at: any;
	
	    static createFrom(source: any = {}) {
	        return new QualityFlag(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.report_id = source["report_id"];
	        this.flag_type = source["flag_type"];
	        this.severity = source["severity"];
	        this.details = source["details"];
	        this.created_at = this.convertValues(source["created_at"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class float64 {
	
	
	    static createFrom(source: any = {}) {
	        return new float64(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}
	export class ReportMetadata {
	    id?: number;
	    tracing_no: number;
	    symbol: string;
	    company_name: string;
	    title: string;
	    letter_code: string;
	    period_months: number;
	    period_end_date_shamsi: string;
	    publish_datetime: string;
	    // Go type: time
	    available_from_time: any;
	    is_audited: boolean;
	    is_consolidated: boolean;
	    unit_scale: string;
	    scale_factor: number;
	    web_url?: string;
	    excel_url?: string;
	
	    static createFrom(source: any = {}) {
	        return new ReportMetadata(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.tracing_no = source["tracing_no"];
	        this.symbol = source["symbol"];
	        this.company_name = source["company_name"];
	        this.title = source["title"];
	        this.letter_code = source["letter_code"];
	        this.period_months = source["period_months"];
	        this.period_end_date_shamsi = source["period_end_date_shamsi"];
	        this.publish_datetime = source["publish_datetime"];
	        this.available_from_time = this.convertValues(source["available_from_time"], null);
	        this.is_audited = source["is_audited"];
	        this.is_consolidated = source["is_consolidated"];
	        this.unit_scale = source["unit_scale"];
	        this.scale_factor = source["scale_factor"];
	        this.web_url = source["web_url"];
	        this.excel_url = source["excel_url"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ParsedReport {
	    metadata: ReportMetadata;
	    items: LineItem[];
	    item_map: Record<string, number>;
	    raw_item_map: Record<string, number>;
	    quality_flags: QualityFlag[];
	    is_valid: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ParsedReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.metadata = this.convertValues(source["metadata"], ReportMetadata);
	        this.items = this.convertValues(source["items"], LineItem);
	        this.item_map = source["item_map"];
	        this.raw_item_map = source["raw_item_map"];
	        this.quality_flags = this.convertValues(source["quality_flags"], QualityFlag);
	        this.is_valid = source["is_valid"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	

}

export namespace golden {
	
	export class PriceActionMetrics {
	    symbol: string;
	    primary_pattern: string;
	    market_structure: string;
	    body_ratio_pct: number;
	    lower_wick_ratio_pct: number;
	    upper_wick_ratio_pct: number;
	    is_bullish_rejection: boolean;
	    is_bearish_rejection: boolean;
	    is_stopping_volume: boolean;
	    has_bullish_fvg: boolean;
	    fvg_size_pct: number;
	    price_action_score: number;
	    price_action_signals: string[];
	
	    static createFrom(source: any = {}) {
	        return new PriceActionMetrics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.symbol = source["symbol"];
	        this.primary_pattern = source["primary_pattern"];
	        this.market_structure = source["market_structure"];
	        this.body_ratio_pct = source["body_ratio_pct"];
	        this.lower_wick_ratio_pct = source["lower_wick_ratio_pct"];
	        this.upper_wick_ratio_pct = source["upper_wick_ratio_pct"];
	        this.is_bullish_rejection = source["is_bullish_rejection"];
	        this.is_bearish_rejection = source["is_bearish_rejection"];
	        this.is_stopping_volume = source["is_stopping_volume"];
	        this.has_bullish_fvg = source["has_bullish_fvg"];
	        this.fvg_size_pct = source["fvg_size_pct"];
	        this.price_action_score = source["price_action_score"];
	        this.price_action_signals = source["price_action_signals"];
	    }
	}
	export class BottomReversalMetrics {
	    symbol: string;
	    is_at_correction_bottom: boolean;
	    reversal_confidence_score: number;
	    reversal_score: number;
	    exhaustion_stage: string;
	    estimated_correction_pct: number;
	    volume_dry_up_ratio: number;
	    buyer_power_at_dip: number;
	    smart_money_accumulation: boolean;
	    rsi_slope_positive: boolean;
	    macd_hist_positive_ticking: boolean;
	    late_session_demand_spike: boolean;
	    institutional_support: boolean;
	    margin_of_safety: number;
	    piotroski_score: number;
	    price_action: PriceActionMetrics;
	    reversal_catalysts: string[];
	    warning_risks?: string[];
	
	    static createFrom(source: any = {}) {
	        return new BottomReversalMetrics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.symbol = source["symbol"];
	        this.is_at_correction_bottom = source["is_at_correction_bottom"];
	        this.reversal_confidence_score = source["reversal_confidence_score"];
	        this.reversal_score = source["reversal_score"];
	        this.exhaustion_stage = source["exhaustion_stage"];
	        this.estimated_correction_pct = source["estimated_correction_pct"];
	        this.volume_dry_up_ratio = source["volume_dry_up_ratio"];
	        this.buyer_power_at_dip = source["buyer_power_at_dip"];
	        this.smart_money_accumulation = source["smart_money_accumulation"];
	        this.rsi_slope_positive = source["rsi_slope_positive"];
	        this.macd_hist_positive_ticking = source["macd_hist_positive_ticking"];
	        this.late_session_demand_spike = source["late_session_demand_spike"];
	        this.institutional_support = source["institutional_support"];
	        this.margin_of_safety = source["margin_of_safety"];
	        this.piotroski_score = source["piotroski_score"];
	        this.price_action = this.convertValues(source["price_action"], PriceActionMetrics);
	        this.reversal_catalysts = source["reversal_catalysts"];
	        this.warning_risks = source["warning_risks"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DynamicMarketRegime {
	    asset_class: string;
	    detected_limit_pct: number;
	    upper_limit_pct: number;
	    lower_limit_pct: number;
	    is_asymmetric_band: boolean;
	    is_restricted_emergency: boolean;
	    has_base_volume: boolean;
	    volume_fill_ratio: number;
	    is_likely_closing_starved: boolean;
	    next_trading_session_date: string;
	    days_until_next_session: number;
	    weekend_risk_penalty_factor: number;
	    market_phase: string;
	
	    static createFrom(source: any = {}) {
	        return new DynamicMarketRegime(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.asset_class = source["asset_class"];
	        this.detected_limit_pct = source["detected_limit_pct"];
	        this.upper_limit_pct = source["upper_limit_pct"];
	        this.lower_limit_pct = source["lower_limit_pct"];
	        this.is_asymmetric_band = source["is_asymmetric_band"];
	        this.is_restricted_emergency = source["is_restricted_emergency"];
	        this.has_base_volume = source["has_base_volume"];
	        this.volume_fill_ratio = source["volume_fill_ratio"];
	        this.is_likely_closing_starved = source["is_likely_closing_starved"];
	        this.next_trading_session_date = source["next_trading_session_date"];
	        this.days_until_next_session = source["days_until_next_session"];
	        this.weekend_risk_penalty_factor = source["weekend_risk_penalty_factor"];
	        this.market_phase = source["market_phase"];
	    }
	}
	export class GoldenConfig {
	    min_trade_value: number;
	    min_buyer_power_ratio: number;
	    exclude_locked_buy_queues: boolean;
	    max_allowed_queue_ratio: number;
	    exclude_suspended: boolean;
	    exclude_hostile_institutional_dumps: boolean;
	    smart_money_weight: number;
	    fundamental_weight: number;
	    psychology_weight: number;
	    forecast_weight: number;
	    price_action_weight: number;
	    technical_weight: number;
	    buyability_weight: number;
	
	    static createFrom(source: any = {}) {
	        return new GoldenConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.min_trade_value = source["min_trade_value"];
	        this.min_buyer_power_ratio = source["min_buyer_power_ratio"];
	        this.exclude_locked_buy_queues = source["exclude_locked_buy_queues"];
	        this.max_allowed_queue_ratio = source["max_allowed_queue_ratio"];
	        this.exclude_suspended = source["exclude_suspended"];
	        this.exclude_hostile_institutional_dumps = source["exclude_hostile_institutional_dumps"];
	        this.smart_money_weight = source["smart_money_weight"];
	        this.fundamental_weight = source["fundamental_weight"];
	        this.psychology_weight = source["psychology_weight"];
	        this.forecast_weight = source["forecast_weight"];
	        this.price_action_weight = source["price_action_weight"];
	        this.technical_weight = source["technical_weight"];
	        this.buyability_weight = source["buyability_weight"];
	    }
	}
	export class OptimizationCandidate {
	    config: GoldenConfig;
	    win_rate: number;
	    average_net_return: number;
	    profit_factor: number;
	    sharpe_ratio: number;
	    max_drawdown: number;
	    fillable_success_rate: number;
	    composite_score_rank: number;
	
	    static createFrom(source: any = {}) {
	        return new OptimizationCandidate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.config = this.convertValues(source["config"], GoldenConfig);
	        this.win_rate = source["win_rate"];
	        this.average_net_return = source["average_net_return"];
	        this.profit_factor = source["profit_factor"];
	        this.sharpe_ratio = source["sharpe_ratio"];
	        this.max_drawdown = source["max_drawdown"];
	        this.fillable_success_rate = source["fillable_success_rate"];
	        this.composite_score_rank = source["composite_score_rank"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DynamicOptimizationResult {
	    // Go type: time
	    evaluated_at: any;
	    windows_tested: number;
	    objective_used: string;
	    applied_to_engine: boolean;
	    baseline_metrics: OptimizationCandidate;
	    optimal_metrics: OptimizationCandidate;
	    top_ranked_permutations: OptimizationCandidate[];
	    improvement_summary: string;
	    regime_win_rates: Record<string, number>;
	    is_simulated: boolean;
	    data_source: string;
	
	    static createFrom(source: any = {}) {
	        return new DynamicOptimizationResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.evaluated_at = this.convertValues(source["evaluated_at"], null);
	        this.windows_tested = source["windows_tested"];
	        this.objective_used = source["objective_used"];
	        this.applied_to_engine = source["applied_to_engine"];
	        this.baseline_metrics = this.convertValues(source["baseline_metrics"], OptimizationCandidate);
	        this.optimal_metrics = this.convertValues(source["optimal_metrics"], OptimizationCandidate);
	        this.top_ranked_permutations = this.convertValues(source["top_ranked_permutations"], OptimizationCandidate);
	        this.improvement_summary = source["improvement_summary"];
	        this.regime_win_rates = source["regime_win_rates"];
	        this.is_simulated = source["is_simulated"];
	        this.data_source = source["data_source"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Engine {
	
	
	    static createFrom(source: any = {}) {
	        return new Engine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}
	export class FactorBreakdown {
	    smart_money_score: number;
	    technical_score: number;
	    fundamental_score: number;
	    buyability_score: number;
	    psychology_score: number;
	    forecast_score: number;
	    institutional_safety_score: number;
	    price_action_score: number;
	
	    static createFrom(source: any = {}) {
	        return new FactorBreakdown(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.smart_money_score = source["smart_money_score"];
	        this.technical_score = source["technical_score"];
	        this.fundamental_score = source["fundamental_score"];
	        this.buyability_score = source["buyability_score"];
	        this.psychology_score = source["psychology_score"];
	        this.forecast_score = source["forecast_score"];
	        this.institutional_safety_score = source["institutional_safety_score"];
	        this.price_action_score = source["price_action_score"];
	    }
	}
	export class GoldenBacktestRequest {
	    lookback_days: number;
	    horizon_days: number;
	    initial_capital: number;
	    fee_model: backtest.FeeModel;
	
	    static createFrom(source: any = {}) {
	        return new GoldenBacktestRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lookback_days = source["lookback_days"];
	        this.horizon_days = source["horizon_days"];
	        this.initial_capital = source["initial_capital"];
	        this.fee_model = this.convertValues(source["fee_model"], backtest.FeeModel);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HistoricalPickPerformance {
	    symbol: string;
	    company_name: string;
	    market: string;
	    selection_date: string;
	    selection_price: number;
	    intrinsic_value: number;
	    margin_of_safety: number;
	    is_fillable_next_day: boolean;
	    execution_price: number;
	    price_t1: number;
	    price_t3: number;
	    price_t5: number;
	    net_return_1d: number;
	    net_return_3d: number;
	    net_return_5d: number;
	    is_win: boolean;
	
	    static createFrom(source: any = {}) {
	        return new HistoricalPickPerformance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.symbol = source["symbol"];
	        this.company_name = source["company_name"];
	        this.market = source["market"];
	        this.selection_date = source["selection_date"];
	        this.selection_price = source["selection_price"];
	        this.intrinsic_value = source["intrinsic_value"];
	        this.margin_of_safety = source["margin_of_safety"];
	        this.is_fillable_next_day = source["is_fillable_next_day"];
	        this.execution_price = source["execution_price"];
	        this.price_t1 = source["price_t1"];
	        this.price_t3 = source["price_t3"];
	        this.price_t5 = source["price_t5"];
	        this.net_return_1d = source["net_return_1d"];
	        this.net_return_3d = source["net_return_3d"];
	        this.net_return_5d = source["net_return_5d"];
	        this.is_win = source["is_win"];
	    }
	}
	export class HistoricalDayResult {
	    date: string;
	    evaluated_count: number;
	    excluded_locked_queue: number;
	    top_picks: HistoricalPickPerformance[];
	    day_benchmark_return: number;
	    day_average_return: number;
	
	    static createFrom(source: any = {}) {
	        return new HistoricalDayResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.evaluated_count = source["evaluated_count"];
	        this.excluded_locked_queue = source["excluded_locked_queue"];
	        this.top_picks = this.convertValues(source["top_picks"], HistoricalPickPerformance);
	        this.day_benchmark_return = source["day_benchmark_return"];
	        this.day_average_return = source["day_average_return"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GoldenBacktestSummary {
	    lookback_sessions: number;
	    total_picks_evaluated: number;
	    fillable_picks_count: number;
	    fillable_success_rate: number;
	    win_rate_1d: number;
	    win_rate_3d: number;
	    win_rate_5d: number;
	    average_net_return_1d: number;
	    average_net_return_3d: number;
	    average_net_return_5d: number;
	    cumulative_return_net: number;
	    benchmark_return_net: number;
	    alpha_vs_benchmark: number;
	    locked_queues_avoided: number;
	    is_simulated: boolean;
	    data_source: string;
	    sessions: HistoricalDayResult[];
	    statutory_disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new GoldenBacktestSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lookback_sessions = source["lookback_sessions"];
	        this.total_picks_evaluated = source["total_picks_evaluated"];
	        this.fillable_picks_count = source["fillable_picks_count"];
	        this.fillable_success_rate = source["fillable_success_rate"];
	        this.win_rate_1d = source["win_rate_1d"];
	        this.win_rate_3d = source["win_rate_3d"];
	        this.win_rate_5d = source["win_rate_5d"];
	        this.average_net_return_1d = source["average_net_return_1d"];
	        this.average_net_return_3d = source["average_net_return_3d"];
	        this.average_net_return_5d = source["average_net_return_5d"];
	        this.cumulative_return_net = source["cumulative_return_net"];
	        this.benchmark_return_net = source["benchmark_return_net"];
	        this.alpha_vs_benchmark = source["alpha_vs_benchmark"];
	        this.locked_queues_avoided = source["locked_queues_avoided"];
	        this.is_simulated = source["is_simulated"];
	        this.data_source = source["data_source"];
	        this.sessions = this.convertValues(source["sessions"], HistoricalDayResult);
	        this.statutory_disclaimer = source["statutory_disclaimer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class MarketTrendSnapshot {
	    // Go type: time
	    timestamp: any;
	    regime: string;
	    retail_equities_net_flow: number;
	    fixed_income_net_flow: number;
	    capital_flight_ratio: number;
	    capital_flight_severity: string;
	    total_market_trade_value: number;
	    advance_decline_ratio: number;
	    buy_to_sell_queue_ratio: number;
	    analysis_summary: string;
	    weekend_risk_factor: number;
	
	    static createFrom(source: any = {}) {
	        return new MarketTrendSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = this.convertValues(source["timestamp"], null);
	        this.regime = source["regime"];
	        this.retail_equities_net_flow = source["retail_equities_net_flow"];
	        this.fixed_income_net_flow = source["fixed_income_net_flow"];
	        this.capital_flight_ratio = source["capital_flight_ratio"];
	        this.capital_flight_severity = source["capital_flight_severity"];
	        this.total_market_trade_value = source["total_market_trade_value"];
	        this.advance_decline_ratio = source["advance_decline_ratio"];
	        this.buy_to_sell_queue_ratio = source["buy_to_sell_queue_ratio"];
	        this.analysis_summary = source["analysis_summary"];
	        this.weekend_risk_factor = source["weekend_risk_factor"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SectorGroupPicks {
	    sector: string;
	    total_evaluated: number;
	    eligible_count: number;
	    top_5: ScoredGoldenSymbol[];
	
	    static createFrom(source: any = {}) {
	        return new SectorGroupPicks(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sector = source["sector"];
	        this.total_evaluated = source["total_evaluated"];
	        this.eligible_count = source["eligible_count"];
	        this.top_5 = this.convertValues(source["top_5"], ScoredGoldenSymbol);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TrendForecastResult {
	    symbol: string;
	    company_name: string;
	    evaluation_horizon: string;
	    forecast_1d: string;
	    forecast_3d: string;
	    confidence_score: number;
	    expected_return_pct_3d: number;
	    market_alignment_factor: number;
	    catalyst_drivers: string[];
	    risk_headwinds: string[];
	    forecasting_summary: string;
	
	    static createFrom(source: any = {}) {
	        return new TrendForecastResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.symbol = source["symbol"];
	        this.company_name = source["company_name"];
	        this.evaluation_horizon = source["evaluation_horizon"];
	        this.forecast_1d = source["forecast_1d"];
	        this.forecast_3d = source["forecast_3d"];
	        this.confidence_score = source["confidence_score"];
	        this.expected_return_pct_3d = source["expected_return_pct_3d"];
	        this.market_alignment_factor = source["market_alignment_factor"];
	        this.catalyst_drivers = source["catalyst_drivers"];
	        this.risk_headwinds = source["risk_headwinds"];
	        this.forecasting_summary = source["forecasting_summary"];
	    }
	}
	export class StockPsychologyMetrics {
	    last_vs_close_spread_pct: number;
	    closing_strength_score: number;
	    fear_greed_index: number;
	    sentiment: string;
	    late_session_aggression: string;
	    fake_queue_suspected: boolean;
	    psychology_score: number;
	    psychology_insights: string[];
	
	    static createFrom(source: any = {}) {
	        return new StockPsychologyMetrics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.last_vs_close_spread_pct = source["last_vs_close_spread_pct"];
	        this.closing_strength_score = source["closing_strength_score"];
	        this.fear_greed_index = source["fear_greed_index"];
	        this.sentiment = source["sentiment"];
	        this.late_session_aggression = source["late_session_aggression"];
	        this.fake_queue_suspected = source["fake_queue_suspected"];
	        this.psychology_score = source["psychology_score"];
	        this.psychology_insights = source["psychology_insights"];
	    }
	}
	export class InstitutionalSellMetrics {
	    legal_sell_volume_pct: number;
	    legal_buy_volume_pct: number;
	    legal_net_volume: number;
	    legal_seller_power_ratio: number;
	    is_selling_at_upper_limit: boolean;
	    retail_absorption_rate: number;
	    dump_level: string;
	    penalty_discount_factor: number;
	    warning_message?: string;
	
	    static createFrom(source: any = {}) {
	        return new InstitutionalSellMetrics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.legal_sell_volume_pct = source["legal_sell_volume_pct"];
	        this.legal_buy_volume_pct = source["legal_buy_volume_pct"];
	        this.legal_net_volume = source["legal_net_volume"];
	        this.legal_seller_power_ratio = source["legal_seller_power_ratio"];
	        this.is_selling_at_upper_limit = source["is_selling_at_upper_limit"];
	        this.retail_absorption_rate = source["retail_absorption_rate"];
	        this.dump_level = source["dump_level"];
	        this.penalty_discount_factor = source["penalty_discount_factor"];
	        this.warning_message = source["warning_message"];
	    }
	}
	export class ScoredGoldenSymbol {
	    rank: number;
	    symbol: string;
	    ins_code: string;
	    company_name: string;
	    market: string;
	    market_board: string;
	    sector_name: string;
	    last_price: number;
	    price_change_pct: number;
	    value: number;
	    buyer_power_ratio: number;
	    composite_score: number;
	    factors: FactorBreakdown;
	    buyability_status: string;
	    execution_prob: number;
	    regime: DynamicMarketRegime;
	    intrinsic_value: number;
	    margin_of_safety: number;
	    piotroski_score: number;
	    why_selected: string[];
	    risk_notes?: string[];
	    institutional: InstitutionalSellMetrics;
	    psychology: StockPsychologyMetrics;
	    forecast: TrendForecastResult;
	    bottom_reversal: BottomReversalMetrics;
	    price_action: PriceActionMetrics;
	
	    static createFrom(source: any = {}) {
	        return new ScoredGoldenSymbol(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rank = source["rank"];
	        this.symbol = source["symbol"];
	        this.ins_code = source["ins_code"];
	        this.company_name = source["company_name"];
	        this.market = source["market"];
	        this.market_board = source["market_board"];
	        this.sector_name = source["sector_name"];
	        this.last_price = source["last_price"];
	        this.price_change_pct = source["price_change_pct"];
	        this.value = source["value"];
	        this.buyer_power_ratio = source["buyer_power_ratio"];
	        this.composite_score = source["composite_score"];
	        this.factors = this.convertValues(source["factors"], FactorBreakdown);
	        this.buyability_status = source["buyability_status"];
	        this.execution_prob = source["execution_prob"];
	        this.regime = this.convertValues(source["regime"], DynamicMarketRegime);
	        this.intrinsic_value = source["intrinsic_value"];
	        this.margin_of_safety = source["margin_of_safety"];
	        this.piotroski_score = source["piotroski_score"];
	        this.why_selected = source["why_selected"];
	        this.risk_notes = source["risk_notes"];
	        this.institutional = this.convertValues(source["institutional"], InstitutionalSellMetrics);
	        this.psychology = this.convertValues(source["psychology"], StockPsychologyMetrics);
	        this.forecast = this.convertValues(source["forecast"], TrendForecastResult);
	        this.bottom_reversal = this.convertValues(source["bottom_reversal"], BottomReversalMetrics);
	        this.price_action = this.convertValues(source["price_action"], PriceActionMetrics);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MarketGroupPicks {
	    market: string;
	    total_evaluated: number;
	    eligible_count: number;
	    top_5: ScoredGoldenSymbol[];
	
	    static createFrom(source: any = {}) {
	        return new MarketGroupPicks(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.market = source["market"];
	        this.total_evaluated = source["total_evaluated"];
	        this.eligible_count = source["eligible_count"];
	        this.top_5 = this.convertValues(source["top_5"], ScoredGoldenSymbol);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GoldenScreenResult {
	    // Go type: time
	    evaluated_at: any;
	    total_universe_count: number;
	    excluded_suspended: number;
	    excluded_locked_queue: number;
	    excluded_low_liquidity: number;
	    excluded_institutional_dump: number;
	    market_categories: Record<string, MarketGroupPicks>;
	    sector_categories: Record<string, SectorGroupPicks>;
	    final_golden_5: ScoredGoldenSymbol[];
	    bottom_reversal_picks: ScoredGoldenSymbol[];
	    market_trend: MarketTrendSnapshot;
	    statutory_disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new GoldenScreenResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.evaluated_at = this.convertValues(source["evaluated_at"], null);
	        this.total_universe_count = source["total_universe_count"];
	        this.excluded_suspended = source["excluded_suspended"];
	        this.excluded_locked_queue = source["excluded_locked_queue"];
	        this.excluded_low_liquidity = source["excluded_low_liquidity"];
	        this.excluded_institutional_dump = source["excluded_institutional_dump"];
	        this.market_categories = this.convertValues(source["market_categories"], MarketGroupPicks, true);
	        this.sector_categories = this.convertValues(source["sector_categories"], SectorGroupPicks, true);
	        this.final_golden_5 = this.convertValues(source["final_golden_5"], ScoredGoldenSymbol);
	        this.bottom_reversal_picks = this.convertValues(source["bottom_reversal_picks"], ScoredGoldenSymbol);
	        this.market_trend = this.convertValues(source["market_trend"], MarketTrendSnapshot);
	        this.statutory_disclaimer = source["statutory_disclaimer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class OrderBookSummary {
	    best_bid_price: number;
	    best_bid_volume: number;
	    best_bid_order_count: number;
	    best_ask_price: number;
	    best_ask_volume: number;
	    best_ask_order_count: number;
	    total_bid_volume: number;
	    total_ask_volume: number;
	
	    static createFrom(source: any = {}) {
	        return new OrderBookSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.best_bid_price = source["best_bid_price"];
	        this.best_bid_volume = source["best_bid_volume"];
	        this.best_bid_order_count = source["best_bid_order_count"];
	        this.best_ask_price = source["best_ask_price"];
	        this.best_ask_volume = source["best_ask_volume"];
	        this.best_ask_order_count = source["best_ask_order_count"];
	        this.total_bid_volume = source["total_bid_volume"];
	        this.total_ask_volume = source["total_ask_volume"];
	    }
	}
	export class QueueMetrics {
	    is_at_upper_limit: boolean;
	    is_at_lower_limit: boolean;
	    permitted_min_price: number;
	    permitted_max_price: number;
	    base_volume: number;
	    order_book: OrderBookSummary;
	    queue_imbalance_ratio: number;
	    execution_probability: number;
	    status: string;
	    rejection_reason?: string;
	
	    static createFrom(source: any = {}) {
	        return new QueueMetrics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.is_at_upper_limit = source["is_at_upper_limit"];
	        this.is_at_lower_limit = source["is_at_lower_limit"];
	        this.permitted_min_price = source["permitted_min_price"];
	        this.permitted_max_price = source["permitted_max_price"];
	        this.base_volume = source["base_volume"];
	        this.order_book = this.convertValues(source["order_book"], OrderBookSummary);
	        this.queue_imbalance_ratio = source["queue_imbalance_ratio"];
	        this.execution_probability = source["execution_probability"];
	        this.status = source["status"];
	        this.rejection_reason = source["rejection_reason"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GoldenSymbolInput {
	    symbol: string;
	    ins_code: string;
	    company_name: string;
	    market: string;
	    market_board: string;
	    sector_name: string;
	    status: string;
	    is_suspended: boolean;
	    last_price: number;
	    close_price: number;
	    yesterday_price: number;
	    price_change_pct: number;
	    close_change_pct: number;
	    volume: number;
	    value: number;
	    trades_count: number;
	    queue: QueueMetrics;
	    open_price: number;
	    high_price: number;
	    low_price: number;
	    recent_candles?: technical.Candle[];
	    buyer_power_ratio: number;
	    individual_net_vol: number;
	    volume_ratio: number;
	    rsi_14: number;
	    macd_hist: number;
	    pe_ratio: number;
	    roe_pct: number;
	    eps: number;
	    book_value_per_share: number;
	    piotroski_score: number;
	    operating_cash_flow: number;
	    net_income: number;
	    p_nav_ratio: number;
	    legal_buy_volume: number;
	    legal_sell_volume: number;
	    legal_buy_count: number;
	    legal_sell_count: number;
	
	    static createFrom(source: any = {}) {
	        return new GoldenSymbolInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.symbol = source["symbol"];
	        this.ins_code = source["ins_code"];
	        this.company_name = source["company_name"];
	        this.market = source["market"];
	        this.market_board = source["market_board"];
	        this.sector_name = source["sector_name"];
	        this.status = source["status"];
	        this.is_suspended = source["is_suspended"];
	        this.last_price = source["last_price"];
	        this.close_price = source["close_price"];
	        this.yesterday_price = source["yesterday_price"];
	        this.price_change_pct = source["price_change_pct"];
	        this.close_change_pct = source["close_change_pct"];
	        this.volume = source["volume"];
	        this.value = source["value"];
	        this.trades_count = source["trades_count"];
	        this.queue = this.convertValues(source["queue"], QueueMetrics);
	        this.open_price = source["open_price"];
	        this.high_price = source["high_price"];
	        this.low_price = source["low_price"];
	        this.recent_candles = this.convertValues(source["recent_candles"], technical.Candle);
	        this.buyer_power_ratio = source["buyer_power_ratio"];
	        this.individual_net_vol = source["individual_net_vol"];
	        this.volume_ratio = source["volume_ratio"];
	        this.rsi_14 = source["rsi_14"];
	        this.macd_hist = source["macd_hist"];
	        this.pe_ratio = source["pe_ratio"];
	        this.roe_pct = source["roe_pct"];
	        this.eps = source["eps"];
	        this.book_value_per_share = source["book_value_per_share"];
	        this.piotroski_score = source["piotroski_score"];
	        this.operating_cash_flow = source["operating_cash_flow"];
	        this.net_income = source["net_income"];
	        this.p_nav_ratio = source["p_nav_ratio"];
	        this.legal_buy_volume = source["legal_buy_volume"];
	        this.legal_sell_volume = source["legal_sell_volume"];
	        this.legal_buy_count = source["legal_buy_count"];
	        this.legal_sell_count = source["legal_sell_count"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	
	
	export class OptimizationReport {
	    total_windows_evaluated: number;
	    historical_span_years: number;
	    total_permutations: number;
	    baseline_metrics: OptimizationCandidate;
	    optimal_metrics: OptimizationCandidate;
	    top_parameter_sets: OptimizationCandidate[];
	    regime_performance: Record<string, number>;
	    is_simulated: boolean;
	    data_source: string;
	    statutory_disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new OptimizationReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total_windows_evaluated = source["total_windows_evaluated"];
	        this.historical_span_years = source["historical_span_years"];
	        this.total_permutations = source["total_permutations"];
	        this.baseline_metrics = this.convertValues(source["baseline_metrics"], OptimizationCandidate);
	        this.optimal_metrics = this.convertValues(source["optimal_metrics"], OptimizationCandidate);
	        this.top_parameter_sets = this.convertValues(source["top_parameter_sets"], OptimizationCandidate);
	        this.regime_performance = source["regime_performance"];
	        this.is_simulated = source["is_simulated"];
	        this.data_source = source["data_source"];
	        this.statutory_disclaimer = source["statutory_disclaimer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class OptimizationRequest {
	    lookback_windows: number;
	    target_objective: string;
	    custom_initial_config?: GoldenConfig;
	    auto_apply_to_engine: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OptimizationRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lookback_windows = source["lookback_windows"];
	        this.target_objective = source["target_objective"];
	        this.custom_initial_config = this.convertValues(source["custom_initial_config"], GoldenConfig);
	        this.auto_apply_to_engine = source["auto_apply_to_engine"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	
	

}

export namespace ideaminer {
	
	export class Crawler {
	
	
	    static createFrom(source: any = {}) {
	        return new Crawler(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}
	export class EmbeddingSample {
	    text_a: string;
	    text_b: string;
	    similarity: number;
	    is_semantic: boolean;
	
	    static createFrom(source: any = {}) {
	        return new EmbeddingSample(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text_a = source["text_a"];
	        this.text_b = source["text_b"];
	        this.similarity = source["similarity"];
	        this.is_semantic = source["is_semantic"];
	    }
	}
	export class EmbeddingBenchmarkResult {
	    model_name: string;
	    language: string;
	    domain_corpus: string;
	    cosine_precision: number;
	    negative_control_sep: number;
	    evaluated_pairs_count: number;
	    sample_benchmarks: EmbeddingSample[];
	    is_qualified: boolean;
	    statutory_disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new EmbeddingBenchmarkResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.model_name = source["model_name"];
	        this.language = source["language"];
	        this.domain_corpus = source["domain_corpus"];
	        this.cosine_precision = source["cosine_precision"];
	        this.negative_control_sep = source["negative_control_sep"];
	        this.evaluated_pairs_count = source["evaluated_pairs_count"];
	        this.sample_benchmarks = this.convertValues(source["sample_benchmarks"], EmbeddingSample);
	        this.is_qualified = source["is_qualified"];
	        this.statutory_disclaimer = source["statutory_disclaimer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class IdeaSource {
	    id: string;
	    name: string;
	    url: string;
	    fallback_urls?: string[];
	    category: string;
	    // Go type: time
	    last_crawled: any;
	    is_active: boolean;
	    robots_ok: boolean;
	
	    static createFrom(source: any = {}) {
	        return new IdeaSource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.fallback_urls = source["fallback_urls"];
	        this.category = source["category"];
	        this.last_crawled = this.convertValues(source["last_crawled"], null);
	        this.is_active = source["is_active"];
	        this.robots_ok = source["robots_ok"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MineIdeasRequest {
	    source_ids?: string[];
	    max_items: number;
	    sector?: string;
	
	    static createFrom(source: any = {}) {
	        return new MineIdeasRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source_ids = source["source_ids"];
	        this.max_items = source["max_items"];
	        this.sector = source["sector"];
	    }
	}
	export class MinedIdea {
	    id: string;
	    source_article_id: string;
	    original_headline: string;
	    suggested_title: string;
	    rationale: string;
	    target_sector: string;
	    formula_ast_json: string;
	    required_features: string[];
	    confidence_score: number;
	    injection_flagged: boolean;
	    // Go type: time
	    mined_at: any;
	
	    static createFrom(source: any = {}) {
	        return new MinedIdea(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.source_article_id = source["source_article_id"];
	        this.original_headline = source["original_headline"];
	        this.suggested_title = source["suggested_title"];
	        this.rationale = source["rationale"];
	        this.target_sector = source["target_sector"];
	        this.formula_ast_json = source["formula_ast_json"];
	        this.required_features = source["required_features"];
	        this.confidence_score = source["confidence_score"];
	        this.injection_flagged = source["injection_flagged"];
	        this.mined_at = this.convertValues(source["mined_at"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MinedIdeasResult {
	    ideas: MinedIdea[];
	    processed_articles: number;
	    neutralized_attacks: number;
	    embedding_score: number;
	    statutory_disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new MinedIdeasResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ideas = this.convertValues(source["ideas"], MinedIdea);
	        this.processed_articles = source["processed_articles"];
	        this.neutralized_attacks = source["neutralized_attacks"];
	        this.embedding_score = source["embedding_score"];
	        this.statutory_disclaimer = source["statutory_disclaimer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace llm {
	
	export class AskRequest {
	    prompt: string;
	    system_prompt?: string;
	    use_model: string;
	    model_override?: string;
	    verify_numbers: boolean;
	    allowed_numbers?: number[];
	
	    static createFrom(source: any = {}) {
	        return new AskRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.prompt = source["prompt"];
	        this.system_prompt = source["system_prompt"];
	        this.use_model = source["use_model"];
	        this.model_override = source["model_override"];
	        this.verify_numbers = source["verify_numbers"];
	        this.allowed_numbers = source["allowed_numbers"];
	    }
	}
	export class FactualMismatch {
	    number: number;
	    context: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new FactualMismatch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.number = source["number"];
	        this.context = source["context"];
	        this.message = source["message"];
	    }
	}
	export class AskResponse {
	    content: string;
	    reasoning_content: string;
	    model_used: string;
	    warnings: string[];
	    mismatches: FactualMismatch[];
	    statutory_disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new AskResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.content = source["content"];
	        this.reasoning_content = source["reasoning_content"];
	        this.model_used = source["model_used"];
	        this.warnings = source["warnings"];
	        this.mismatches = this.convertValues(source["mismatches"], FactualMismatch);
	        this.statutory_disclaimer = source["statutory_disclaimer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Assistant {
	
	
	    static createFrom(source: any = {}) {
	        return new Assistant(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}
	
	export class LMStudioSettings {
	    base_url: string;
	    chat_model: string;
	    research_model: string;
	    timeout_seconds: number;
	    temperature: number;
	    max_tokens: number;
	
	    static createFrom(source: any = {}) {
	        return new LMStudioSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.base_url = source["base_url"];
	        this.chat_model = source["chat_model"];
	        this.research_model = source["research_model"];
	        this.timeout_seconds = source["timeout_seconds"];
	        this.temperature = source["temperature"];
	        this.max_tokens = source["max_tokens"];
	    }
	}
	export class LMStudioStatus {
	    reachable: boolean;
	    base_url: string;
	    loaded_models: string[];
	    active_chat_model: string;
	    active_research_model: string;
	    latency_ms: number;
	    // Go type: time
	    checked_at: any;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new LMStudioStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.reachable = source["reachable"];
	        this.base_url = source["base_url"];
	        this.loaded_models = source["loaded_models"];
	        this.active_chat_model = source["active_chat_model"];
	        this.active_research_model = source["active_research_model"];
	        this.latency_ms = source["latency_ms"];
	        this.checked_at = this.convertValues(source["checked_at"], null);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SettingsStore {
	
	
	    static createFrom(source: any = {}) {
	        return new SettingsStore(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}

}

export namespace macro {
	
	export class MacroIndicator {
	    id: string;
	    name: string;
	    category: string;
	    unit: string;
	    value: number;
	    previous_value: number;
	    change_pct: number;
	    // Go type: time
	    published_at: any;
	    trading_session_effective: string;
	    source: string;
	    is_available: boolean;
	    is_stale: boolean;
	    feature_candidate_key: string;
	    notes?: string;
	
	    static createFrom(source: any = {}) {
	        return new MacroIndicator(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.category = source["category"];
	        this.unit = source["unit"];
	        this.value = source["value"];
	        this.previous_value = source["previous_value"];
	        this.change_pct = source["change_pct"];
	        this.published_at = this.convertValues(source["published_at"], null);
	        this.trading_session_effective = source["trading_session_effective"];
	        this.source = source["source"];
	        this.is_available = source["is_available"];
	        this.is_stale = source["is_stale"];
	        this.feature_candidate_key = source["feature_candidate_key"];
	        this.notes = source["notes"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MacroSeriesPoint {
	    date: string;
	    value: number;
	    change_pct: number;
	
	    static createFrom(source: any = {}) {
	        return new MacroSeriesPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.value = source["value"];
	        this.change_pct = source["change_pct"];
	    }
	}
	export class MacroSeries {
	    indicator_id: string;
	    name: string;
	    unit: string;
	    points: MacroSeriesPoint[];
	
	    static createFrom(source: any = {}) {
	        return new MacroSeries(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.indicator_id = source["indicator_id"];
	        this.name = source["name"];
	        this.unit = source["unit"];
	        this.points = this.convertValues(source["points"], MacroSeriesPoint);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class MacroSnapshot {
	    // Go type: time
	    as_of: any;
	    indicators: MacroIndicator[];
	    candidate_feature_keys: string[];
	    statutory_disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new MacroSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.as_of = this.convertValues(source["as_of"], null);
	        this.indicators = this.convertValues(source["indicators"], MacroIndicator);
	        this.candidate_feature_keys = source["candidate_feature_keys"];
	        this.statutory_disclaimer = source["statutory_disclaimer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace research {
	
	export class BaselineStrategyMeta {
	    id: string;
	    name: string;
	    type: string;
	    description: string;
	    test_sharpe: number;
	    test_return: number;
	    alpha_spread: number;
	    alpha_return_spread: number;
	    is_estimated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BaselineStrategyMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.description = source["description"];
	        this.test_sharpe = source["test_sharpe"];
	        this.test_return = source["test_return"];
	        this.alpha_spread = source["alpha_spread"];
	        this.alpha_return_spread = source["alpha_return_spread"];
	        this.is_estimated = source["is_estimated"];
	    }
	}
	export class ResearchHypothesis {
	    id: string;
	    title: string;
	    rationale: string;
	    target_sector: string;
	    required_features: string[];
	    formula_ast_json: string;
	    parameters: Record<string, number>;
	    proposed_by: string;
	    // Go type: time
	    created_at: any;
	    owner_approved: boolean;
	    // Go type: time
	    approved_at?: any;
	
	    static createFrom(source: any = {}) {
	        return new ResearchHypothesis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.rationale = source["rationale"];
	        this.target_sector = source["target_sector"];
	        this.required_features = source["required_features"];
	        this.formula_ast_json = source["formula_ast_json"];
	        this.parameters = source["parameters"];
	        this.proposed_by = source["proposed_by"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.owner_approved = source["owner_approved"];
	        this.approved_at = this.convertValues(source["approved_at"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WalkForwardConfig {
	    train_window_days: number;
	    test_window_days: number;
	    step_days: number;
	    fee_model: backtest.FeeModel;
	    initial_capital: number;
	    max_positions: number;
	
	    static createFrom(source: any = {}) {
	        return new WalkForwardConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.train_window_days = source["train_window_days"];
	        this.test_window_days = source["test_window_days"];
	        this.step_days = source["step_days"];
	        this.fee_model = this.convertValues(source["fee_model"], backtest.FeeModel);
	        this.initial_capital = source["initial_capital"];
	        this.max_positions = source["max_positions"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WalkForwardWindowResult {
	    window_index: number;
	    train_start_date: string;
	    train_end_date: string;
	    test_start_date: string;
	    test_end_date: string;
	    train_metrics: backtest.PerformanceMetrics;
	    test_metrics: backtest.PerformanceMetrics;
	    degradation_ratio: number;
	    out_sample_return_pct: number;
	    benchmark_return_pct: number;
	    excess_return_pct: number;
	
	    static createFrom(source: any = {}) {
	        return new WalkForwardWindowResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.window_index = source["window_index"];
	        this.train_start_date = source["train_start_date"];
	        this.train_end_date = source["train_end_date"];
	        this.test_start_date = source["test_start_date"];
	        this.test_end_date = source["test_end_date"];
	        this.train_metrics = this.convertValues(source["train_metrics"], backtest.PerformanceMetrics);
	        this.test_metrics = this.convertValues(source["test_metrics"], backtest.PerformanceMetrics);
	        this.degradation_ratio = source["degradation_ratio"];
	        this.out_sample_return_pct = source["out_sample_return_pct"];
	        this.benchmark_return_pct = source["benchmark_return_pct"];
	        this.excess_return_pct = source["excess_return_pct"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WalkForwardResult {
	    hypothesis_id: string;
	    hypothesis_title: string;
	    config: WalkForwardConfig;
	    windows: WalkForwardWindowResult[];
	    overall_train_sharpe: number;
	    overall_test_sharpe: number;
	    overall_test_return_pct: number;
	    overall_benchmark_return_pct: number;
	    overall_excess_return_pct: number;
	    efficiency_ratio: number;
	    stability_score: number;
	    overfitting_risk: string;
	    drift_warning: boolean;
	    statutory_disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new WalkForwardResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hypothesis_id = source["hypothesis_id"];
	        this.hypothesis_title = source["hypothesis_title"];
	        this.config = this.convertValues(source["config"], WalkForwardConfig);
	        this.windows = this.convertValues(source["windows"], WalkForwardWindowResult);
	        this.overall_train_sharpe = source["overall_train_sharpe"];
	        this.overall_test_sharpe = source["overall_test_sharpe"];
	        this.overall_test_return_pct = source["overall_test_return_pct"];
	        this.overall_benchmark_return_pct = source["overall_benchmark_return_pct"];
	        this.overall_excess_return_pct = source["overall_excess_return_pct"];
	        this.efficiency_ratio = source["efficiency_ratio"];
	        this.stability_score = source["stability_score"];
	        this.overfitting_risk = source["overfitting_risk"];
	        this.drift_warning = source["drift_warning"];
	        this.statutory_disclaimer = source["statutory_disclaimer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace screener {
	
	export class ExcludedSymbol {
	    symbol: string;
	    company_name?: string;
	    reasons: string[];
	
	    static createFrom(source: any = {}) {
	        return new ExcludedSymbol(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.symbol = source["symbol"];
	        this.company_name = source["company_name"];
	        this.reasons = source["reasons"];
	    }
	}
	export class FactorScoreDetail {
	    field: string;
	    raw_value: number;
	    normalized: number;
	    weight: number;
	    weighted_score: number;
	    higher_is_better: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FactorScoreDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.field = source["field"];
	        this.raw_value = source["raw_value"];
	        this.normalized = source["normalized"];
	        this.weight = source["weight"];
	        this.weighted_score = source["weighted_score"];
	        this.higher_is_better = source["higher_is_better"];
	    }
	}
	export class FilterCriterion {
	    field: string;
	    operator: string;
	    value: number;
	    value2?: number;
	    string_value?: string;
	
	    static createFrom(source: any = {}) {
	        return new FilterCriterion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.field = source["field"];
	        this.operator = source["operator"];
	        this.value = source["value"];
	        this.value2 = source["value2"];
	        this.string_value = source["string_value"];
	    }
	}
	export class RankingFactor {
	    field: string;
	    weight: number;
	    higher_is_better: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RankingFactor(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.field = source["field"];
	        this.weight = source["weight"];
	        this.higher_is_better = source["higher_is_better"];
	    }
	}
	export class ScreenerConfig {
	    name: string;
	    description?: string;
	    filters: FilterCriterion[];
	    ranking: RankingFactor[];
	    exclude_suspended: boolean;
	    exclude_locked_queues: boolean;
	    min_trade_value: number;
	
	    static createFrom(source: any = {}) {
	        return new ScreenerConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.filters = this.convertValues(source["filters"], FilterCriterion);
	        this.ranking = this.convertValues(source["ranking"], RankingFactor);
	        this.exclude_suspended = source["exclude_suspended"];
	        this.exclude_locked_queues = source["exclude_locked_queues"];
	        this.min_trade_value = source["min_trade_value"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Preset {
	    id: string;
	    name: string;
	    description: string;
	    config: ScreenerConfig;
	    is_builtin: boolean;
	    // Go type: time
	    created_at: any;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new Preset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.config = this.convertValues(source["config"], ScreenerConfig);
	        this.is_builtin = source["is_builtin"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.updated_at = this.convertValues(source["updated_at"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PresetStore {
	
	
	    static createFrom(source: any = {}) {
	        return new PresetStore(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}
	export class RankedSymbol {
	    rank: number;
	    symbol: string;
	    ins_code: string;
	    company_name: string;
	    status: string;
	    last_price: number;
	    price_change_pct: number;
	    trade_value: number;
	    composite_score: number;
	    factor_scores: Record<string, FactorScoreDetail>;
	    raw_metrics: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new RankedSymbol(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rank = source["rank"];
	        this.symbol = source["symbol"];
	        this.ins_code = source["ins_code"];
	        this.company_name = source["company_name"];
	        this.status = source["status"];
	        this.last_price = source["last_price"];
	        this.price_change_pct = source["price_change_pct"];
	        this.trade_value = source["trade_value"];
	        this.composite_score = source["composite_score"];
	        this.factor_scores = this.convertValues(source["factor_scores"], FactorScoreDetail, true);
	        this.raw_metrics = source["raw_metrics"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SymbolData {
	    symbol: string;
	    ins_code: string;
	    company_name: string;
	    status: string;
	    is_suspended: boolean;
	    is_locked_queue: boolean;
	    last_price: number;
	    close_price: number;
	    yesterday_price: number;
	    price_change_pct: number;
	    close_change_pct: number;
	    volume: number;
	    value: number;
	    trades_count: number;
	    metrics: Record<string, number>;
	    string_metrics: Record<string, string>;
	    missing_or_warmup: string[];
	
	    static createFrom(source: any = {}) {
	        return new SymbolData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.symbol = source["symbol"];
	        this.ins_code = source["ins_code"];
	        this.company_name = source["company_name"];
	        this.status = source["status"];
	        this.is_suspended = source["is_suspended"];
	        this.is_locked_queue = source["is_locked_queue"];
	        this.last_price = source["last_price"];
	        this.close_price = source["close_price"];
	        this.yesterday_price = source["yesterday_price"];
	        this.price_change_pct = source["price_change_pct"];
	        this.close_change_pct = source["close_change_pct"];
	        this.volume = source["volume"];
	        this.value = source["value"];
	        this.trades_count = source["trades_count"];
	        this.metrics = source["metrics"];
	        this.string_metrics = source["string_metrics"];
	        this.missing_or_warmup = source["missing_or_warmup"];
	    }
	}
	export class ScreenRequest {
	    config: ScreenerConfig;
	    universe?: SymbolData[];
	
	    static createFrom(source: any = {}) {
	        return new ScreenRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.config = this.convertValues(source["config"], ScreenerConfig);
	        this.universe = this.convertValues(source["universe"], SymbolData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ScreeningResult {
	    // Go type: time
	    timestamp: any;
	    total_universe_count: number;
	    passed_count: number;
	    excluded_count: number;
	    results: RankedSymbol[];
	    excluded: ExcludedSymbol[];
	    config_used: ScreenerConfig;
	    statutory_disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new ScreeningResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = this.convertValues(source["timestamp"], null);
	        this.total_universe_count = source["total_universe_count"];
	        this.passed_count = source["passed_count"];
	        this.excluded_count = source["excluded_count"];
	        this.results = this.convertValues(source["results"], RankedSymbol);
	        this.excluded = this.convertValues(source["excluded"], ExcludedSymbol);
	        this.config_used = this.convertValues(source["config_used"], ScreenerConfig);
	        this.statutory_disclaimer = source["statutory_disclaimer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace technical {
	
	export class BarAnalysis {
	    date: string;
	    date_shamsi: string;
	    close: number;
	    price_change_percent?: number;
	    sma?: Record<string, number>;
	    ema?: Record<string, number>;
	    rsi?: number;
	    macd?: MACDValue;
	    bollinger_bands?: BollingerValue;
	    atr?: number;
	    volume?: VolumeAnalysis;
	
	    static createFrom(source: any = {}) {
	        return new BarAnalysis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.date_shamsi = source["date_shamsi"];
	        this.close = source["close"];
	        this.price_change_percent = source["price_change_percent"];
	        this.sma = source["sma"];
	        this.ema = source["ema"];
	        this.rsi = source["rsi"];
	        this.macd = this.convertValues(source["macd"], MACDValue);
	        this.bollinger_bands = this.convertValues(source["bollinger_bands"], BollingerValue);
	        this.atr = source["atr"];
	        this.volume = this.convertValues(source["volume"], VolumeAnalysis);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class VolumeAnalysis {
	    current_volume: number;
	    average_volume?: number;
	    volume_ratio?: number;
	
	    static createFrom(source: any = {}) {
	        return new VolumeAnalysis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.current_volume = source["current_volume"];
	        this.average_volume = source["average_volume"];
	        this.volume_ratio = source["volume_ratio"];
	    }
	}
	export class BollingerValue {
	    upper?: number;
	    middle?: number;
	    lower?: number;
	    bandwidth?: number;
	    percent_b?: number;
	
	    static createFrom(source: any = {}) {
	        return new BollingerValue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.upper = source["upper"];
	        this.middle = source["middle"];
	        this.lower = source["lower"];
	        this.bandwidth = source["bandwidth"];
	        this.percent_b = source["percent_b"];
	    }
	}
	export class MACDValue {
	    macd?: number;
	    signal?: number;
	    histogram?: number;
	
	    static createFrom(source: any = {}) {
	        return new MACDValue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.macd = source["macd"];
	        this.signal = source["signal"];
	        this.histogram = source["histogram"];
	    }
	}
	export class float64 {
	
	
	    static createFrom(source: any = {}) {
	        return new float64(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}
	export class LatestSummary {
	    date: string;
	    date_shamsi: string;
	    close: number;
	    price_change_percent?: number;
	    sma: Record<string, number>;
	    ema: Record<string, number>;
	    rsi?: number;
	    macd?: MACDValue;
	    bollinger_bands?: BollingerValue;
	    atr?: number;
	    volume?: VolumeAnalysis;
	
	    static createFrom(source: any = {}) {
	        return new LatestSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.date_shamsi = source["date_shamsi"];
	        this.close = source["close"];
	        this.price_change_percent = source["price_change_percent"];
	        this.sma = source["sma"];
	        this.ema = source["ema"];
	        this.rsi = source["rsi"];
	        this.macd = this.convertValues(source["macd"], MACDValue);
	        this.bollinger_bands = this.convertValues(source["bollinger_bands"], BollingerValue);
	        this.atr = source["atr"];
	        this.volume = this.convertValues(source["volume"], VolumeAnalysis);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class IndicatorConfig {
	    sma_periods: number[];
	    ema_periods: number[];
	    rsi_period: number;
	    macd_fast: number;
	    macd_slow: number;
	    macd_signal: number;
	    bb_period: number;
	    bb_std_dev_mult: number;
	    atr_period: number;
	    volume_sma_period: number;
	    price_source: string;
	
	    static createFrom(source: any = {}) {
	        return new IndicatorConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sma_periods = source["sma_periods"];
	        this.ema_periods = source["ema_periods"];
	        this.rsi_period = source["rsi_period"];
	        this.macd_fast = source["macd_fast"];
	        this.macd_slow = source["macd_slow"];
	        this.macd_signal = source["macd_signal"];
	        this.bb_period = source["bb_period"];
	        this.bb_std_dev_mult = source["bb_std_dev_mult"];
	        this.atr_period = source["atr_period"];
	        this.volume_sma_period = source["volume_sma_period"];
	        this.price_source = source["price_source"];
	    }
	}
	export class AnalysisResult {
	    symbol: string;
	    ins_code: string;
	    candle_count: number;
	    is_adjusted: boolean;
	    price_source_used: string;
	    config_used: IndicatorConfig;
	    latest: LatestSummary;
	    recent_series: BarAnalysis[];
	    warmup_notes?: string[];
	    disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new AnalysisResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.symbol = source["symbol"];
	        this.ins_code = source["ins_code"];
	        this.candle_count = source["candle_count"];
	        this.is_adjusted = source["is_adjusted"];
	        this.price_source_used = source["price_source_used"];
	        this.config_used = this.convertValues(source["config_used"], IndicatorConfig);
	        this.latest = this.convertValues(source["latest"], LatestSummary);
	        this.recent_series = this.convertValues(source["recent_series"], BarAnalysis);
	        this.warmup_notes = source["warmup_notes"];
	        this.disclaimer = source["disclaimer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class Candle {
	    date: string;
	    date_shamsi: string;
	    date_raw: number;
	    open: number;
	    high: number;
	    low: number;
	    close: number;
	    last_trade: number;
	    yesterday_price: number;
	    volume: number;
	    value: number;
	
	    static createFrom(source: any = {}) {
	        return new Candle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.date_shamsi = source["date_shamsi"];
	        this.date_raw = source["date_raw"];
	        this.open = source["open"];
	        this.high = source["high"];
	        this.low = source["low"];
	        this.close = source["close"];
	        this.last_trade = source["last_trade"];
	        this.yesterday_price = source["yesterday_price"];
	        this.volume = source["volume"];
	        this.value = source["value"];
	    }
	}
	
	
	

}

export namespace tsetmc {
	
	export class ClientTypeBreakdown {
	    buy_volume: number;
	    buy_count: number;
	    sell_volume: number;
	    sell_count: number;
	    net_volume: number;
	    per_capita_buy?: number;
	    per_capita_sell?: number;
	
	    static createFrom(source: any = {}) {
	        return new ClientTypeBreakdown(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.buy_volume = source["buy_volume"];
	        this.buy_count = source["buy_count"];
	        this.sell_volume = source["sell_volume"];
	        this.sell_count = source["sell_count"];
	        this.net_volume = source["net_volume"];
	        this.per_capita_buy = source["per_capita_buy"];
	        this.per_capita_sell = source["per_capita_sell"];
	    }
	}
	export class MetaInfo {
	    source: string;
	    fetched_at: string;
	    market_date?: string;
	    market_time?: string;
	    is_cached: boolean;
	    cache_age_seconds: number;
	    price_unit: string;
	    volume_unit: string;
	    value_unit: string;
	    data_warning?: string;
	
	    static createFrom(source: any = {}) {
	        return new MetaInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.fetched_at = source["fetched_at"];
	        this.market_date = source["market_date"];
	        this.market_time = source["market_time"];
	        this.is_cached = source["is_cached"];
	        this.cache_age_seconds = source["cache_age_seconds"];
	        this.price_unit = source["price_unit"];
	        this.volume_unit = source["volume_unit"];
	        this.value_unit = source["value_unit"];
	        this.data_warning = source["data_warning"];
	    }
	}
	export class ClientTypeOutput {
	    ins_code: string;
	    symbol: string;
	    individual: ClientTypeBreakdown;
	    institutional: ClientTypeBreakdown;
	    buyer_power_ratio?: number;
	    ownership_flow?: string;
	    meta: MetaInfo;
	
	    static createFrom(source: any = {}) {
	        return new ClientTypeOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ins_code = source["ins_code"];
	        this.symbol = source["symbol"];
	        this.individual = this.convertValues(source["individual"], ClientTypeBreakdown);
	        this.institutional = this.convertValues(source["institutional"], ClientTypeBreakdown);
	        this.buyer_power_ratio = source["buyer_power_ratio"];
	        this.ownership_flow = source["ownership_flow"];
	        this.meta = this.convertValues(source["meta"], MetaInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class FundamentalIndicators {
	    eps?: number;
	    eps_raw?: string;
	    sector_pe?: number;
	    psr?: number;
	
	    static createFrom(source: any = {}) {
	        return new FundamentalIndicators(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.eps = source["eps"];
	        this.eps_raw = source["eps_raw"];
	        this.sector_pe = source["sector_pe"];
	        this.psr = source["psr"];
	    }
	}
	export class HistoryDailyRecord {
	    date_shamsi: string;
	    date_gregorian: string;
	    date_raw: number;
	    closing_price: number;
	    last_trade_price: number;
	    first_price: number;
	    yesterday_price: number;
	    min_price: number;
	    max_price: number;
	    price_change: number;
	    price_change_percent: number;
	    trade_volume: number;
	    trade_value: number;
	    trade_count: number;
	
	    static createFrom(source: any = {}) {
	        return new HistoryDailyRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date_shamsi = source["date_shamsi"];
	        this.date_gregorian = source["date_gregorian"];
	        this.date_raw = source["date_raw"];
	        this.closing_price = source["closing_price"];
	        this.last_trade_price = source["last_trade_price"];
	        this.first_price = source["first_price"];
	        this.yesterday_price = source["yesterday_price"];
	        this.min_price = source["min_price"];
	        this.max_price = source["max_price"];
	        this.price_change = source["price_change"];
	        this.price_change_percent = source["price_change_percent"];
	        this.trade_volume = source["trade_volume"];
	        this.trade_value = source["trade_value"];
	        this.trade_count = source["trade_count"];
	    }
	}
	export class InstrumentIdentity {
	    ins_code: string;
	    symbol: string;
	    company_name: string;
	    english_name?: string;
	    isin?: string;
	    sector_code?: string;
	    sector_name?: string;
	    market_flow: string;
	    market_board: string;
	
	    static createFrom(source: any = {}) {
	        return new InstrumentIdentity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ins_code = source["ins_code"];
	        this.symbol = source["symbol"];
	        this.company_name = source["company_name"];
	        this.english_name = source["english_name"];
	        this.isin = source["isin"];
	        this.sector_code = source["sector_code"];
	        this.sector_name = source["sector_name"];
	        this.market_flow = source["market_flow"];
	        this.market_board = source["market_board"];
	    }
	}
	export class MarketParameters {
	    base_volume: number;
	    total_shares?: number;
	    permitted_min_price?: number;
	    permitted_max_price?: number;
	
	    static createFrom(source: any = {}) {
	        return new MarketParameters(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.base_volume = source["base_volume"];
	        this.total_shares = source["total_shares"];
	        this.permitted_min_price = source["permitted_min_price"];
	        this.permitted_max_price = source["permitted_max_price"];
	    }
	}
	
	export class OrderBookLevel {
	    level: number;
	    order_count: number;
	    volume: number;
	    price: number;
	
	    static createFrom(source: any = {}) {
	        return new OrderBookLevel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.level = source["level"];
	        this.order_count = source["order_count"];
	        this.volume = source["volume"];
	        this.price = source["price"];
	    }
	}
	export class OrderBookOutput {
	    ins_code: string;
	    symbol: string;
	    depth: number;
	    has_orders: boolean;
	    bids: OrderBookLevel[];
	    asks: OrderBookLevel[];
	    meta: MetaInfo;
	
	    static createFrom(source: any = {}) {
	        return new OrderBookOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ins_code = source["ins_code"];
	        this.symbol = source["symbol"];
	        this.depth = source["depth"];
	        this.has_orders = source["has_orders"];
	        this.bids = this.convertValues(source["bids"], OrderBookLevel);
	        this.asks = this.convertValues(source["asks"], OrderBookLevel);
	        this.meta = this.convertValues(source["meta"], MetaInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PriceLimitsHistory {
	    week_min_price?: number;
	    week_max_price?: number;
	    year_min_price?: number;
	    year_max_price?: number;
	
	    static createFrom(source: any = {}) {
	        return new PriceLimitsHistory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.week_min_price = source["week_min_price"];
	        this.week_max_price = source["week_max_price"];
	        this.year_min_price = source["year_min_price"];
	        this.year_max_price = source["year_max_price"];
	    }
	}
	export class SymbolSearchResult {
	    ins_code: string;
	    symbol: string;
	    symbol_original: string;
	    company_name: string;
	    market_flow: string;
	    market_board: string;
	    isin?: string;
	    is_active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SymbolSearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ins_code = source["ins_code"];
	        this.symbol = source["symbol"];
	        this.symbol_original = source["symbol_original"];
	        this.company_name = source["company_name"];
	        this.market_flow = source["market_flow"];
	        this.market_board = source["market_board"];
	        this.isin = source["isin"];
	        this.is_active = source["is_active"];
	    }
	}
	export class SearchSymbolsOutput {
	    query: string;
	    total_found: number;
	    results: SymbolSearchResult[];
	    meta: MetaInfo;
	
	    static createFrom(source: any = {}) {
	        return new SearchSymbolsOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.total_found = source["total_found"];
	        this.results = this.convertValues(source["results"], SymbolSearchResult);
	        this.meta = this.convertValues(source["meta"], MetaInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SymbolInfoOutput {
	    identity: InstrumentIdentity;
	    market_parameters: MarketParameters;
	    fundamental_indicators: FundamentalIndicators;
	    price_limits_history: PriceLimitsHistory;
	    meta: MetaInfo;
	
	    static createFrom(source: any = {}) {
	        return new SymbolInfoOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.identity = this.convertValues(source["identity"], InstrumentIdentity);
	        this.market_parameters = this.convertValues(source["market_parameters"], MarketParameters);
	        this.fundamental_indicators = this.convertValues(source["fundamental_indicators"], FundamentalIndicators);
	        this.price_limits_history = this.convertValues(source["price_limits_history"], PriceLimitsHistory);
	        this.meta = this.convertValues(source["meta"], MetaInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SymbolPriceOutput {
	    ins_code: string;
	    symbol: string;
	    is_adjusted: boolean;
	    closing_price: number;
	    last_trade_price: number;
	    yesterday_price: number;
	    first_price?: number;
	    price_change: number;
	    price_change_percent: number;
	    closing_price_change: number;
	    closing_price_change_percent: number;
	    day_min_price?: number;
	    day_max_price?: number;
	    trade_volume: number;
	    trade_value: number;
	    trade_count: number;
	    symbol_state: string;
	    symbol_state_code: string;
	    is_halted: boolean;
	    last_trade_time?: string;
	    meta: MetaInfo;
	
	    static createFrom(source: any = {}) {
	        return new SymbolPriceOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ins_code = source["ins_code"];
	        this.symbol = source["symbol"];
	        this.is_adjusted = source["is_adjusted"];
	        this.closing_price = source["closing_price"];
	        this.last_trade_price = source["last_trade_price"];
	        this.yesterday_price = source["yesterday_price"];
	        this.first_price = source["first_price"];
	        this.price_change = source["price_change"];
	        this.price_change_percent = source["price_change_percent"];
	        this.closing_price_change = source["closing_price_change"];
	        this.closing_price_change_percent = source["closing_price_change_percent"];
	        this.day_min_price = source["day_min_price"];
	        this.day_max_price = source["day_max_price"];
	        this.trade_volume = source["trade_volume"];
	        this.trade_value = source["trade_value"];
	        this.trade_count = source["trade_count"];
	        this.symbol_state = source["symbol_state"];
	        this.symbol_state_code = source["symbol_state_code"];
	        this.is_halted = source["is_halted"];
	        this.last_trade_time = source["last_trade_time"];
	        this.meta = this.convertValues(source["meta"], MetaInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

