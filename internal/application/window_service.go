package application

import "jarvis/internal/ports"

type WindowService struct {
	controller ports.WindowController
}

func NewWindowService(controller ports.WindowController) *WindowService {
	return &WindowService{controller: controller}
}

func (s *WindowService) ShowChat() error {
	return s.controller.ShowChat()
}

func (s *WindowService) ShowSettings() error {
	return s.controller.ShowSettings()
}

func (s *WindowService) BeginPetDrag() error {
	return s.controller.BeginPetDrag()
}
