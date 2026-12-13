//go:build linux && cgo && !android && !server

package application

import (
	"net/url"
	"strings"
)

func linuxNavigationGuard(windowID uint) *navigationGuard {
	window, ok := globalApplication.Window.GetByID(windowID)
	if !ok || window == nil {
		return nil
	}
	webviewWindow, ok := window.(*WebviewWindow)
	if !ok {
		return nil
	}
	implementation, ok := webviewWindow.impl.(*linuxWebviewWindow)
	if !ok {
		return nil
	}
	return implementation.navigation
}

func linuxNavigationKind(uri string, popup bool) NavigationEventKind {
	if popup {
		return NavigationNewWindow
	}
	parsed, err := url.Parse(uri)
	if err == nil {
		switch strings.ToLower(parsed.Scheme) {
		case "http", "https", "wails":
			return NavigationTopLevel
		}
	}
	return NavigationExternalURIScheme
}
