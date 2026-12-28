package cmd

import "testing"

func TestIsNewer(t *testing.T) {
	const (
		may      = "v0.0.0-20260524105052-99fd5ab28f6b"
		december = "v0.0.0-20261220140323-d1ca53ce46bb"
	)

	tests := []struct {
		name            string
		latest, current string
		want            bool
	}{
		{"newer commit", december, may, true},
		{"same commit", december, december, false},
		{"local build is newer", may, december, false},
		{"local build with changes", december, december + "+dirty", false},
		{"first tag after commits", "v0.1.0", december, true},
		{"tags are compared as numbers", "v0.1.10", "v0.1.9", true},
		{"unknown version", december, "(devel)", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isNewer(tt.latest, tt.current); got != tt.want {
				t.Errorf("isNewer(%q, %q) = %v, want %v", tt.latest, tt.current, got, tt.want)
			}
		})
	}
}
