package main

import (
	"context"
	"fmt"
	"log"
	"time"

	googlecalendar "github.com/lamhieo02/google-calendar-api-sample/pkg/google_calendar"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type DailyPlanInput struct {
	Date  string `json:"date"`
	Gmail string `json:"gmail"`
}

type DailyPlanOutput struct {
	Events []string `json:"events"`
}

type ReportTaskLastDayInput struct {
}

type ReportTaskLastDayOutput struct {
	Info string `json:"info"`
}

// --- Google Calendar fetch ---
func fetchCalendarEvents(date string, gmail string) []string {
	ggCalendarSv, err := googlecalendar.NewGoogleCalendarService()
	if err != nil {
		log.Fatalf("Failed to create Google Calendar client: %v", err)
	}

	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		log.Fatalf("Failed to parse date: %v", err)
	}

	// Assign a timezone (example: Asia/Ho_Chi_Minh, UTC+7)
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)

	rfc3339Str := t.Format(time.RFC3339)

	events, err := ggCalendarSv.Events.List(gmail).TimeMin(rfc3339Str).MaxResults(10).Do()
	if err != nil {
		log.Fatalf("Failed to fetch calendar events: %v", err)
	}

	result := []string{}
	for _, event := range events.Items {
		eventData := fmt.Sprintf("%s - %s: %s", event.Start.DateTime, event.End.DateTime, event.Summary)
		result = append(result, eventData)
	}

	return result
}

func DailyPlan(ctx context.Context,
	req *mcp.CallToolRequest,
	in DailyPlanInput) (*mcp.CallToolResult, DailyPlanOutput, error) {
	events := fetchCalendarEvents(in.Date, in.Gmail)

	return nil, DailyPlanOutput{
		Events: events,
	}, nil
}

func ReportTaskLastDay(
	ctx context.Context,
	req *mcp.CallToolRequest,
	in ReportTaskLastDayInput) (*mcp.CallToolResult, ReportTaskLastDayOutput, error) {

	/*
		Implement this function to report task last day
		Can fetch data resoure from Jira, Github, etc.
	*/
	return nil, ReportTaskLastDayOutput{
		Info: "Report Task Last Day LamHeo Success",
	}, nil
}

func main() {
	impl := &mcp.Implementation{
		Name:    "daily-brief-server",
		Version: "v0.1.0",
	}
	server := mcp.NewServer(impl, nil)

	// Register tool daily_plan
	mcp.AddTool(server, &mcp.Tool{
		Name:        "daily_plan",
		Description: "Get plan for given date with calendar events of given gmail",
		Annotations: &mcp.ToolAnnotations{
			Title: "Daily Plan",
		},
	}, DailyPlan)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "report_task_last_day",
		Description: "Report task last day",
	}, ReportTaskLastDay)

	log.Println("server registered")
	// Run server on stdio (dễ tích hợp vào agent)
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("server run failed: %v", err)
	}
}
