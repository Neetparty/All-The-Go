package logsummary

import "strings"

type Fixture struct {
	Log string `json:"log"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}

func (r *Repository) GetLog() *strings.Reader {
	return strings.NewReader(r.fixture.Log)
}
