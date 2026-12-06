package createuser

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	Body string `json:"body"`
}
type Output struct {
	Status int `json:"status"`
}

type Service struct {
	repo *Repository
}

type Request struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the strict user json exercise.
//
// TODO: Decode a raw POST /users body. Require non-blank name and email, reject
// malformed JSON, missing values, and unknown keys. Return the status to use at the HTTP
// boundary.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	var req Request

	decoder := json.NewDecoder(bytes.NewReader([]byte(input.Body)))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		return Output{Status: http.StatusBadRequest}, nil
	}

	if strings.TrimSpace(req.Email) == "" || strings.TrimSpace(req.Name) == "" {
		return Output{Status: http.StatusBadRequest}, nil
	}

	s.repo.CreateUser(req.Email)

	return Output{Status: http.StatusCreated}, nil
}
