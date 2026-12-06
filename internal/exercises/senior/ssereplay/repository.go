package ssereplay

type Event struct {
	ID    int64  `json:"id"`
	State string `json:"state"`
}
type Fixture struct {
	Buffer []Event `json:"buffer"`
	Live   []Event `json:"live"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
