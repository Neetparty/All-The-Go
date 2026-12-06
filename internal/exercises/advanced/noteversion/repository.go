package noteversion

type Note struct {
	Text    string `json:"text"`
	Version int    `json:"version"`
}
type Fixture struct {
	Notes map[string]Note `json:"notes"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
