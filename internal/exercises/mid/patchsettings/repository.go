package patchsettings

type Settings struct {
	Newsletter bool    `json:"newsletter"`
	Nickname   *string `json:"nickname"`
}
type Fixture struct {
	Current Settings `json:"current"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
