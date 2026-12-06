package jobretry

type Attempt struct {
	Error string `json:"error"`
}
type Fixture struct {
	AttemptsByJob map[string][]Attempt `json:"attempts_by_job"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
