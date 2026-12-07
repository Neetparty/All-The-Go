package logsummary

import (
	"bufio"
	"context"
	"errors"
	"strings"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type (
	Input  struct{}
	Output struct {
		Info    int `json:"info"`
		Warn    int `json:"warn"`
		Error   int `json:"error"`
		Invalid int `json:"invalid"`
	}
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

var (
	ERROR = "ERROR"
	WARN  = "WARN"
	INFO  = "INFO"
)

// Run is the entry point for the streaming log summary exercise.
//
// TODO: Read the fixture through an io.Reader. Count INFO, WARN, ERROR, and malformed
// lines. Continue reading after malformed lines.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	var output Output

	logs := s.repo.GetLog()

	scanner := bufio.NewScanner(logs)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, ERROR) {
			output.Error += 1
		} else if strings.HasPrefix(line, WARN) {
			output.Warn += 1
		} else if strings.HasPrefix(line, INFO) {
			output.Info += 1
		} else {
			output.Invalid += 1
		}
	}

	return output, nil
}
