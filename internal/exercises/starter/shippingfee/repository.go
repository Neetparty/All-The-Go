package shippingfee

import "fmt"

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

func (r *Repository) GetFee(subtotal int64) (int64, error) {
	if subtotal < 0 {
		return 0, fmt.Errorf("Error")
	}

	if subtotal >= r.fixture.FreeAt {
		return 0, nil
	}

	return r.fixture.FlatFee, nil
}
