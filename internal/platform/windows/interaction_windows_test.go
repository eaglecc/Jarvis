//go:build windows

package windows

import "testing"

func TestPointIsInsidePet(t *testing.T) {
	tests := []struct {
		name string
		x    int
		y    int
		want bool
	}{
		{name: "body center", x: 140, y: 180, want: true},
		{name: "drag hint", x: 140, y: 20, want: true},
		{name: "top left corner", x: 4, y: 4, want: false},
		{name: "bottom right corner", x: 276, y: 316, want: false},
		{name: "left of body", x: 10, y: 180, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := pointIsInsidePet(test.x, test.y, 280, 320)
			if got != test.want {
				t.Fatalf("pointIsInsidePet(%d, %d) = %v, want %v", test.x, test.y, got, test.want)
			}
		})
	}
}
