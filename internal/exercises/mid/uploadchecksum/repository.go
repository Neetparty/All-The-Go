package uploadchecksum

type Fixture struct {
	MaxBytes int64 `json:"max_bytes"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
