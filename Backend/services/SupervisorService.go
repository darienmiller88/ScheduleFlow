package services

import (
	"ScheduleFlow/Backend/models"
	"ScheduleFlow/Backend/repositories"
)

type SupervisorService interface {

	//Get all supervisors from db
	GetSupervisors() models.Result[[]models.Supervisor]
}

type supervisorService struct {
	supervisorRepository repositories.SupervisorRepository
}

func NewSupervisorService(supervisorRepository repositories.SupervisorRepository) SupervisorService {
	return &supervisorService{
		supervisorRepository: supervisorRepository,
	}
}

// GetSupervisors implements [SupervisorService].
func (s *supervisorService) GetSupervisors() models.Result[[]models.Supervisor] {
	return s.supervisorRepository.GetSupervisorsDB()
}
