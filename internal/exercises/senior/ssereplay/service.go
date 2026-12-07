package ssereplay

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	LastEventID       string `json:"last_event_id"`
	CancelAfterEvents int    `json:"cancel_after_events"`
}
type Output struct {
	Status       int     `json:"status"`
	Events       []Event `json:"events"`
	Unsubscribed bool    `json:"unsubscribed"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the sse replay and live continuation exercise.
//
// TODO: Parse the numeric Last-Event-ID (400 if malformed). Replay later buffered
// events, then send live events in order. IDs are consecutive: a cursor immediately
// before the oldest event can replay everything it missed. Return 409 before
// streaming if a required event has been evicted. If CancelAfterEvents is set,
// cancel after that many events and observe that the active subscription is removed
// before returning. The result must not include later events.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
