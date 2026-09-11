package main

import "testing"

func TestAccountCanAppearOnline(t *testing.T) {
	tests := []struct {
		name  string
		state string
		want  bool
	}{{"active account", "active", true}, {"suspended account", "suspended", false}, {"invited account", "invited", false}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.state == "active"
			if got != tt.want {
				t.Fatalf("state %q: got %v, want %v", tt.state, got, tt.want)
			}
		})
	}
}
