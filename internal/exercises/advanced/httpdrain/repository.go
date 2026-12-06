package httpdrain

type Fixture struct {
	Path          string `json:"path"`
	HandlerStatus int    `json:"handler_status"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
