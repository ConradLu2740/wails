//go:build windows && !server

package application

import (
	"time"

	"github.com/wailsapp/wails/v3/internal/webview2/pkg/edge"
)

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
