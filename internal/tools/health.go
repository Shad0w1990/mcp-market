package tools

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"mcp-market/internal/contract"
)

// HealthCheckInput defines the input parameters for the health_check tool.
type HealthCheckInput struct {
	Verbose bool `json:"verbose"`
}

// RuntimeStats holds detailed system runtime metrics.
type RuntimeStats struct {
	OS           string `json:"os"`
	Arch         string `json:"arch"`
	GoVersion    string `json:"go_version"`
	NumCPU       int    `json:"num_cpu"`
	NumGoroutine int    `json:"num_goroutine"`
	AllocMB      string `json:"alloc_mb"`
	TotalAllocMB string `json:"total_alloc_mb"`
	SysMB        string `json:"sys_mb"`
	NumGC        uint32 `json:"num_gc"`
}

// HealthCheckOutput represents the structured response of health_check.
type HealthCheckOutput struct {
	Status     string            `json:"status"`
	Timestamp  string            `json:"timestamp"`
	Uptime     string            `json:"uptime"`
	UptimeSec  float64           `json:"uptime_seconds"`
	Components map[string]string `json:"components"`
	Runtime    *RuntimeStats     `json:"runtime,omitempty"`
}

// HealthCheckTool returns the MCP Tool specification with its input schema.
func HealthCheckTool() mcp.Tool {
	return mcp.NewTool(
		"health_check",
		mcp.WithDescription("Check server health, uptime, and runtime diagnostics for IranMarketMCP."),
		mcp.WithBoolean(
			"verbose",
			mcp.Description("Optional flag: when true, returns detailed OS, memory, and Go runtime metrics."),
			mcp.DefaultBool(false),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// HealthCheckHandler creates a handler function for the health_check tool.
func HealthCheckHandler(startTime time.Time) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// Respect context cancellation and timeout
		select {
		case <-ctx.Done():
			res, _ := contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "operation cancelled or timed out", true, nil)
			return res, ctx.Err()
		default:
		}

		// Input validation
		var input HealthCheckInput
		if args := req.GetArguments(); len(args) > 0 {
			if rawVerbose, exists := args["verbose"]; exists {
				b, ok := rawVerbose.(bool)
				if !ok {
					return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Field 'verbose' must be a boolean", false, nil)
				}
				input.Verbose = b
			}
		}

		uptimeDuration := time.Since(startTime)
		nowStr := time.Now().UTC().Format(time.RFC3339)
		output := HealthCheckOutput{
			Status:    "healthy",
			Timestamp: nowStr,
			Uptime:    uptimeDuration.Round(time.Second).String(),
			UptimeSec: uptimeDuration.Seconds(),
			Components: map[string]string{
				"mcp_protocol":   "ready",
				"stdio_stream":   "active",
				"data_providers": "tsetmc,codal",
			},
		}

		if input.Verbose {
			var mem runtime.MemStats
			runtime.ReadMemStats(&mem)

			output.Runtime = &RuntimeStats{
				OS:           runtime.GOOS,
				Arch:         runtime.GOARCH,
				GoVersion:    runtime.Version(),
				NumCPU:       runtime.NumCPU(),
				NumGoroutine: runtime.NumGoroutine(),
				AllocMB:      fmt.Sprintf("%.2f MB", float64(mem.Alloc)/(1024*1024)),
				TotalAllocMB: fmt.Sprintf("%.2f MB", float64(mem.TotalAlloc)/(1024*1024)),
				SysMB:        fmt.Sprintf("%.2f MB", float64(mem.Sys)/(1024*1024)),
				NumGC:        mem.NumGC,
			}
		}

		m := contract.NewMeta("IranMarketMCP Engine")
		m.Calendar = "gregorian"
		m.Timezone = "UTC"
		m.FetchedAt = nowStr
		m.Units["uptime_seconds"] = "seconds"
		meta := &m

		return contract.ToToolResult(contract.Success(output, meta))
	}
}
