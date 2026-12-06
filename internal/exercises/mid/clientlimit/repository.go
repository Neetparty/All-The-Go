package clientlimit

type Fixture struct {
	Capacity      int   `json:"capacity"`
	RefillTokens  int   `json:"refill_tokens"`
	RefillEveryMS int64 `json:"refill_every_ms"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
