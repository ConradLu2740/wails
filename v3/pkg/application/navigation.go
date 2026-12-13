package application

type NavigationEventKind string

const (
	NavigationTopLevel          NavigationEventKind = "top-level"
	NavigationNewWindow         NavigationEventKind = "new-window"
	NavigationExternalURIScheme NavigationEventKind = "external-uri-scheme"
)

type NavigationEvent struct {
	WindowID         uint
	Kind             NavigationEventKind
	URI              string
	InitiatingOrigin string
	NavigationID     uint64
}

type NavigationEventHandler func(event NavigationEvent)
