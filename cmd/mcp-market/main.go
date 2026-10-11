package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"mcp-market/internal/config"
	"mcp-market/internal/server"
)

func main() {
	// CRITICAL: Ensure all standard library loggers write to stderr exclusively.
	// Any output on stdout violates the MCP JSON-RPC 2.0 framing.
	log.SetOutput(os.Stderr)
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds | log.LUTC)
	log.SetPrefix("[IranMarketMCP] ")

	cfg := config.LoadConfig()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := server.NewServer(cfg)

	log.Printf("IranMarketMCP starting (Version: %s, Environment: %s)...", cfg.Version, cfg.Environment)
	log.Printf("Ready to accept Model Context Protocol requests over stdio.")

	if err := srv.ServeStdio(ctx, os.Stdin, os.Stdout); err != nil && err != context.Canceled {
		fmt.Fprintf(os.Stderr, "[IranMarketMCP] Server terminated with error: %v\n", err)
		os.Exit(1)
	}

	log.Printf("IranMarketMCP server gracefully stopped.")
}
