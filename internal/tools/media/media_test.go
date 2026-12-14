package media

import "testing"

// TestFtoaKeepsWholeNumbers guards the bug where trimming a trailing "0" also
// shortened whole numbers: rate=10 became "1" and rate=100 became "10".
func TestFtoaKeepsWholeNumbers(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{1, "1"},
		{10, "10"},
		{20, "20"},
		{100, "100"},
		{1.5, "1.5"},
		{0.5, "0.5"},
	}
	for _, c := range cases {
		if got := ftoa(c.in); got != c.want {
			t.Errorf("ftoa(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}
