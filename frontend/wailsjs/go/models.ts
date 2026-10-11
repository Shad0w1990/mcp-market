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

}

export namespace desktop {
	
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

}

export namespace tsetmc {
	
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

}

