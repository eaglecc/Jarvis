package wails

import "jarvis/internal/application"

type LinkFacade struct {
	service *application.LinkService
}

func NewLinkFacade(service *application.LinkService) *LinkFacade {
	return &LinkFacade{service: service}
}

func (f *LinkFacade) OpenExternalURL(value string) error {
	return f.service.OpenExternalURL(value)
}
