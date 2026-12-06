package configdefaults

import (
	"fmt"
	"strconv"
	"time"
)

type Fixture struct {
	Env map[string]string `json:"env"`
}

// Repository holds the mock dependency data for one exercise run.
type Repository struct {
	fixture Fixture
}

var (
	defaultPort    = 8080
	defaultTimeout = 2000
)

func NewRepository(fixture Fixture) *Repository {
	return &Repository{fixture: fixture}
}

func (r *Repository) LoadEnv() (Output, error) {
	out := Output{
		Port:      defaultPort,
		TimeoutMS: int64(defaultTimeout),
	}

	if raw, ok := r.fixture.Env["PORT"]; ok {
		port, err := strconv.Atoi(raw)
		if err != nil || port < 1 || port > 65535 {
			return Output{}, fmt.Errorf("PORT")
		}
		out.Port = port
	}

	if raw, ok := r.fixture.Env["REQUEST_TIMEOUT"]; ok {
		timeout, err := time.ParseDuration(raw)
		if err != nil || timeout == 0 {
			return Output{}, fmt.Errorf("REQUEST_TIMEOUT")
		}
		out.TimeoutMS = int64(timeout.Milliseconds())
	}

	return out, nil
}
