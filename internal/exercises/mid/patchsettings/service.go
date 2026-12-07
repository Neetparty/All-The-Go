package patchsettings

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	Body string `json:"body"`
}
type Output struct {
	Settings Settings `json:"settings"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the partial settings update exercise.
//
// TODO: Use the raw PATCH body to distinguish absent keys from explicit false and null.
// Retain absent fields and clear nickname only when it is null. Return an error on
// malformed JSON or a value with the wrong type before applying any changes.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
