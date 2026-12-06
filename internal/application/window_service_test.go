package application

import "testing"

type recordingWindowController struct {
	petDragCount int
}

func (c *recordingWindowController) ShowChat() error {
	return nil
}

func (c *recordingWindowController) ShowSettings() error {
	return nil
}

func (c *recordingWindowController) BeginPetDrag() error {
	c.petDragCount++
	return nil
}

func TestWindowServiceBeginsPetDrag(t *testing.T) {
	controller := &recordingWindowController{}
	service := NewWindowService(controller)

	if err := service.BeginPetDrag(); err != nil {
		t.Fatalf("BeginPetDrag() error = %v", err)
	}
	if controller.petDragCount != 1 {
		t.Fatalf("BeginPetDrag() calls = %d, want 1", controller.petDragCount)
	}
}
