package webhooksig

type Fixture struct {
	Secret        string `json:"secret"`
	NowUnix       int64  `json:"now_unix"`
	WindowSeconds int64  `json:"window_seconds"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
