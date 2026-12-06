package errorstatus

type Fixture struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
	Wrapped bool   `json:"wrapped"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
