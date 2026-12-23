package postgres

import "testing"

func TestEscapeLikeMatchesWildcardsLiterally(t *testing.T) {
	cases := map[string]string{
		"print":       "print",
		"100% cotton": `100\% cotton`,
		"a_b":         `a\_b`,
		`back\slash`:  `back\\slash`,
	}
	for input, want := range cases {
		if got := escapeLike(input); got != want {
			t.Errorf("escapeLike(%q) = %q, want %q", input, got, want)
		}
	}
}
