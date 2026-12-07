package readretry

type Response struct {
	Status int    `json:"status"`
	Body   string `json:"body"`
}
type Fixture struct {
	Responses []Response `json:"responses"`
	// CancelAfterAttempt cancels the context after the numbered response is received.
	CancelAfterAttempt int `json:"cancel_after_attempt"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
