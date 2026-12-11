package main

import "testing"

func TestFormatConfidenceBounds(t *testing.T) {
	cases := []struct {
		name string
		in   float64
		want string
	}{
		{name: "zero", in: 0, want: ""},
		{name: "half", in: 0.5, want: "0.5"},
		{name: "one", in: 1, want: "1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatConfidence(tc.in); got != tc.want {
				t.Fatalf("formatConfidence(%v) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
