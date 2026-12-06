package cursorpage

type Order struct {
	ID        string `json:"id"`
	CreatedAt int64  `json:"created_at"`
}
type Fixture struct {
	Orders []Order `json:"orders"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
