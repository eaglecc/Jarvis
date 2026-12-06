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
		{name: "antenna", x: 140, y: 72, want: true},
		{name: "removed drag hint area", x: 140, y: 20, want: false},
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

func TestFullScreenNotificationStates(t *testing.T) {
	tests := []struct {
		state uint32
		want  bool
	}{
		{state: qunsBusy, want: true},
		{state: qunsRunningD3DFullScreen, want: true},
		{state: qunsPresentationMode, want: true},
		{state: 5, want: false},
		{state: 7, want: false},
	}

	for _, test := range tests {
		if got := shouldHideForNotificationState(test.state); got != test.want {
			t.Fatalf("shouldHideForNotificationState(%d) = %v, want %v", test.state, got, test.want)
		}
	}
}

func TestClampWindowPosition(t *testing.T) {
	if got := clamp(10, 20, 100); got != 20 {
		t.Fatalf("clamp low = %d", got)
	}
	if got := clamp(110, 20, 100); got != 100 {
		t.Fatalf("clamp high = %d", got)
	}
	if got := clamp(60, 20, 100); got != 60 {
		t.Fatalf("clamp middle = %d", got)
	}
}

func TestPetDragPositionUsesCursorDelta(t *testing.T) {
	startBounds := rect{Left: 100, Top: 200, Right: 380, Bottom: 520}
	startCursor := point{X: 250, Y: 300}
	currentCursor := point{X: 290, Y: 340}

	x, y := calculateDragPosition(startBounds, startCursor, currentCursor)
	if x != 140 || y != 240 {
		t.Fatalf("drag position = (%d, %d), want (140, 240)", x, y)
	}
}
