package main

import (
	"fmt"
	"os"

	"sse-service/internal/config"
	"sse-service/internal/logger"
	"sse-service/internal/tool"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.uber.org/zap"
)

const version = "1.0.0"

func main() {
	// Load configuration
	cfg, err := config.Load("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger (log to stderr to avoid interfering with stdio communication)
	if err := logger.InitWithOutput(cfg.Log.Level, cfg.Log.Format, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting MCP service", zap.String("version", version))

	// Create MCP server with server info
	mcpServer := server.NewMCPServer(
		"sse-service",
		version,
		server.WithToolCapabilities(true),
	)

	// Register tools based on configuration
	if err := registerTools(mcpServer, cfg.Tools.Enabled); err != nil {
		logger.Fatal("Failed to register tools", zap.Error(err))
	}

	// Start server with stdio transport
	//if err := server.ServeStdio(mcpServer); err != nil {
	//	logger.Error("MCP server error", zap.Error(err))
	//	os.Exit(1)
	//}

	sseServer := server.NewSSEServer(mcpServer,
		//server.WithBaseURL("http://127.0.0.1:8080"),
		server.WithStaticBasePath("/mcp"),
	)
	err = sseServer.Start(":8080")
	if err != nil {
		logger.Fatal("Failed to start SSE server", zap.Error(err))
	}

	logger.Info("MCP server exited")
}

// registerTools registers all enabled tools
func registerTools(s *server.MCPServer, enabledTools []string) error {
	// Create a map for quick lookup
	enabled := make(map[string]bool)
	for _, name := range enabledTools {
		enabled[name] = true
	}

	// Register system_info tool
	if enabled["system_info"] {
		systemInfoTool := tool.NewSystemInfoTool()
		s.AddTool(
			mcp.NewTool(
				systemInfoTool.Name(),
				mcp.WithDescription(systemInfoTool.Description()),
				mcp.WithString("dummy", mcp.Description("Placeholder parameter (not used)")),
			),
			systemInfoTool.ExecuteForMCP,
		)
		logger.Info("Registered tool", zap.String("tool", "system_info"))
	}

	// Register time tool
	if enabled["time"] {
		timeTool := tool.NewTimeTool()
		s.AddTool(
			mcp.NewTool(
				timeTool.Name(),
				mcp.WithDescription(timeTool.Description()),
				mcp.WithString("format",
					mcp.Description("Time format (RFC3339, Unix, ISO8601, RFC1123, RFC822)"),
					mcp.DefaultString("RFC3339"),
				),
				mcp.WithString("timezone",
					mcp.Description("Timezone name (e.g., 'Asia/Shanghai', 'America/New_York')"),
					mcp.DefaultString(""),
				),
			),
			timeTool.ExecuteForMCP,
		)
		logger.Info("Registered tool", zap.String("tool", "time"))
	}

	logger.Info("Tool registration completed", zap.Int("count", len(enabledTools)))
	return nil
}
