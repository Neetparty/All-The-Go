package credittransfer

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Transfer struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Amount int64  `json:"amount"`
}
type Input struct {
	Batches [][]Transfer `json:"batches"`
}
type Output struct {
	Balances  map[string]int64 `json:"balances"`
	Succeeded int              `json:"succeeded"`
	Rejected  int              `json:"rejected"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the atomic credit transfer exercise.
//
// TODO: Run transfers within each batch concurrently and wait before the next batch.
// Update both balances atomically. Insufficient funds must leave both balances
// unchanged. Reject nonpositive amounts or a missing account before moving any
// funds. Avoid deadlock when directions are reversed.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
