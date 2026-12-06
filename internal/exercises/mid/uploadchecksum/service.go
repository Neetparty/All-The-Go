package uploadchecksum

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	Body string `json:"body"`
}
type Output struct {
	Status int    `json:"status"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the streaming upload checksum exercise.
//
// TODO: Read the upload body as a stream, enforce the byte limit, and compute a SHA-256
// hex digest as it is read. Report status 413 if the limit is exceeded.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
