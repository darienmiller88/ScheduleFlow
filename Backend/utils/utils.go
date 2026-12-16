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

func GetScheduledEmailHtml(specialist models.Specialist) string {
	return fmt.Sprintf(`
		<div>Good afternoon,</div><br/>
		<div>Here is my schedule for next week.</div><br/>
		<strong>Thank you,</strong><br/>
		<strong>%s</strong><br/>
		<strong>%s Specialist, Community Outreach</strong><br/>

		<div>175 Lawrence Avenue | Brooklyn, NY 11230</div>
		<div>Microsoft Teams: %s</div>
		<a href="mailto:%s">%s</a>
		<div><a href="https://www.adaptcommunitynetwork.org">www.adaptcommunitynetwork.org</a></div>
		<div style="font-style: italic">(formerly United Cerebral Palsy of New York City)</div>
		<br/>

		<table role="presentation" cellpadding="0" cellspacing="0" border="0"
			style="border-collapse: collapse; width: 600px; max-width: 100%;">

			<!-- Main ADAPT logo -->
			<tr>
				<td colspan="4" align="left" style="padding-bottom: 8px;">
					<img
						src="https://res.cloudinary.com/dkoxyxhgx/image/upload/f_auto/q_auto/adaptcommunitynetwork_zx1ruk.png"
						alt="ADAPT Community Network"
						width="400"
						style="display: block; width: 400px; max-width: 100%; height: auto; border: 0;"
					/>
				</td>
			</tr>

			<!-- Accreditation logos -->
			<tr>
				<td width="25%" align="left" valign="middle">
					<img
						src="https://res.cloudinary.com/dkoxyxhgx/image/upload/v1797262779/carf_r3x6ea.png"
						alt="CARF"
						width="75"
						style="display: block; width: 75px; height: auto; border: 0;"
					/>
				</td>

				<td width="25%" align="left" valign="middle">
					<img
						src="https://res.cloudinary.com/dkoxyxhgx/image/upload/v1797262769/cql_ylkzk4.png"
						alt="CQL"
						width="100"
						style="display: block; width: 100px; height: auto; border: 0;"
					/>
				</td>

				<td width="25%" align="left" valign="middle">
					<img
						src="https://res.cloudinary.com/dkoxyxhgx/image/upload/v1797262756/ncqa_p6cv3r.png"
						alt="NCQA"
						width="85"
						style="display: block; width: 85px; height: auto; border: 0;"
					/>
				</td>

				<td width="25%" align="left" valign="middle">
					<img
						src="https://res.cloudinary.com/dkoxyxhgx/image/upload/v1797262749/naset_ylajbz.png"
						alt="NASET"
						width="150"
						style="display: block; width: 150px; height: auto; border: 0;"
					/>
				</td>
			</tr>
		</table>

		<br/>

		<strong style="font-style: italic">
			The mission of ADAPT Community Network is empowering<br/>
			people through innovative solutions, one person at a time.
		</strong>
	`,  specialist.FirstName+" "+specialist.LastName, 
		specialist.Specialty,
		specialist.FirstName+" "+specialist.LastName,
		specialist.Email, 
		specialist.Email,
	)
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