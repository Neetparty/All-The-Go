package productbyid

import "fmt"

type Product struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price int64  `json:"price"`
}
type Fixture struct {
	Products map[string]Product `json:"products"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}

func (r *Repository) GetProductById(id string) (Product, error) {
	var product Product

	for _, item := range r.fixture.Products {
		if item.ID == id {
			product = item
		}
	}

	if product.ID == "" {
		return product, fmt.Errorf("not_found")
	}

	return product, nil
}
