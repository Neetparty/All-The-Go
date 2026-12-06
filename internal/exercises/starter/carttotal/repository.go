package carttotal

type Fixture struct {
	Prices map[string]int64 `json:"prices"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

type Data struct{}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}

func (r *Repository) CartTotal(sku string, quantity int64) (int64, bool) {
	if sku == "" || quantity < 1 {
		return 0, true
	}

	price, exit := r.fixture.Prices[sku]
	if !exit {
		return 0, true
	}

	return price * quantity, false
}
