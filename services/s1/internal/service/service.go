package service

import (
	"s1/internal/models"
)

type SurnameService interface {
	GetSurname(name string) (string, error)
}

type AgeService interface {
	GetAge(name string) (int, error)
}

type Service struct {
	surnameService SurnameService
	ageService     AgeService
}

func NewService(surnameService SurnameService, ageService AgeService) *Service {
	return &Service{
		surnameService: surnameService,
		ageService:     ageService,
	}
}
func (s *Service) GetInfo(name string) (models.Info, error) {
	surname, err := s.surnameService.GetSurname(name)
	if err != nil {
		return models.Info{}, err
	}

	age, err := s.ageService.GetAge(name)
	if err != nil {
		return models.Info{}, err
	}

	return models.Info{
		Name:    name,
		Surname: surname,
		Age:     age,
	}, nil
}
