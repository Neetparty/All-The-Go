package cursorpage

import (
	"cmp"
	"slices"
)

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

type Cursor struct {
	CreatedAt int64
	ID        string
}

func NewRepository(fixture Fixture) *Repository {
	fixture.Orders = slices.Clone(fixture.Orders)
	slices.SortFunc(fixture.Orders, func(a, b Order) int {
		if byTime := cmp.Compare(b.CreatedAt, a.CreatedAt); byTime != 0 {
			return byTime
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return &Repository{fixture: fixture}
}

func (r *Repository) ListOrder(limit int, after *Cursor) ([]string, *Cursor) {
	ids := make([]string, 0, min(limit, len(r.fixture.Orders)))
	var last Order

	for _, order := range r.fixture.Orders {
		if after != nil {
			newer := order.CreatedAt > after.CreatedAt
			read := order.CreatedAt == after.CreatedAt && order.ID <= after.ID
			if newer || read {
				continue
			}
		}

		if len(ids) == limit {
			return ids, &Cursor{CreatedAt: last.CreatedAt, ID: last.ID}
		}

		ids = append(ids, order.ID)
		last = order
	}

	return ids, nil
}
