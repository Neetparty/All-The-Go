package service

import (
	"context"

	"github.com/Neetparty/All-The-Go/internal/dto"
	"github.com/Neetparty/All-The-Go/internal/repository"
)

type OrderService struct {
	repo *repository.OrderRepository
}

func NewOrderService(repo *repository.OrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

func (r *OrderService) ListOrder(ctx context.Context, filter dto.Filter) []dto.Order {
	orders, err := r.repo.ListOrder(ctx, filter)
	if err != nil {
		return []dto.Order{}
	}

	return orders
}
