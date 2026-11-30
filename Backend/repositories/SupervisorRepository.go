package repositories

import (
	"ScheduleFlow/Backend/constants"
	"ScheduleFlow/Backend/models"
	"ScheduleFlow/Backend/utils"
	"net/http"

	"github.com/jmoiron/sqlx"
)

type SupervisorRepository interface {

	//Retrieve all supervisor emails from supervisors table
	GetSupervisorEmailsDB() models.Result[[]string]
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
func (s supervisorRepository) GetSupervisorEmailsDB() models.Result[[]string] {
	supervisors := []string{}

	if err :=s.db.Select(&supervisors, constants.GetSupervisorEmails); err != nil{
		return utils.GetResult(err, http.StatusInternalServerError, supervisors)
	}

	return utils.GetResult(nil, http.StatusOK, supervisors)
}