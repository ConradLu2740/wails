package application

import (
	"testing"
	"time"
)

func TestNavigationGuardAllowsOwnOriginReloadAndRedirect(t *testing.T) {
	events := make(chan NavigationEvent, 4)
	guard := newNavigationGuard("wails://localhost:9245/", 1, func(event NavigationEvent) { events <- event })
	guard.invoke = func(callback func()) { callback() }
	if !guard.allows("wails://localhost:9245/#hash") {
		t.Fatal("own-origin reload was blocked")
	}
	guard.dispatch(NavigationTopLevel, "wails://localhost:9245/#hash", "wails://localhost:9245", 0)
	select {
	case event := <-events:
		t.Fatalf("own-origin navigation dispatched: %+v", event)
	default:
	}
}

func TestNavigationGuardCancelsAndDispatchesExternalTargetsOnce(t *testing.T) {
	for _, test := range []struct {
		kind   NavigationEventKind
		uri    string
		origin string
	}{
		{kind: NavigationTopLevel, uri: "https://example.com/", origin: "wails://localhost:9245"},
		{kind: NavigationTopLevel, uri: "http://example.com/", origin: "wails://localhost:9245"},
		{kind: NavigationExternalURIScheme, uri: "mailto:test@example.com", origin: "wails://localhost:9245"},
		{kind: NavigationNewWindow, uri: "tel:+123", origin: "wails://localhost:9245"},
		{kind: NavigationNewWindow, uri: "file:///C:/secret", origin: "wails://localhost:9245"},
	} {
		t.Run(test.uri, func(t *testing.T) {
			events := make(chan NavigationEvent, 4)
			guard := newNavigationGuard("wails://localhost:9245/", 1, func(event NavigationEvent) { events <- event })
			guard.invoke = func(callback func()) { callback() }
			guard.invoke = func(callback func()) { callback() }
			if guard.allows(test.uri) {
				t.Fatal("external navigation was allowed")
			}
			guard.dispatch(test.kind, test.uri, test.origin, 0)
			guard.dispatch(test.kind, test.uri, test.origin, 0)
			select {
			case event := <-events:
				if event.Kind != test.kind || event.URI != test.uri || event.InitiatingOrigin != test.origin {
					t.Fatalf("event = %+v", event)
				}
			case <-time.After(time.Second):
				t.Fatal("external navigation was not dispatched")
			}
			select {
			case event := <-events:
				t.Fatalf("duplicate navigation dispatched: %+v", event)
			case <-time.After(20 * time.Millisecond):
			}
		})
	}
}

func TestNavigationGuardRedirectFromOwnOriginDispatchesOnce(t *testing.T) {
	events := make(chan NavigationEvent, 2)
	guard := newNavigationGuard("wails://localhost:9245/", 1, func(event NavigationEvent) { events <- event })
	guard.invoke = func(callback func()) { callback() }
	if !guard.allows("wails://localhost:9245/start") {
		t.Fatal("own-origin redirect source was blocked")
	}
	guard.dispatch(NavigationTopLevel, "https://example.com/redirected", "wails://localhost:9245", 0)
	guard.dispatch(NavigationTopLevel, "https://example.com/redirected", "wails://localhost:9245", 0)
	select {
	case event := <-events:
		if event.URI != "https://example.com/redirected" {
			t.Fatalf("redirect event = %+v", event)
		}
	case <-time.After(time.Second):
		t.Fatal("redirect was not dispatched")
	}
	select {
	case event := <-events:
		t.Fatalf("duplicate redirect dispatched: %+v", event)
	case <-time.After(20 * time.Millisecond):
	}
}

func TestNavigationGuardRejectsWrongInitiatingOrigin(t *testing.T) {
	events := make(chan NavigationEvent, 1)
	guard := newNavigationGuard("http://wails.localhost:9245/", 1, func(event NavigationEvent) { events <- event })
	guard.invoke = func(callback func()) { callback() }
	guard.dispatch(NavigationTopLevel, "https://example.com", "https://attacker.example", 0)
	select {
	case event := <-events:
		t.Fatalf("wrong-origin navigation dispatched: %+v", event)
	default:
	}
}

func TestSameOriginTupleWailsAndHTTP(t *testing.T) {
	for _, test := range []struct {
		expected string
		actual   string
		want     bool
	}{
		{expected: "wails://localhost:9245/", actual: "wails://localhost:9245/path", want: true},
		{expected: "wails://localhost/", actual: "wails://localhost/path", want: true},
		{expected: "wails://localhost:9245/", actual: "wails://localhost:9246/path", want: false},
		{expected: "http://wails.localhost/", actual: "http://wails.localhost/path", want: true},
		{expected: "http://wails.localhost:80/", actual: "http://wails.localhost/path", want: true},
		{expected: "http://wails.localhost/", actual: "http://user@wails.localhost/path", want: false},
	} {
		if got := sameOriginTuple(test.expected, test.actual); got != test.want {
			t.Fatalf("sameOriginTuple(%q, %q) = %v", test.expected, test.actual, got)
		}
	}
}
