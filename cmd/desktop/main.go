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
	cfg := config.DefaultConfig()
	tsetmcClient := tsetmc.NewClient(tsetmc.DefaultClientOptions())
	svc := desktop.NewService(cfg, tsetmcClient)

	err := wails.Run(&options.App{
		Title:  "IranMarketMCP - دیده‌بان و پایش بازار سرمایه",
		Width:  1280,
		Height: 800,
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
