package main

import "testing"

func TestSupportsLanguageSelectorVersion(t *testing.T) {
	cases := []struct {
		major int
		want  bool
	}{
		{major: 6, want: false},
		{major: 7, want: true},
		{major: 8, want: true},
		{major: 9, want: false},
		{major: 0, want: false},
	}
	for _, tc := range cases {
		if got := supportsLanguageSelectorVersion(tc.major); got != tc.want {
			t.Errorf("supportsLanguageSelectorVersion(%d) = %v, want %v", tc.major, got, tc.want)
		}
	}
}
