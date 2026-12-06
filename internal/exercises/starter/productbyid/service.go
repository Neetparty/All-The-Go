package productbyid

import (
	"context"
	"errors"
	"net/http"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	ID string `json:"id"`
}
type Output struct {
	Status  int      `json:"status"`
	Product *Product `json:"product"`
	Error   string   `json:"error"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the product lookup exercise.
//
// TODO: Look up a product by the ID supplied by GET /products/{id}. Return the product
// or a JSON-ready error and status.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	product, err := s.repo.GetProductById(input.ID)
	if err != nil {
		return Output{
			Status:  http.StatusNotFound,
			Product: nil,
			Error:   err.Error(),
		}, nil
	}

	return Output{
		Status:  http.StatusOK,
		Product: &product,
		Error:   "",
	}, nil
}
