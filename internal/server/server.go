package server

import (
	"context"
	"io"
	"log"
	"os"
	"time"

	"mcp-market/internal/analysis/macro"
	"mcp-market/internal/config"
	"mcp-market/internal/provider/codal"
	"mcp-market/internal/provider/tsetmc"
	"mcp-market/internal/tools"

	mcpserver "github.com/mark3labs/mcp-go/server"
)

// Server wraps the MCP server instance, its configuration, and registered tools.
type Server struct {
	cfg          *config.Config
	mcpServer    *mcpserver.MCPServer
	tsetmcClient *tsetmc.Client
	codalClient  *codal.Client
	startTime    time.Time
	logger       *log.Logger
}

// NewServer initializes a new IranMarketMCP server with all tools and data providers.
func NewServer(cfg *config.Config) *Server {
	if cfg == nil {
		cfg = config.DefaultConfig()
	}

	logger := log.New(os.Stderr, "[IranMarketMCP] ", log.Ldate|log.Ltime|log.Lmsgprefix)

	mcpSrv := mcpserver.NewMCPServer(
		cfg.ServerName,
		cfg.Version,
		mcpserver.WithToolCapabilities(false),
		mcpserver.WithLogging(),
	)

	startTime := time.Now()

	// Initialize TSETMC Provider Client
	tsetmcOpts := tsetmc.DefaultClientOptions()
	if cfg.TSETMCBaseURL != "" {
		tsetmcOpts.BaseURL = cfg.TSETMCBaseURL
	}
	if cfg.OldTSETMCBaseURL != "" {
		tsetmcOpts.OldBaseURL = cfg.OldTSETMCBaseURL
	}
	if cfg.TSETMCRateLimitRPS > 0 {
		tsetmcOpts.RateLimitRPS = cfg.TSETMCRateLimitRPS
	}
	if cfg.RequestTimeout > 0 {
		tsetmcOpts.RequestTimeout = cfg.RequestTimeout
	}
	if cfg.MaxConcurrency > 0 {
		tsetmcOpts.MaxConcurrent = cfg.MaxConcurrency
	}
	tsetmcClient := tsetmc.NewClient(tsetmcOpts)

	// Initialize Codal Provider Client
	codalOpts := codal.ClientOptions{
		BaseURL:       cfg.CodalBaseURL,
		WebBaseURL:    cfg.CodalWebBaseURL,
		RateLimitRPS:  cfg.CodalRateLimitRPS,
		MaxConcurrent: cfg.MaxConcurrency,
		CacheTTL:      5 * time.Minute,
	}
	codalClient := codal.NewClient(codalOpts)

	// 1. Base Diagnostic & Meta Tools
	mcpSrv.AddTool(tools.HealthCheckTool(), tools.HealthCheckHandler(startTime))
	mcpSrv.AddTool(tools.ServerInfoTool(), tools.ServerInfoHandler(cfg))

	// 2. TSETMC Market Data Tools
	mcpSrv.AddTool(tools.SearchSymbolsTool(), tools.SearchSymbolsHandler(tsetmcClient))
	mcpSrv.AddTool(tools.MarketOverviewTool(), tools.MarketOverviewHandler(tsetmcClient))
	mcpSrv.AddTool(tools.MarketBreadthTool(), tools.MarketBreadthHandler(tsetmcClient))
	mcpSrv.AddTool(tools.SymbolInfoTool(), tools.SymbolInfoHandler(tsetmcClient))
	mcpSrv.AddTool(tools.SymbolPriceTool(), tools.SymbolPriceHandler(tsetmcClient))
	mcpSrv.AddTool(tools.SymbolOrderBookTool(), tools.SymbolOrderBookHandler(tsetmcClient))
	mcpSrv.AddTool(tools.SymbolClientTypeTool(), tools.SymbolClientTypeHandler(tsetmcClient))
	mcpSrv.AddTool(tools.SymbolHistoryTool(), tools.SymbolHistoryHandler(tsetmcClient))

	// 3. Codal Disclosures & Fundamental Tools
	mcpSrv.AddTool(tools.SearchCodalDisclosuresTool(), tools.SearchCodalDisclosuresHandler(codalClient))
	mcpSrv.AddTool(tools.GetCodalDisclosureTool(), tools.GetCodalDisclosureHandler(codalClient))
	mcpSrv.AddTool(tools.GetCodalFinancialReportsTool(), tools.GetCodalFinancialReportsHandler(codalClient))
	mcpSrv.AddTool(tools.GetCodalAnnouncementSummaryTool(), tools.GetCodalAnnouncementSummaryHandler(codalClient))
	mcpSrv.AddTool(tools.GetCodalCompanyReportsTool(), tools.GetCodalCompanyReportsHandler(codalClient))

	// 4. Technical Analysis Tools
	mcpSrv.AddTool(tools.AnalyzeSymbolTechnicalsTool(), tools.AnalyzeSymbolTechnicalsHandler(tsetmcClient))
	mcpSrv.AddTool(tools.RecordCorporateActionTool(), tools.RecordCorporateActionHandler())
	mcpSrv.AddTool(tools.ListCorporateActionsTool(), tools.ListCorporateActionsHandler())

	// 5. Event Impact & Systemic Context Tools
	macroProvider := macro.NewLiveProvider(nil, nil)
	mcpSrv.AddTool(tools.RecordMarketEventTool(), tools.RecordMarketEventHandler())
	mcpSrv.AddTool(tools.ListMarketEventsTool(), tools.ListMarketEventsHandler())
	mcpSrv.AddTool(tools.GetEventImpactTool(), tools.GetEventImpactHandler(tsetmcClient))
	mcpSrv.AddTool(tools.IndexHistoryTool(), tools.IndexHistoryHandler(tsetmcClient, macroProvider))
	mcpSrv.AddTool(tools.MacroSnapshotTool(), tools.MacroSnapshotHandler(macroProvider))
	mcpSrv.AddTool(tools.RecordMacroOverrideTool(), tools.RecordMacroOverrideHandler())
	mcpSrv.AddTool(tools.AssetMacroSensitivityTool(), tools.AssetMacroSensitivityHandler(tsetmcClient, macroProvider))
	mcpSrv.AddTool(tools.AssessSystemicRiskTool(), tools.AssessSystemicRiskHandler(tsetmcClient, macroProvider))

	// 6. Multi-Factor Descriptive Screener
	mcpSrv.AddTool(tools.ScreenStocksTool(), tools.ScreenStocksHandler(tsetmcClient, macroProvider))

	return &Server{
		cfg:          cfg,
		mcpServer:    mcpSrv,
		tsetmcClient: tsetmcClient,
		codalClient:  codalClient,
		startTime:    startTime,
		logger:       logger,
	}
}

