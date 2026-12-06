package ttlcache

type Fixture struct {
	ValuesByKey map[string][]string `json:"values_by_key"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
