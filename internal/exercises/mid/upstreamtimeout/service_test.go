package upstreamtimeout

import (
	"context"
	"testing"

	"github.com/Neetparty/All-The-Go/internal/exercises/exercisetest"
)

func TestExercise(t *testing.T) {
	exercisetest.Run(t, "testdata/cases.json", ErrNotImplemented, func(ctx context.Context, fixture Fixture, input Input) (Output, error) {
		return NewService(NewRepository(fixture)).Run(ctx, input)
	})
}
