package utils

import (
	"ScheduleFlow/Backend/models"
	"fmt"
	"html/template"
	"net/http"
	"time"
)

const(
	tuesday   int = 2
	wednesday int = 3
)

func GetThankYouEmail(specialistName string, specialty string, email string) string{
	return fmt.Sprintf( `
		<b>Thank you</b></br>
		<b>%s</b>
		<b>%s Specialist, Community Outreach</b><br/>
		<div>175 Lawrence Avenue | Brooklyn, NY 11230</div>
		<div>Microsoft Teams: %s</div>
		<div style="text-decoration: underline; color: blue">%s</div>
		<div style="text-decoration: underline">www.adaptcommunitynetwork.org </div>
		<div style="font-style: italic">(formerly United Cerebral Palsy of New York City) </div><br/>
		<img src="./static/img/adaptcommunitynetwork.png" alt="" style="width: 15vw; height: auto"/>
	`, specialistName, specialty, specialistName, email)
}

func getNoon() time.Time{
	currentTime := time.Now()
	loc, _ := time.LoadLocation("America/New_York")
	
	return time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), 12, 0, 0, 0, loc)
}

//Retrieves the send date for the schedule to be sent.
func GetSendDateForEmail() time.Time {
	//Get the time zone for the east coast
	loc, _ := time.LoadLocation("America/New_York")

	currentDay := int(time.Now().Weekday())
	noon := getNoon()

	//If the current time is AFTER 12 PM on Tuesday and BEFORE 12 PM on Wednesday, the send date for the email
	//with the specialists schedule will be wednesday that week, 12 PM
	if currentDay == tuesday && time.Now().After(noon) && currentDay == wednesday && time.Now().Before(noon){
		return time.Date(
			noon.Year(), 
			noon.Month(),
			wednesday, 
			noon.Hour(), 
			noon.Minute(), 
			noon.Second(), 
			noon.Nanosecond(), 
			loc,
		)
	}

	//Subtract the day of the week from tuesday for the absolute distance from tuesday, add 7
	//and Normalize by modulo 7 to find out how far until tuesday
	daysUntilTuesday := ((tuesday - currentDay) + 7) % 7

	fmt.Println("days until tuesday:", daysUntilTuesday, "currnet day:", currentDay)

	//create a date month/day/year that represents the following tuesday from today.
	dateForNextTuesday := time.Now().AddDate(0, 0, daysUntilTuesday)

	//Finally, create the date for the following tuesday with noon as the time for email delivery.
	dateWithTime := time.Date(
		dateForNextTuesday.Year(),
		dateForNextTuesday.Month(),
		dateForNextTuesday.Day(),
		12,
		0,
		0,
		0,
		loc,
	)

	return dateWithTime
}

// WeekOfString returns a "Month D-D, YYYY" style range for the week containing t, where weeks start on Monday.
func WeekOfString(t time.Time) string {
	weekday := int(t.Weekday()) // Sunday = 0, Monday = 1, ..., Saturday = 6

	// Convert to Monday-start offset: how many days to subtract 
	// to reach this week's Monday.
	daysSinceMonday := (weekday + 6) % 7

	monday := t.AddDate(0, 0, -daysSinceMonday)
	friday := monday.AddDate(0, 0, 4)

	if monday.Month() == friday.Month() {
		// Same month: "Dec 16-20, 2024"
		return fmt.Sprintf("%s %d-%d, %d", monday.Format("Jan"), monday.Day(), friday.Day(), monday.Year())
	}

	// Spans two months: "Dec 30, 2024 - Jan 3 2025"
	return fmt.Sprintf("%s - %s", monday.Format("Jan 2, 2006"), friday.Format("Jan 2, 2006"))
}

// Helper function to allow repos to send result payloads with less text.
func GetResult[T any](err error, statusCode int, payload T) models.Result[T] {
	return models.Result[T]{
		StatusCode: statusCode,
		Err:        err,
		ResultData: payload,
	}
}

func SendHtmlError(res http.ResponseWriter, statusCode int, errorText string) {
    res.Header().Set("Content-Type", "text/html") 
    res.WriteHeader(statusCode)
	fmt.Fprintf(res, `<p style="color: red; font-weight: bold; font-size: 1.2rem; margin-top: 0.8rem;">%s</p>`, template.HTMLEscapeString(errorText))
}