package main

import (
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"mcp-market/frontend"
	"mcp-market/internal/config"
	"mcp-market/internal/desktop"
	"mcp-market/internal/provider/tsetmc"
)

func main() {
	cfg := config.LoadConfig()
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
	svc := desktop.NewService(cfg, tsetmcClient)

	err := wails.Run(&options.App{
		Title:            "IranMarketMCP - دیده‌بان و پایش بازار سرمایه",
		Width:            1440,
		Height:           900,
		MinWidth:         1024,
		MinHeight:        700,
		WindowStartState: options.Maximised,
		AssetServer: &assetserver.Options{
			Assets: frontend.Assets,
		},
		OnStartup:  svc.Startup,
		OnShutdown: svc.Shutdown,
		Bind: []interface{}{
			svc,
		},
	})

	if err != nil {
		log.Fatalf("Fatal error initializing Wails desktop app: %v", err)
	}
}
