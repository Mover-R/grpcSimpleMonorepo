package repository

var mocmemo = map[string]string{"Denis": "Tugov", "Roman": "Buzhor", "Kirill": "Stepovoy"}

type Repositry struct {
	memory map[string]string
}

type Repository interface {
	GetSurname(name string) (string, error)
}

func (r *Repositry) GetSurname(name string) (string, error) {
	return r.memory[name], nil
}

func NewMockRepository() *Repositry {
	repo := &Repositry{
		memory: mocmemo,
	}

	return repo
}
