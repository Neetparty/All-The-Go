package cursorpage

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	Limit  int    `json:"limit"`
	Pages  int    `json:"pages"`
	Cursor string `json:"cursor"`
}
type Output struct {
	Status int        `json:"status"`
	Pages  [][]string `json:"pages"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the order cursor pagination exercise.
//
// TODO: Sort by created_at descending, then ID ascending for ties. The fixture asks for
// consecutive pages; pass the returned cursor into the next page. Invalid external
// cursors map to HTTP 400. No specific cursor encoding is required.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
