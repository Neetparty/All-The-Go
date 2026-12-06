package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/Neetparty/All-The-Go/internal/dto"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

var mockOrder = []dto.Order{
	{
		Id: 1,
		Items: []dto.Items{
			{Name: "Notebook", Price: 8900, Quantity: 2},
			{Name: "Gel Pen", Price: 2500, Quantity: 3},
		},
		TotalPrice: 25300,
	},
	{
		Id: 2,
		Items: []dto.Items{
			{Name: "Desk Lamp", Price: 45900, Quantity: 1},
			{Name: "USB-C Cable", Price: 14900, Quantity: 2},
		},
		TotalPrice: 75700,
	},
	{
		Id: 3,
		Items: []dto.Items{
			{Name: "Wireless Mouse", Price: 32900, Quantity: 1},
		},
		TotalPrice: 32900,
	},
	{
		Id: 4,
		Items: []dto.Items{
			{Name: "Ceramic Mug", Price: 12900, Quantity: 2},
			{Name: "Coaster", Price: 4500, Quantity: 4},
		},
		TotalPrice: 43800,
	},
	{
		Id: 5,
		Items: []dto.Items{
			{Name: "Tote Bag", Price: 15900, Quantity: 1},
			{Name: "Sticker Pack", Price: 3900, Quantity: 2},
		},
		TotalPrice: 23700,
	},
}

func (r *OrderRepository) ListOrder(ctx context.Context, filter dto.Filter) ([]dto.Order, error) {
	orders := []dto.Order{}

	if filter.Price.Min > filter.Price.Max {
		return []dto.Order{}, fmt.Errorf("Max price will more than Min price")
	}

	if filter.Search != "" || filter.Price.Min > 0 || filter.Price.Max > 0 {
		for _, order := range mockOrder {
			passesMin := filter.Price.Min == 0 || order.TotalPrice >= filter.Price.Min
			passesMax := filter.Price.Max == 0 || order.TotalPrice <= filter.Price.Max
			if passesMin && passesMax {
				for _, item := range order.Items {
					if strings.Contains(strings.ToLower(item.Name), strings.ToLower(filter.Search)) {
						orders = append(orders, order)
						break
					}
				}
			}
		}
	} else {
		orders = mockOrder
	}

	return orders, nil
}
