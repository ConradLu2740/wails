//go:build linux && cgo && !android && !server

package application

import "testing"

func TestLinuxNavigationKindClassifiesTopLevelPopupAndSchemes(t *testing.T) {
	for _, test := range []struct {
		uri   string
		popup bool
		want  NavigationEventKind
	}{
		{uri: "wails://localhost:9245/path", want: NavigationTopLevel},
		{uri: "https://example.com/", want: NavigationTopLevel},
		{uri: "https://example.com/", popup: true, want: NavigationNewWindow},
		{uri: "mailto:test@example.com", want: NavigationExternalURIScheme},
		{uri: "file:///C:/secret", popup: true, want: NavigationNewWindow},
	} {
		if got := linuxNavigationKind(test.uri, test.popup); got != test.want {
			t.Fatalf("linuxNavigationKind(%q, %v) = %q, want %q", test.uri, test.popup, got, test.want)
		}
	}
}
