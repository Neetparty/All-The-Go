package requestlog

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	Method    string `json:"method"`
	Path      string `json:"path"`
	RequestID string `json:"request_id"`
}
type AccessLog struct {
	RequestID string `json:"request_id"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Status    int    `json:"status"`
}
type Output struct {
	ResponseID string    `json:"response_id"`
	HandlerID  string    `json:"handler_id"`
	Log        AccessLog `json:"log"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the request id and access log exercise.
//
// TODO: Use the supplied or generated request ID in the handler context, response, and
// access log. Log the request method, URL path without the query string, and actual
// status, including the implicit 200 when the handler just writes a body. Use httptest
// without touching the app router.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
