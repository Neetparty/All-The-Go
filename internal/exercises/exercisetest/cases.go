// Package exercisetest loads fixtures and runs exercise contracts.
package exercisetest

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

type testCase[F, I, O any] struct {
	Name          string `json:"name"`
	Fixture       *F     `json:"fixture"`
	Input         *I     `json:"input"`
	Want          *O     `json:"want"`
	WantError     bool   `json:"want_error"`
	ErrorContains string `json:"error_contains"`
}

// Run validates the fixture file, then checks each case against the exercise.
func Run[F, I, O any](
	t *testing.T,
	path string,
	notImplemented error,
	run func(context.Context, F, I) (O, error),
) {
	t.Helper()

	data, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()

	decoder := json.NewDecoder(data)
	decoder.DisallowUnknownFields()
	var cases []testCase[F, I, O]
	if err := decoder.Decode(&cases); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		t.Fatalf("expected a single JSON array in %s; trailing data: %v", path, err)
	}
	if len(cases) == 0 {
		t.Fatalf("%s does not contain any cases", path)
	}

	seen := make(map[string]bool, len(cases))
	for _, tc := range cases {
		if tc.Name == "" || seen[tc.Name] || tc.Fixture == nil || tc.Input == nil ||
			(tc.Want == nil && !tc.WantError) || (tc.ErrorContains != "" && !tc.WantError) {
			t.Fatalf("invalid case %q in %s: need a unique name, fixture, input, and expected result or error", tc.Name, path)
		}
		seen[tc.Name] = true
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			got, err := run(t.Context(), *tc.Fixture, *tc.Input)
			if errors.Is(err, notImplemented) {
				t.Skip("implement Service.Run to enable this case")
			}
			if (err != nil) != tc.WantError {
				t.Fatalf("error = %v; want an error: %t", err, tc.WantError)
			}
			if tc.ErrorContains != "" && !strings.Contains(err.Error(), tc.ErrorContains) {
				t.Fatalf("error = %q; want it to contain %q", err, tc.ErrorContains)
			}
			if tc.Want != nil && !reflect.DeepEqual(got, *tc.Want) {
				t.Errorf("output = %+v; want %+v", got, *tc.Want)
			}
		})
	}
}
