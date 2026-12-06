package workerpool

type Fixture struct {
	SlowJob    string `json:"slow_job"`
	FastJob    string `json:"fast_job"`
	FailingJob string `json:"failing_job"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
