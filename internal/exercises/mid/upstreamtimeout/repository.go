package upstreamtimeout

type Fixture struct {
	Status        int    `json:"status"`
	Body          string `json:"body"`
	WaitForCancel bool   `json:"wait_for_cancel"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
