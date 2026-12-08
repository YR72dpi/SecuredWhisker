package repository

import (
	"testing"
	"time"
)

func TestParseRelativeAge(t *testing.T) {
	cases := []struct {
		expr string
		unit time.Duration
		n    int
	}{
		{"-1 week", 7 * 24 * time.Hour, -1},
		{"-1 day", 24 * time.Hour, -1},
		{"-2 days", 24 * time.Hour, -2},
		{"-3 hours", time.Hour, -3},
	}

	for _, tc := range cases {
		t.Run(tc.expr, func(t *testing.T) {
			before := time.Now()
			got, err := parseRelativeAge(tc.expr)
			if err != nil {
				t.Fatalf("parseRelativeAge(%q) failed: %v", tc.expr, err)
			}
			expected := before.Add(tc.unit * time.Duration(tc.n))
			diff := got.Sub(expected)
			if diff < 0 {
				diff = -diff
			}
			if diff > 2*time.Second {
				t.Fatalf("parseRelativeAge(%q) = %v, expected close to %v", tc.expr, got, expected)
			}
		})
	}
}

func TestParseRelativeAge_RejectsUnsupportedExpressions(t *testing.T) {
	if _, err := parseRelativeAge("not-a-valid-expression"); err == nil {
		t.Fatal("expected an error for an unsupported expression")
	}
}
