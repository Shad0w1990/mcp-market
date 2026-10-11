package contract

import (
	"encoding/json"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

// CurrentSchemaVersion is the semver identifier for the output contract.
const CurrentSchemaVersion = "1.0.0"

// Status represents the operational outcome of a tool execution.
type Status string

const (
	// StatusSuccess indicates normal completion with full data.
	StatusSuccess Status = "success"
	// StatusPartialSuccess indicates completion with warnings or incomplete upstream data.
	StatusPartialSuccess Status = "partial_success"
	// StatusError indicates a tool execution failure.
	StatusError Status = "error"
)

// ErrorCode defines stable, machine-readable error codes.
type ErrorCode string

const (
	// ErrCodeInvalidArgument indicates invalid parameter value, type, or format.
	ErrCodeInvalidArgument ErrorCode = "INVALID_ARGUMENT"
	// ErrCodeNotFound indicates requested symbol, instrument, or announcement does not exist.
	ErrCodeNotFound ErrorCode = "NOT_FOUND"
	// ErrCodeAmbiguousSymbol indicates query matched multiple distinct instruments.
	ErrCodeAmbiguousSymbol ErrorCode = "AMBIGUOUS_SYMBOL"
	// ErrCodeUpstreamTimeout indicates external source (TSETMC/Codal) timed out.
	ErrCodeUpstreamTimeout ErrorCode = "UPSTREAM_TIMEOUT"
	// ErrCodeUpstreamUnavailable indicates external source returned 5xx or connection refused.
	ErrCodeUpstreamUnavailable ErrorCode = "UPSTREAM_UNAVAILABLE"
	// ErrCodeUpstreamInvalidResponse indicates upstream returned malformed or unexpected payload.
	ErrCodeUpstreamInvalidResponse ErrorCode = "UPSTREAM_INVALID_RESPONSE"
	// ErrCodeRateLimited indicates rate limit exceeded or bot protection triggered.
	ErrCodeRateLimited ErrorCode = "RATE_LIMITED"
	// ErrCodeDataUnavailable indicates instrument or market is halted, closed, or data is missing.
	ErrCodeDataUnavailable ErrorCode = "DATA_UNAVAILABLE"
	// ErrCodeDataIncomplete indicates partial response received from source.
	ErrCodeDataIncomplete ErrorCode = "DATA_INCOMPLETE"
	// ErrCodeInternalError indicates an internal server defect or unexpected failure.
	ErrCodeInternalError ErrorCode = "INTERNAL_ERROR"
)

// Convenient aliases for standard ErrorCodes
const (
	ErrInvalidArgument         = ErrCodeInvalidArgument
	ErrNotFound                = ErrCodeNotFound
	ErrAmbiguousSymbol         = ErrCodeAmbiguousSymbol
	ErrUpstreamTimeout         = ErrCodeUpstreamTimeout
	ErrUpstreamUnavailable     = ErrCodeUpstreamUnavailable
	ErrUpstreamInvalidResponse = ErrCodeUpstreamInvalidResponse
	ErrRateLimited             = ErrCodeRateLimited
	ErrDataUnavailable         = ErrCodeDataUnavailable
	ErrDataIncomplete          = ErrCodeDataIncomplete
	ErrInternal                = ErrCodeInternalError
)

// Warning represents non-fatal data quality or scope remarks.
type Warning struct {
	Code     string `json:"code"`               // Stable warning code (e.g. "UNADJUSTED_PRICE", "PARTIAL_HISTORY", "UNAUDITED_REPORT")
	Message  string `json:"message"`            // Clear English description
	Severity string `json:"severity,omitempty"` // "info" | "warning" | "caution"
}

// ErrorInfo provides structured, machine-actionable error data.
type ErrorInfo struct {
	Code      ErrorCode      `json:"code"`
	Message   string         `json:"message"`
	Retryable bool           `json:"retryable"`
	Details   map[string]any `json:"details,omitempty"`
}

// Meta contains operational provenance, timestamps, freshness, and unit descriptors.
type Meta struct {
	Source      string            `json:"source"`            // e.g. "tsetmc", "codal", "system"
	FetchedAt   string            `json:"fetched_at"`        // ISO-8601 UTC timestamp of API call
	AsOf        *string           `json:"as_of"`             // Upstream record time/date if provided, null if unknown
	TradingDate *string           `json:"trading_date"`      // Calendar date of trading session, null if inapplicable
	Timezone    string            `json:"timezone"`          // Primary timezone ("Asia/Tehran" or "UTC")
	Calendar    string            `json:"calendar"`          // Calendar system ("solar_hijri", "gregorian", "hybrid")
	IsCached    bool              `json:"is_cached"`         // Whether data was served from cache
	CacheAgeSec float64           `json:"cache_age_seconds"` // Age of cached data in seconds (0.0 if fresh)
	IsStale     bool              `json:"is_stale"`          // Whether data exceeds standard TTL
	IsPartial   bool              `json:"is_partial"`        // Whether payload is incomplete
	Units       map[string]string `json:"units,omitempty"`   // Explicit unit map (e.g. {"price": "IRR", "volume": "SHARES"})
}

// Response is the canonical, universal output envelope for all tools.
type Response[T any] struct {
	SchemaVersion string     `json:"schema_version"`
	Status        Status     `json:"status"`
	Data          *T         `json:"data"`
	Meta          *Meta      `json:"meta"`
	Warnings      []Warning  `json:"warnings"`
	Error         *ErrorInfo `json:"error"`
}

// NewMeta initializes a standard Meta structure with robust defaults.
func NewMeta(source string) Meta {
	return Meta{
		Source:      source,
		FetchedAt:   time.Now().UTC().Format(time.RFC3339),
		AsOf:        nil,
		TradingDate: nil,
		Timezone:    "Asia/Tehran",
		Calendar:    "hybrid",
		IsCached:    false,
		CacheAgeSec: 0,
		IsStale:     false,
		IsPartial:   false,
		Units:       make(map[string]string),
	}
}

// Success creates a successful response envelope.
func Success[T any](data T, meta *Meta, warnings ...Warning) Response[T] {
	warns := warnings
	if warns == nil {
		warns = []Warning{}
	}
	if meta == nil {
		m := NewMeta("system")
		meta = &m
	}
	return Response[T]{
		SchemaVersion: CurrentSchemaVersion,
		Status:        StatusSuccess,
		Data:          &data,
		Meta:          meta,
		Warnings:      warns,
		Error:         nil,
	}
}

// PartialSuccess creates a partially successful response envelope with warnings.
func PartialSuccess[T any](data T, meta *Meta, warnings ...Warning) Response[T] {
	if meta == nil {
		m := NewMeta("system")
		meta = &m
	}
	meta.IsPartial = true
	warns := warnings
	if warns == nil {
		warns = []Warning{}
	}
	return Response[T]{
		SchemaVersion: CurrentSchemaVersion,
		Status:        StatusPartialSuccess,
		Data:          &data,
		Meta:          meta,
		Warnings:      warns,
		Error:         nil,
	}
}

// ErrorResponse creates an error response envelope.
func ErrorResponse(code ErrorCode, message string, retryable bool, meta *Meta, details map[string]any) Response[any] {
	if meta == nil {
		m := NewMeta("system")
		meta = &m
	}
	return Response[any]{
		SchemaVersion: CurrentSchemaVersion,
		Status:        StatusError,
		Data:          nil,
		Meta:          meta,
		Warnings:      []Warning{},
		Error: &ErrorInfo{
			Code:      code,
			Message:   message,
			Retryable: retryable,
			Details:   details,
		},
	}
}

// ToToolResult formats a successful or partial response into an MCP CallToolResult.
func ToToolResult[T any](resp Response[T]) (*mcp.CallToolResult, error) {
	bytes, err := json.Marshal(resp)
	if err != nil {
		return mcp.NewToolResultError("failed to serialize response envelope"), err
	}
	return mcp.NewToolResultText(string(bytes)), nil
}

// ToErrorToolResult formats an error envelope with system meta and marks CallToolResult.IsError = true.
func ToErrorToolResult(code ErrorCode, message string, retryable bool, details map[string]any) (*mcp.CallToolResult, error) {
	return ToErrorToolResultWithSource(code, message, retryable, "system", details)
}

// ToErrorToolResultWithSource formats an error envelope with custom source and marks CallToolResult.IsError = true.
func ToErrorToolResultWithSource(code ErrorCode, message string, retryable bool, source string, details map[string]any) (*mcp.CallToolResult, error) {
	meta := NewMeta(source)
	resp := ErrorResponse(code, message, retryable, &meta, details)
	bytes, err := json.Marshal(resp)
	if err != nil {
		return mcp.NewToolResultError("failed to serialize error envelope"), err
	}
	return mcp.NewToolResultError(string(bytes)), nil
}
