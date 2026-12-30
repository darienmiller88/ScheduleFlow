package controllers

import (
	"ScheduleFlow/Backend/middlewares"
	"ScheduleFlow/Backend/services"
	"ScheduleFlow/Backend/models"

	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
)

type settingsPageData struct{
	SpecialistData models.Specialist	
}

type homePageData struct {
	SpecialistData      models.Specialist
	SentEmails        []models.SentEmail
	NumSentEmails       int
	NumPendingSchedules int
	HasScheduleQueued   bool
}

type ViewsController struct {
	Router            *chi.Mux
	pageTemplates     map[string]*template.Template
	sessionManger     *scs.SessionManager
	standardTemplates *template.Template

	//services
	playerService            services.SpecialistService
	emailVerificationService services.EmailVerificationService
	sentEmailService         services.SentEmailService
	scheduleService          services.ScheduleService
}

func NewViewsController(
	sessionManager          *scs.SessionManager, 
	emailVerificationService services.EmailVerificationService,
	scheduleService          services.ScheduleService,
	specialistService        services.SpecialistService,
	sentEmailService         services.SentEmailService,
) *ViewsController {
	partials, _ := filepath.Glob("./templates/partials/*.html")
	pages, _ := filepath.Glob("./templates/pages/*.html")

	tmplMap := make(map[string]*template.Template)
	standardTemplates := template.Must(template.ParseGlob("templates/*.html"))

	for _, page := range pages {
		// Get page name without extension (e.g., "home", "login")
		name := strings.TrimSuffix(filepath.Base(page), ".html")

		// Build file slice specifically for THIS page: base + partials + page
		files := []string{"templates/Base.html"}

		// append the partial files to the build
		files = append(files, partials...)

		//add the page to the files to be parsed
		files = append(files, fmt.Sprintf("templates/pages/%s.html", name))

		tmplMap[name] = template.Must(template.ParseFiles(files...))
	}

	vc := &ViewsController{
		Router:            chi.NewRouter(),
		pageTemplates:     tmplMap,
		sessionManger:     sessionManager,
		standardTemplates: standardTemplates,

		//services
		emailVerificationService: emailVerificationService,
		playerService:            specialistService,
		sentEmailService:         sentEmailService,
		scheduleService:          scheduleService,
	}

	vc.registerViewRoutes()

	return vc
}

func (v *ViewsController) registerViewRoutes() {
	v.Router.With(
		middlewares.RequireAuth(v.sessionManger), 
		middlewares.CheckVerified(v.sessionManger, v.emailVerificationService),
	).Get("/home", v.homePage)

	v.Router.With(
		middlewares.RequireAuth(v.sessionManger), 
		middlewares.CheckNotVerified(v.sessionManger, v.emailVerificationService),
	).Get("/verification", v.verificationPage)

	v.Router.With(
		middlewares.RequireAuth(v.sessionManger), 
		middlewares.CheckVerified(v.sessionManger, v.emailVerificationService),
	).Get("/view-schedule", v.viewSchedule)

	v.Router.With(
		middlewares.RequireAuth(v.sessionManger), 
		middlewares.CheckVerified(v.sessionManger, v.emailVerificationService),
	).Get("/settings", v.settingsPage)

	v.Router.With(middlewares.SendBackToHome(v.sessionManger)).Get("/", v.loginPage)
	v.Router.NotFound(v.notFound)
}

func (v *ViewsController) settingsPage(res http.ResponseWriter, req *http.Request) { 
	userID := v.sessionManger.GetInt(req.Context(), "userID")
	specialistResult := v.playerService.GetSpecialistById(userID)
	
	if specialistResult.Err != nil {
		http.Error(res, "Error retrieving specialist data", http.StatusInternalServerError)
		return
	}

	data := settingsPageData{
		SpecialistData: specialistResult.ResultData,
	}

	if err := v.pageTemplates["settings"].Execute(res, data); err != nil {
		http.Error(res, "Error rendering template", http.StatusInternalServerError)
	}
}

func (v *ViewsController) viewSchedule(res http.ResponseWriter, req *http.Request) { 

}

func (v *ViewsController) homePage(res http.ResponseWriter, req *http.Request) {
	userID := v.sessionManger.GetInt(req.Context(), "userID")
	specialistResult := v.playerService.GetSpecialistById(userID)
	
	if specialistResult.Err != nil {
		http.Error(res, "Error retrieving specialist data", http.StatusInternalServerError)
		return
	}
	
	sentEmailResult := v.sentEmailService.GetAllSentEmailsBySpecialistId(userID)

	if sentEmailResult.Err != nil {
		http.Error(res, "Error retrieving sent emails", http.StatusInternalServerError)
		return
	}

	scheduleResult := v.scheduleService.GetSchedule(userID)

	if scheduleResult.Err != nil && scheduleResult.StatusCode == http.StatusInternalServerError{
		http.Error(res, scheduleResult.Err.Error(), scheduleResult.StatusCode)
		return
	}

	numPendingSchedules := 0

	//If the user has a schedule pending in the schedules table, the specialist has exactly 1 pending
	//schedule. If not, it stays 0.
	if scheduleResult.ResultData.FilePath != "" {
		numPendingSchedules = 1
	}

	pageData := homePageData{
		SpecialistData: specialistResult.ResultData,
		SentEmails:     sentEmailResult.ResultData,
		NumSentEmails:  len(sentEmailResult.ResultData),
		HasScheduleQueued: scheduleResult.ResultData.FilePath != "",
		NumPendingSchedules: numPendingSchedules,
	}

	if err := v.pageTemplates["home"].Execute(res, pageData); err != nil {
		http.Error(res, "Error rendering template", http.StatusInternalServerError)
	}
}

func (v *ViewsController) loginPage(res http.ResponseWriter, req *http.Request) {
	if err := v.pageTemplates["login"].Execute(res, nil); err != nil {
		http.Error(res, "Error rendering template", http.StatusInternalServerError)
	}
}

func (v *ViewsController) verificationPage(res http.ResponseWriter, req *http.Request) {
	if err := v.standardTemplates.ExecuteTemplate(res, "verification.html", nil); err != nil {
		http.Error(res, "Error rendering template", http.StatusInternalServerError)
	}
}

func (v *ViewsController) notFound(res http.ResponseWriter, req *http.Request) {
	res.WriteHeader(http.StatusNotFound)

	if err := v.standardTemplates.ExecuteTemplate(res, "notfound.html", nil); err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}
}
