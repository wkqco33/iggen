package exitcode

import "testing"

// The numeric values are a CLI contract documented in README.md; pin them so a
// reordering of the constants cannot silently change the process exit code.
func TestExitCodeValues(t *testing.T) {
	cases := []struct {
		name string
		got  int
		want int
	}{
		{"OK", OK, 0},
		{"Error", Error, 1},
		{"UsageError", UsageError, 2},
		{"NetworkError", NetworkError, 3},
		{"PartialFailure", PartialFailure, 4},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("exitcode.%s = %d, want %d", tc.name, tc.got, tc.want)
		}
	}
}
