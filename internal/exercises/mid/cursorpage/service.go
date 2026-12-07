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
// consecutive pages; pass the returned cursor into the next page. Stop at the end
// without adding an empty page; an empty collection returns an empty list of pages.
// A nonpositive limit or invalid cursor maps to HTTP 400. The encoding is up to you.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
