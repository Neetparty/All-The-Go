package repository

import (
	"slices"
	"testing"

	"github.com/Neetparty/All-The-Go/internal/dto"
)

// These tests replace a shared fixture and must run serially.
func setTestOrders(t *testing.T, orders []dto.Order) {
	t.Helper()
	original := mockOrder
	t.Cleanup(func() { mockOrder = original })
	mockOrder = orders
}

func InitTestData(t *testing.T) {
	t.Helper()
	setTestOrders(t, []dto.Order{
		{
			Id: 101,
			Items: []dto.Items{
				{Name: "Notebook", Price: 12000, Quantity: 1},
			},
			TotalPrice: 12000,
		},
		{
			Id: 102,
			Items: []dto.Items{
				{Name: "Pen", Price: 3000, Quantity: 1},
			},
			TotalPrice: 3000,
		},
	})
}

func TestListAllOrder(t *testing.T) {
	InitTestData(t)

	repo := NewOrderRepository(nil)

	orders, err := repo.ListOrder(t.Context(), dto.Filter{})
	if err != nil {
		t.Fatal(err)
	}

	if len(orders) != 2 {
		t.Fatal("Failed")
	}
}

func TestListOrderWithSearch(t *testing.T) {
	InitTestData(t)

	repo := NewOrderRepository(nil)

	orders, err := repo.ListOrder(t.Context(), dto.Filter{Search: "Notebook"})
	if err != nil {
		t.Fatal(err)
	}

	if len(orders) != 1 || orders[0].Id != 101 {
		t.Fatalf("want only order 101, got %+v", orders)
	}
}

func TestListOrderWithFilterPrice(t *testing.T) {
	InitTestData(t)

	repo := NewOrderRepository(nil)

	orders, err := repo.ListOrder(t.Context(), dto.Filter{Price: dto.FilterPriceRange{Min: 0, Max: 5000}})
	if err != nil {
		t.Fatal(err)
	}

	if len(orders) != 1 || orders[0].Id != 102 {
		t.Fatalf("want only order 102, got %+v", orders)
	}
}

func TestListOrderFilterCases(t *testing.T) {
	tests := []struct {
		name    string
		filter  dto.Filter
		wantIDs []int
		wantErr bool
	}{
		{
			name:    "case-insensitive substring",
			filter:  dto.Filter{Search: "note"},
			wantIDs: []int{101},
		},
		{
			name:   "search with no match",
			filter: dto.Filter{Search: "Desk Lamp"},
		},
		{
			name:    "includes the maximum price",
			filter:  dto.Filter{Price: dto.FilterPriceRange{Max: 3000}},
			wantIDs: []int{102},
		},
		{
			name:    "includes the minimum price",
			filter:  dto.Filter{Price: dto.FilterPriceRange{Min: 12000, Max: 13000}},
			wantIDs: []int{101},
		},
		{
			name:   "excludes prices outside both bounds",
			filter: dto.Filter{Price: dto.FilterPriceRange{Min: 4000, Max: 10000}},
		},
		{
			name:    "matches both search and price",
			filter:  dto.Filter{Search: "Pen", Price: dto.FilterPriceRange{Max: 5000}},
			wantIDs: []int{102},
		},
		{
			name:   "different orders match each condition but neither matches both",
			filter: dto.Filter{Search: "Notebook", Price: dto.FilterPriceRange{Max: 5000}},
		},
		{
			name:    "rejects a reversed price range",
			filter:  dto.Filter{Price: dto.FilterPriceRange{Min: 5000, Max: 3000}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			InitTestData(t)
			repo := NewOrderRepository(nil)
			orders, err := repo.ListOrder(t.Context(), tt.filter)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ListOrder() error = %v, want error: %t", err, tt.wantErr)
			}

			gotIDs := make([]int, 0, len(orders))
			for _, order := range orders {
				gotIDs = append(gotIDs, order.Id)
			}
			if !slices.Equal(gotIDs, tt.wantIDs) {
				t.Fatalf("ListOrder() IDs = %v, want %v", gotIDs, tt.wantIDs)
			}
		})
	}
}

func TestListOrderReturnsFullOrderOnce(t *testing.T) {
	wantItems := []dto.Items{
		{Name: "Pen", Price: 3000, Quantity: 1},
		{Name: "Pen Case", Price: 4000, Quantity: 2},
		{Name: "Notebook", Price: 12000, Quantity: 1},
	}
	setTestOrders(t, []dto.Order{{Id: 101, Items: slices.Clone(wantItems), TotalPrice: 23000}})
	repo := NewOrderRepository(nil)

	orders, err := repo.ListOrder(t.Context(), dto.Filter{Search: "pen"})
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) != 1 || orders[0].Id != 101 {
		t.Fatalf("want order 101 once, got %+v", orders)
	}
	if !slices.Equal(orders[0].Items, wantItems) || orders[0].TotalPrice != 23000 {
		t.Fatalf("want the complete order and its original total, got %+v", orders[0])
	}
	if len(mockOrder) != 1 || !slices.Equal(mockOrder[0].Items, wantItems) {
		t.Fatalf("search modified the original orders: %+v", mockOrder)
	}
}
