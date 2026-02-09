package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/mark3labs/mcp-go/mcp"
	"time"
)

// TimeTool implements the time tool
type TimeTool struct{}

// TimeInfo represents time information
type TimeInfo struct {
	Timestamp int64  `json:"timestamp"`
	Formatted string `json:"formatted"`
	Timezone  string `json:"timezone"`
}

// TimeParams represents time tool parameters
type TimeParams struct {
	Format string `json:"format"`
}

// NewTimeTool creates a new time tool
func NewTimeTool() *TimeTool {
	return &TimeTool{}
}

// Name returns the tool name
func (t *TimeTool) Name() string {
	return "time"
}

// Description returns the tool description
func (t *TimeTool) Description() string {
	return "Get current server time with optional format specification"
}

// InputSchema returns the JSON schema for input parameters
func (t *TimeTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"format": map[string]interface{}{
				"type":        "string",
				"description": "Time format (RFC3339, Unix, ISO8601, or custom Go time layout)",
				"default":     "RFC3339",
				"enum":        []string{"RFC3339", "Unix", "ISO8601", "RFC1123", "RFC822"},
			},
		},
		"required": []string{},
	}
}

// Execute executes the tool
func (t *TimeTool) Execute(ctx context.Context, params json.RawMessage) (interface{}, error) {
	// Parse parameters
	var timeParams TimeParams
	if len(params) > 0 {
		if err := json.Unmarshal(params, &timeParams); err != nil {
			return nil, fmt.Errorf("invalid parameters: %w", err)
		}
	}

	// Default format
	if timeParams.Format == "" {
		timeParams.Format = "RFC3339"
	}

	// Get current time
	now := time.Now()

	// Format time based on specified format
	formatted, err := t.formatTime(now, timeParams.Format)
	if err != nil {
		return nil, err
	}

	// Get timezone
	zone, _ := now.Zone()

	return mcp.NewToolResultJSON(TimeInfo{
		Timestamp: now.Unix(),
		Formatted: formatted,
		Timezone:  zone,
	})
}

// formatTime formats time according to the specified format
func (t *TimeTool) formatTime(tm time.Time, format string) (string, error) {
	switch format {
	case "RFC3339":
		return tm.Format(time.RFC3339), nil
	case "Unix":
		return fmt.Sprintf("%d", tm.Unix()), nil
	case "ISO8601":
		return tm.Format("2006-01-02T15:04:05Z07:00"), nil
	case "RFC1123":
		return tm.Format(time.RFC1123), nil
	case "RFC822":
		return tm.Format(time.RFC822), nil
	case "UnixMilli":
		return fmt.Sprintf("%d", tm.UnixMilli()), nil
	case "UnixNano":
		return fmt.Sprintf("%d", tm.UnixNano()), nil
	default:
		// Try to use as custom layout
		formatted := tm.Format(format)
		if formatted == format {
			// Format didn't change, likely invalid
			return "", fmt.Errorf("invalid time format: %s", format)
		}
		return formatted, nil
	}
}

// ExecuteForMCP executes the tool for mcp-go framework
func (t *TimeTool) ExecuteForMCP(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Parse parameters
	format := "RFC3339"
	f, err := request.RequireString("format")
	if err != nil {
		format = f
	}

	timezone := ""
	if tz, err := request.RequireString("timezone"); err == nil {
		timezone = tz
	}

	// Get current time
	now := time.Now()

	// Apply timezone if specified
	if timezone != "" {
		loc, err := time.LoadLocation(timezone)
		if err != nil {
			return nil, fmt.Errorf("invalid timezone: %w", err)
		}
		now = now.In(loc)
	}

	// Format time based on specified format
	formatted, err := t.formatTime(now, format)
	if err != nil {
		return nil, err
	}

	// Get timezone
	zone, _ := now.Zone()

	return mcp.NewToolResultJSON(TimeInfo{
		Timestamp: now.Unix(),
		Formatted: formatted,
		Timezone:  zone,
	})
}
