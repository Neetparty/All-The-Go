package configreload

type Config struct {
	TimeoutMS   int `json:"timeout_ms"`
	MaxAttempts int `json:"max_attempts"`
}
type Fixture struct {
	Initial Config `json:"initial"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
