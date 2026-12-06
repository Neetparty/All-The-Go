package readretry

type Response struct {
	Status int    `json:"status"`
	Body   string `json:"body"`
}
type Fixture struct {
	Responses []Response `json:"responses"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
