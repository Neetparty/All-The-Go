package shippingfee

type Fixture struct {
	FlatFee int64 `json:"flat_fee"`
	FreeAt  int64 `json:"free_at"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}
