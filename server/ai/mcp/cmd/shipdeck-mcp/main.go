package main

import (
	"context"
	"fmt"
	"os"

	"github.com/infraboard/shipdeck/server/ai/mcp/mcpclient"
	"github.com/infraboard/shipdeck/server/ai/mcp/mcpserver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	// MCP stdio：日志必须进 stderr，禁止污染 stdout。
	logf := func(format string, args ...any) {
		fmt.Fprintf(os.Stderr, "shipdeck-mcp: "+format+"\n", args...)
	}

	cfg := mcpclient.Config{
		BaseURL:   os.Getenv("SHIPDECK_BASE_URL"),
		APIKey:    os.Getenv("SHIPDECK_API_KEY"),
		Namespace: os.Getenv("SHIPDECK_NAMESPACE"),
		Client:    os.Getenv("SHIPDECK_CLIENT"),
	}
	client, err := mcpclient.New(cfg)
	if err != nil {
		logf("config error: %v", err)
		os.Exit(1)
	}

	ctx := context.Background()
	if err := client.VerifyNamespace(ctx); err != nil {
		logf("namespace guard (M2): %v", err)
		os.Exit(1)
	}
	logf("bound namespace ok: %s", client.Namespace())

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "shipdeck",
		Version: "0.1.0",
	}, nil)
	mcpserver.RegisterTools(server, client)

	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		logf("server stopped: %v", err)
		os.Exit(1)
	}
}
