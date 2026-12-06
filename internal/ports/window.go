package ports

type WindowController interface {
	ShowChat() error
	ShowSettings() error
	BeginPetDrag() error
}
