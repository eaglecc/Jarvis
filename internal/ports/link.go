package ports

type ExternalLinkOpener interface {
	OpenExternalURL(value string) error
}
