package documentaccess

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Identity struct {
	UserID string `json:"user_id"`
	Admin  bool   `json:"admin"`
}
type Input struct {
	DocumentID string    `json:"document_id"`
	Identity   *Identity `json:"identity"`
}
type Output struct {
	Status int `json:"status"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the document access control exercise.
//
// TODO: Treat identity as an input from authentication. Distinguish unauthenticated,
// forbidden, missing-document, and allowed requests. Only the document owner or admin
// can read it. Authenticate before looking up the document.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
