package application

import (
	"net/url"
	"strings"
	"sync"
	"time"
)

type navigationEventKey struct {
	category string
	uri      string
	origin   string
	id       uint64
}

type navigationGuard struct {
	startURL string
	windowID uint
	handler  NavigationEventHandler
	invoke   func(func())
	mu       sync.Mutex
	seen     map[navigationEventKey]time.Time
}

func newNavigationGuard(startURL string, windowID uint, handler NavigationEventHandler) *navigationGuard {
	return &navigationGuard{startURL: startURL, windowID: windowID, handler: handler, invoke: InvokeAsync, seen: make(map[navigationEventKey]time.Time)}
}

func (g *navigationGuard) setStartURL(startURL string) {
	g.mu.Lock()
	g.startURL = startURL
	g.mu.Unlock()
}

func (g *navigationGuard) allows(uri string) bool {
	g.mu.Lock()
	startURL := g.startURL
	g.mu.Unlock()
	return startURL == "" || sameOriginTuple(startURL, uri)
}

func (g *navigationGuard) dispatch(kind NavigationEventKind, uri, origin string, navigationID uint64) {
	if uri == "" || g == nil {
		return
	}
	g.mu.Lock()
	startURL := g.startURL
	if startURL == "" || sameOriginTuple(startURL, uri) || origin != "" && !sameOriginTuple(startURL, origin) {
		g.mu.Unlock()
		return
	}
	category := "external"
	if kind == NavigationNewWindow {
		category = "new-window"
	}
	keyID := navigationID
	if category == "external" {
		keyID = 0
	}
	key := navigationEventKey{category: category, uri: uri, origin: origin, id: keyID}
	now := time.Now()
	for existing, seenAt := range g.seen {
		if now.Sub(seenAt) > 5*time.Second {
			delete(g.seen, existing)
		}
	}
	if _, exists := g.seen[key]; exists {
		g.mu.Unlock()
		return
	}
	g.seen[key] = now
	handler := g.handler
	g.mu.Unlock()
	if handler == nil {
		return
	}
	event := NavigationEvent{WindowID: g.windowID, Kind: kind, URI: uri, InitiatingOrigin: origin, NavigationID: navigationID}
	if g.invoke != nil {
		g.invoke(func() { handler(event) })
	} else {
		handler(event)
	}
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
	if actualURL.User != nil || expectedURL.User != nil {
		return false
	}
	if !strings.EqualFold(expectedURL.Scheme, actualURL.Scheme) || !strings.EqualFold(expectedURL.Hostname(), actualURL.Hostname()) {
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
