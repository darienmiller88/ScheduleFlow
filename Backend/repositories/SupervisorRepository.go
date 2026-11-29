package repositories

import (
	"ScheduleFlow/Backend/models"

	"github.com/jmoiron/sqlx"
)

type SupervisorRepository interface {

	//Retrieve all supervisors from supervisors table
	GetSupervisors() models.Result[models.Supervisor]
}

type supervisorRepository struct {
	db *sqlx.DB
}

func NewSupervisorRepository(db *sqlx.DB) SupervisorRepository {
	return supervisorRepository{
		db: db,
	}
}

// GetSuperVisors implements [SupervisorRepository].
func (s supervisorRepository) GetSupervisors() models.Result[models.Supervisor] {
	panic("unimplemented")
}