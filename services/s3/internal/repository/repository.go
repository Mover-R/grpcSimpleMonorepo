package repository

var mocmemo = map[string]int{"Denis": 20, "Roman": 19, "Kirill": 19}

type Repositry struct {
	memory map[string]int
}

type Repository interface {
	GetAge(name string) (string, error)
}

func (r *Repositry) GetAge(name string) (int, error) {
	return r.memory[name], nil
}

func NewMockRepository() *Repositry {
	repo := &Repositry{
		memory: mocmemo,
	}

	return repo
}
