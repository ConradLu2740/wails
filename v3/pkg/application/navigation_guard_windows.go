//go:build windows && !server

package application

import (
	"net/url"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/webview2/pkg/edge"
)

type navigationEventKey struct {
	category string
	uri      string
	origin   string
	id       uint64
}

func (w *windowsWebviewWindow) newWindowRequested(sender *edge.ICoreWebView2, args *edge.ICoreWebView2NewWindowRequestedEventArgs) {
	_ = args.PutHandled(true)
	uri, err := args.GetUri()
	if err != nil || uri == "" {
		return
	}
	origin, _ := sender.GetSource()
	w.dispatchNavigationEvent(NavigationNewWindow, uri, origin, 0)
}

func (w *windowsWebviewWindow) launchingExternalUriScheme(sender *edge.ICoreWebView2, args *edge.ICoreWebView2LaunchingExternalUriSchemeEventArgs) {
	_ = args.PutCancel(true)
	uri, err := args.GetUri()
	if err != nil || uri == "" {
		return
	}
	origin, err := args.GetInitiatingOrigin()
	if err != nil || origin == "" || w.expectedStartURL == "" || !sameOriginTuple(w.expectedStartURL, origin) {
		return
	}
	w.dispatchNavigationEvent(NavigationExternalURIScheme, uri, origin, 0)
}

func (w *windowsWebviewWindow) dispatchNavigationEvent(kind NavigationEventKind, uri, origin string, navigationID uint64) {
	category := "external"
	if kind == NavigationNewWindow {
		category = "new-window"
	}
	keyID := navigationID
	if category == "external" {
		keyID = 0
	}
	key := navigationEventKey{category: category, uri: uri, origin: origin, id: keyID}

	w.navigationEventsMu.Lock()
	if w.navigationEvents == nil {
		w.navigationEvents = make(map[navigationEventKey]time.Time)
	}
	now := time.Now()
	for existingKey, seenAt := range w.navigationEvents {
		if now.Sub(seenAt) > 5*time.Second {
			delete(w.navigationEvents, existingKey)
		}
	}
	if _, exists := w.navigationEvents[key]; exists {
		w.navigationEventsMu.Unlock()
		return
	}
	w.navigationEvents[key] = now
	handler := w.parent.options.NavigationHandler
	w.navigationEventsMu.Unlock()

	if handler == nil {
		return
	}
	event := NavigationEvent{
		WindowID:         w.parent.id,
		Kind:             kind,
		URI:              uri,
		InitiatingOrigin: origin,
		NavigationID:     navigationID,
	}
	InvokeAsync(func() {
		handler(event)
	})
}

func sameOriginTuple(expected, actual string) bool {
	expectedURL, err := url.Parse(expected)
	if err != nil {
		return false
	}
	actualURL, err := url.Parse(actual)
	if err != nil {
		return false
	}
	if !strings.EqualFold(expectedURL.Scheme, actualURL.Scheme) || !strings.EqualFold(expectedURL.Hostname(), actualURL.Hostname()) {
		return false
	}
	if actualURL.User != nil {
		return false
	}
	return effectivePort(expectedURL) == effectivePort(actualURL)
}

func effectivePort(parsed *url.URL) string {
	if port := parsed.Port(); port != "" {
		return port
	}
	switch strings.ToLower(parsed.Scheme) {
	case "http":
		return "80"
	case "https":
		return "443"
	default:
		return ""
	}
}
