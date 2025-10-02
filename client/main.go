package main

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx := context.Background()
	clientImpl := &mcp.Implementation{
		Name:    "daily-brief-client",
		Version: "v0.1.0",
	}
	client := mcp.NewClient(clientImpl, nil)

	// Chạy server dưới dạng subprocess
	cmd := exec.Command("go", "run", "../server/main.go")
	transport := &mcp.CommandTransport{Command: cmd}

	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatalf("connect failed: %v", err)
	}
	defer session.Close()

	// lstTools, err := session.ListTools(ctx, nil)
	// if err != nil {
	// 	log.Fatalf("list tools failed: %v", err)
	// }

	date := time.Now().Add(24 * time.Hour).Format("2006-01-02")
	res, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "daily_plan", // tool name
		Arguments: map[string]any{
			"date":  date,
			"gmail": "lamlklk2002@gmail.com",
		},
	})
	if err != nil {
		log.Fatalf("call tool failed: %v", err)
	}
	fmt.Println(res)
}
