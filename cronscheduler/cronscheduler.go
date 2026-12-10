package cronscheduler

import (
	"ScheduleFlow/Backend/models"
	"ScheduleFlow/Backend/services"
	"ScheduleFlow/Backend/utils"
	"fmt"
	"slices"
	"strings"
	"time"
	"log"

	"github.com/google/uuid"


	"github.com/go-co-op/gocron/v2"
)

func NewSchedulerForSendingEmails(
	scheduleService services.ScheduleService, 
	supervisorService services.SupervisorService,
	specialistService services.SpecialistService,
	emailSendService services.EmailSendService,
) gocron.Scheduler{
	s, _ := gocron.NewScheduler()
	date := utils.GetSendDateForEmail()

	s.NewJob(
		gocron.WeeklyJob(1, gocron.NewWeekdays(date.Weekday()), gocron.NewAtTimes(gocron.NewAtTime(12,0, 0))),
		gocron.NewTask(
			func() error{
				schedulesResult := scheduleService.GetAllSchedules()
				
				if schedulesResult.Err != nil {
					return schedulesResult.Err
				}

				supervisorResult := supervisorService.GetSupervisorEmails()

				if supervisorResult.Err != nil {
					return schedulesResult.Err
				}

				specialistsResult := specialistService.GetAllSpecialists()

				if specialistsResult.Err != nil {
					return specialistsResult.Err
				}
				//f5ft
				specialistMap := make(map[int]models.Specialist)

				//Create a map that assigns specialist id to email so it can be indexed into belowe
				for _, specialist := range specialistsResult.ResultData{
					specialistMap[specialist.ID] = specialist
				}

				//I do not want to expose the email of the supervisors, so I will extract the one I need
				//from the supervisors table
				toEmail := ""

				//Check each email to find the one that begins with "m" (it's a secret lol)
				for _, email := range supervisorResult.ResultData{
					if strings.HasPrefix(email, "m") {
						toEmail = email
					}
				}

				//Generate cc list by excluding the "to" email
				ccList := slices.DeleteFunc(supervisorResult.ResultData, func(email string) bool {
					return strings.HasPrefix(email, "m")
				})

				for _, schedule := range schedulesResult.ResultData {
					specialist := specialistMap[schedule.ID]
					weekOfSchedule := utils.WeekOfString(time.Now().AddDate(0, 0, 7))//offset by 7 for next week

					emailSendService.SendEmailToSupervisors(services.EmailRequest{
						From: "Automated <noreply@darienmiller.com>",
						To: []string{toEmail},
						CC: ccList,
						ReplyTo: specialistMap[schedule.ID].Email,
						Subject: fmt.Sprintf("%s - schedule for %s", specialist.FirstName + " " + specialist.LastName, weekOfSchedule),
					})
					log.Printf("sche %v", schedule)
				}

				return nil
			},
		),
		gocron.WithName("send-weekly-schedules"),
		gocron.WithEventListeners(
			gocron.AfterJobRunsWithError(func(jobID uuid.UUID, jobName string, err error) {
				log.Printf("job %q failed: %v", jobName, err)
			}),
			gocron.AfterJobRunsWithPanic(func(jobID uuid.UUID, jobName string, recoverData any) {
				log.Printf("job %q panicked: %v", jobName, recoverData)
			}),
		),
	)


	return s
}

