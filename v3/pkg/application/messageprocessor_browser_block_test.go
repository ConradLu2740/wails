package application

import (
	"io"
	"log/slog"
	"testing"
)

func TestBrowserRuntimeObjectIsBlockedBeforeDispatch(t *testing.T) {
	processor := NewMessageProcessor(slog.New(slog.NewTextHandler(io.Discard, nil)))
	_, err := processor.HandleRuntimeCallWithIDs(t.Context(), &RuntimeRequest{Object: browserRequest, Method: BrowserOpenURL})
	if err == nil {
		t.Fatal("expected Browser runtime object 9 to be rejected")
	}
}
