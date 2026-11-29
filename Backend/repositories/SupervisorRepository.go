package repositories

import (
	"ScheduleFlow/Backend/constants"
	"ScheduleFlow/Backend/models"
	"ScheduleFlow/Backend/utils"
	"net/http"

	"github.com/jmoiron/sqlx"
)

type SupervisorRepository interface {

	//Retrieve all supervisors from supervisors table
	GetSupervisorsDB() models.Result[[]models.Supervisor]
}

type supervisorRepository struct {
	db *sqlx.DB
}

func NewSupervisorRepository(db *sqlx.DB) SupervisorRepository {
	return &supervisorRepository{
		db: db,
	}
}

// GetSuperVisors implements [SupervisorRepository].
func (s supervisorRepository) GetSupervisorsDB() models.Result[[]models.Supervisor] {
	supervisors := []models.Supervisor{}

	if err :=s.db.Select(&supervisors, constants.GetSupervisors); err != nil{
		return utils.GetResult(err, http.StatusInternalServerError, supervisors)
	}

	return utils.GetResult(nil, http.StatusOK, supervisors)
}