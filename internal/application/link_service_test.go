package application

import "testing"

type recordingLinkOpener struct {
	opened string
	calls  int
}

func (o *recordingLinkOpener) OpenExternalURL(value string) error {
	o.opened = value
	o.calls++
	return nil
}

func TestLinkServiceValidatesBeforeOpening(t *testing.T) {
	opener := &recordingLinkOpener{}
	service := NewLinkService(opener)

	if err := service.OpenExternalURL("https://example.com/docs"); err != nil {
		t.Fatalf("OpenExternalURL() error = %v", err)
	}
	if opener.opened != "https://example.com/docs" {
		t.Fatalf("opened URL = %q", opener.opened)
	}

	if err := service.OpenExternalURL("javascript:alert(1)"); err == nil {
		t.Fatal("OpenExternalURL() accepted javascript URL")
	}
	if opener.calls != 1 {
		t.Fatalf("opener calls = %d, want 1", opener.calls)
	}
}
