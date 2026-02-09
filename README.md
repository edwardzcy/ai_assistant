> 本文以``github.com/mark3labs/mcp-go``为基础讲解下如何通过go开发mcp

# 安装依赖
```shell
go get github.com/mark3labs/mcp-go
```

## 以stdio的方式运行
```go
if err := server.ServeStdio(mcpServer); err != nil {
    logger.Error("MCP server error", zap.Error(err))
    os.Exit(1)
}
```
访问方式
```json
{
  "mcpServers": {
    "go-demo-mcp": {
      "command": "go",
      "args": ["run", "/path/to/your/main.go"],
      "env": {}
    }
  }
}
```
或者有脚本的话，直接使用脚本运行
```json
{
  "mcpServers": {
    "go-demo-mcp": {
      "command": "/bin/zsh",
      "args": ["/path/to/your/start.sh"],
      "env": {}
    }
  }
}
```


## 以SSE的方式运行
```go
sseServer := server.NewSSEServer(mcpServer,
    server.WithStaticBasePath("/mcp"),
)
err = sseServer.Start(":8080")
if err != nil {
    logger.Fatal("Failed to start SSE server", zap.Error(err))
}
```

访问方式
```json
{
  "mcpServers": {
    "go-demo-mcp": {
      "url":"http://127.0.0.1:8080/mcp/sse"
    }
  }
}
```