package createuser

type Fixture struct {
	ExistingEmails []string `json:"existing_emails"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}

func (r *Repository) CreateUser(email string) {
	r.fixture.ExistingEmails = append(r.fixture.ExistingEmails, email)
}
