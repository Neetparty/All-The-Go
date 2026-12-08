package cursorpage

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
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
func (s *Service) Run(_ context.Context, input Input) (Output, error) {
	if input.Limit <= 0 {
		return Output{Status: http.StatusBadRequest}, nil
	}

	after, err := decodeCursor(input.Cursor)
	if err != nil {
		return Output{Status: http.StatusBadRequest}, nil
	}

	pages := make([][]string, 0)
	for range input.Pages {
		ids, next := s.repo.ListOrder(input.Limit, after)
		if len(ids) == 0 {
			break
		}

		pages = append(pages, ids)
		if next == nil {
			break
		}
		after = next
	}

	return Output{Status: http.StatusOK, Pages: pages}, nil
}

func decodeCursor(token string) (*Cursor, error) {
	if token == "" {
		return nil, nil
	}

	data, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, err
	}

	var payload struct {
		CreatedAt *int64 `json:"created_at"`
		ID        string `json:"id"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	if payload.CreatedAt == nil || payload.ID == "" {
		return nil, errors.New("cursor requires created_at and id")
	}

	return &Cursor{CreatedAt: *payload.CreatedAt, ID: payload.ID}, nil
}
