package googlecalendar

import (
	"context"
	"fmt"

	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

const (
	CALENDAR_ID = "lamlklk2002@gmail.com"
)

func NewGoogleCalendarService() (*calendar.Service, error) {
	ctx := context.Background()

	srv, err := calendar.NewService(ctx, option.WithCredentialsFile("/Users/vulcanlabs/Documents/MCP_Repo/Repo_Calendar_Weather/pkg/google_calendar/serviceaccountkey.json"))
	if err != nil {
		return nil, fmt.Errorf("unable to create Calendar client: %w", err)
	}

	return srv, nil

	// calendarList, err := srv.CalendarList.List().Do()
	// if err != nil {
	// 	log.Fatalf("Unable to retrieve calendar list: %v", err)
	// }

	// fmt.Println(calendarList)

	// calendar, err := srv.Calendars.Get(CALENDAR_ID).Do()
	// if err != nil {
	// 	log.Fatalf("Unable to retrieve calendar: %v", err)
	// }

	// fmt.Println(calendar)

	// start := time.Now().Truncate(3 * 24 * time.Hour)
	// end := start.Add(3 * 24 * time.Hour)
	// events, err := srv.Events.List(CALENDAR_ID).TimeMin(start.Format(time.RFC3339)).
	// 	TimeMax(end.Format(time.RFC3339)).
	// 	SingleEvents(true).
	// 	OrderBy("startTime").
	// 	Do()

	// if err != nil {
	// 	log.Fatalf("Unable to retrieve next ten of the user's events: %v", err)
	// }

	// fmt.Println(events)
	// return nil, nil
}
