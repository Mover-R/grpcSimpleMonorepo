package service

type Repository interface {
	GetSurname(name string) (string, error)
}
type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}
func (s *Service) GetSurname(name string) (string, error) {
	return s.repo.GetSurname(name)
}