// GetMCPServer returns the underlying MCP server pointer.
func (s *Server) GetMCPServer() *mcpserver.MCPServer {
	return s.mcpServer
}

// GetTSETMCClient returns the TSETMC client instance.
func (s *Server) GetTSETMCClient() *tsetmc.Client {
	return s.tsetmcClient
}

// GetCodalClient returns the Codal client instance.
func (s *Server) GetCodalClient() *codal.Client {
	return s.codalClient
}

// ServeStdio starts the MCP stdio communication loop using the provided stdin and stdout streams.
func (s *Server) ServeStdio(ctx context.Context, stdin io.Reader, stdout io.Writer) error {
	go s.runCacheJanitor(ctx, 5*time.Minute)

	stdioServer := mcpserver.NewStdioServer(s.mcpServer)
	stdioServer.SetErrorLogger(s.logger)

	s.logger.Printf("Starting MCP stdio server (%s v%s, env=%s)...", s.cfg.ServerName, s.cfg.Version, s.cfg.Environment)
	return stdioServer.Listen(ctx, stdin, stdout)
}

func (s *Server) runCacheJanitor(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if s.tsetmcClient != nil {
				s.tsetmcClient.PurgeExpired()
			}
			if s.codalClient != nil {
				s.codalClient.PurgeExpired()
			}
		}
	}
}
