package idempotency

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Request struct {
	Key string `json:"key"`
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}
type Input struct {
	Batches [][]Request `json:"batches"`
}
type Response struct {
	Status  int    `json:"status"`
	OrderID string `json:"order_id"`
}
type Output struct {
	Responses [][]Response `json:"responses"`
	Created   int          `json:"created"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the idempotent order creation exercise.
//
// TODO: Run requests in each batch concurrently; finish one batch before the next.
// Return the same created order for a reused key and identical payload, and 409 for a
// changed payload. The fixture records how many writes actually happened.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
