package stockreserve

type Fixture struct {
	Stock map[string]int `json:"stock"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
