package services

import (
	"ScheduleFlow/Backend/models"
	"ScheduleFlow/Backend/repositories"
)

type SupervisorService interface {

	//Get all supervisors from db
	GetSupervisorEmails() models.Result[[]string]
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
func (s *supervisorService) GetSupervisorEmails() models.Result[[]string] {
	return s.supervisorRepository.GetSupervisorEmailsDB()
}
