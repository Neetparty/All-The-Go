package documentaccess

type Document struct {
	OwnerID string `json:"owner_id"`
}
type Fixture struct {
	Documents map[string]Document `json:"documents"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
