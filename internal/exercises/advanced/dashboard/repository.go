package dashboard

type Upstream struct {
	Status        int    `json:"status"`
	Body          string `json:"body"`
	WaitForCancel bool   `json:"wait_for_cancel"`
}
type Fixture struct {
	Profile         Upstream `json:"profile"`
	Orders          Upstream `json:"orders"`
	Recommendations Upstream `json:"recommendations"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
