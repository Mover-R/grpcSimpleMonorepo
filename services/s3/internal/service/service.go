package service

type Repository interface {
	GetAge(name string) (int, error)
}
type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}
func (s *Service) GetAge(name string) (int, error) {
	return s.repo.GetAge(name)
}
