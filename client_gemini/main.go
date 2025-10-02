package main

import (
	"context"
	"fmt"
	"log"
	"os/exec"

	"github.com/lamhieo02/google-calendar-api-sample/pkg"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"google.golang.org/genai"
)

const (
	MODEL_NAME        = "gemini-2.0-flash"
	originalUserQuery = "I want to plan for today"
	// systemPrompt      = "You are a daily planning assistant. Convert natural date expressions such as "today", "tomorrow", or "next Monday" into format YYYY-MM-DD, using the real timezone of the user (default: Asia/Ho_Chi_Minh). If the gmail is not mentioned, default to "lamlklk2002@gmail.com". Choose the most appropriate tool and emit a single FunctionCall with arguments that strictly follow the schema. Only ask the user for clarification if the missing information cannot be reasonably inferred."
	// ** Always resolve date expressions such as "today", "tomorrow", or "next Monday" into an exact date string in `YYYY-MM-DD` format.
	// ** Use the user's real timezone (Asia/Ho_Chi_Minh) to calculate the date.
	// ** If gmail is not mentioned, default to "lamlklk2002@gmail.com".
	// ** Choose the most appropriate tool and emit a single FunctionCall with arguments that strictly follow the schema.
	// ** Never return natural language dates — always resolve them to YYYY-MM-DD.
	// ** Only ask the user for clarification if the missing information cannot be reasonably inferred.
	systemPrompt     = "You are a daily planning assistant. Convert natural date expressions such as \"today\", \"tomorrow\", or \"next Monday\" into format YYYY-MM-DD, using the real timezone of the user (default: Asia/Ho_Chi_Minh). If the gmail is not mentioned, default to \"lamlklk2002@gmail.com\". Choose the most appropriate tool and emit a single FunctionCall with arguments that strictly follow the schema. Only ask the user for clarification if the missing information cannot be reasonably inferred."
	postSystemPrompt = "You have received the result from the tool call. Use this result to answer the user's request in natural language. Do not call the tool again."
)

func ListToolsFromMCP(ctx context.Context, session *mcp.ClientSession) *mcp.ListToolsResult {
	mcpTools, err := session.ListTools(ctx, nil)
	if err != nil {
		log.Fatalf("list tools failed: %v", err)
	}

	return mcpTools
}

func CreateFuncResponsePart(funcCall *genai.FunctionCall, funcResponse map[string]any) *genai.Part {
	return &genai.Part{
		FunctionResponse: &genai.FunctionResponse{
			Name:     funcCall.Name,
			Response: funcResponse,
		},
	}
}

/*
This code is follow the document of how to use function calling with LLM from Google.
https://ai.google.dev/gemini-api/docs/function-calling?example=meeting#how-it-works
*/

func main() {
	ctx := context.Background()

	geminiClient, err := pkg.NewGeminiClient()
	if err != nil {
		log.Fatalf("Failed to create Gemini client: %v", err)
	}

	clientImpl := &mcp.Implementation{
		Name:    "daily-brief-client",
		Version: "v0.1.0",
	}
	clientSession := mcp.NewClient(clientImpl, nil)

	// Chạy server dưới dạng subprocess
	cmd := exec.Command("go", "run", "../server/main.go")
	transport := &mcp.CommandTransport{Command: cmd}

	session, err := clientSession.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatalf("connect failed: %v", err)
	}
	defer session.Close()

	// Get list tools from MCP server, these tools are registered in the server, so we can use them in the LLM.
	mcpTools := ListToolsFromMCP(ctx, session)
	fmt.Println(mcpTools)

	tools := make([]*genai.Tool, len(mcpTools.Tools))
	for i, tool := range mcpTools.Tools {
		parameters := &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"date":  {Type: genai.TypeString, Description: "Date in YYYY-MM-DD. Default to today if not provided."},
				"gmail": {Type: genai.TypeString, Description: "Gmail address. If user context implies a gmail, use that."},
			},
			Required: []string{"date", "gmail"},
		}

		tools[i] = &genai.Tool{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				{
					Name:        tool.Name,
					Description: tool.Description,
					Parameters:  parameters,
				},
			},
		}
	}

	// Generate content with tools, the LLM will choose the most appropriate tool to use.
	generateContentConfig := &genai.GenerateContentConfig{
		Tools: tools,
	}
	response, err := geminiClient.Models.GenerateContent(ctx, MODEL_NAME, []*genai.Content{
		{
			Parts: []*genai.Part{
				{Text: originalUserQuery},
			},
			Role: genai.RoleUser,
		},
		{
			Parts: []*genai.Part{
				{Text: systemPrompt},
			},
			Role: genai.RoleModel,
		},
	}, generateContentConfig)
	if err != nil {
		log.Fatalf("generate content failed: %v", err)
	}

	// Get the function call response from the model.
	funcCallRespFromModel := new(genai.FunctionCall)
	for _, candidate := range response.Candidates {
		for _, part := range candidate.Content.Parts {
			if part.FunctionCall != nil {
				funcCallRespFromModel = part.FunctionCall
				break
			}
		}
	}

	// If the model calls a tool, we need to call the tool and get the result.
	// If the model does not call a tool, we can directly return the response.
	if funcCallRespFromModel.Name != "" {
		// case we found tool call suitable
		callToolResp, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      funcCallRespFromModel.Name,
			Arguments: funcCallRespFromModel.Args,
		})
		if err != nil {
			log.Fatalf("call tool failed: %v", err)
		}

		respMap, ok := callToolResp.StructuredContent.(map[string]any)
		if !ok {
			log.Fatalf("unexpected tool response format: %#v", callToolResp.StructuredContent)
		}

		funcResponsePart := CreateFuncResponsePart(funcCallRespFromModel, respMap)
		finalResponse, err := geminiClient.Models.GenerateContent(ctx, MODEL_NAME, []*genai.Content{
			{
				Role:  genai.RoleUser,
				Parts: []*genai.Part{{Text: originalUserQuery}},
			},
			{
				Role:  genai.RoleModel,
				Parts: []*genai.Part{funcResponsePart}, // tool result
			},
			{
				Role: genai.RoleModel,
				Parts: []*genai.Part{
					{Text: postSystemPrompt},
				},
			},
		}, nil)
		if err != nil {
			log.Fatalf("generate content failed: %v", err)
		}
		fmt.Println(finalResponse.Candidates[0].Content.Parts[0].Text)
	} else {
		// case no tool call suitable
		fmt.Println(response.Candidates[0].Content.Parts[0].Text)
	}
}
