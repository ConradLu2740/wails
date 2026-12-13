//go:build testopener

package browser

import "testing"

func TestOpenURLHookFailsClosedWithoutHook(t *testing.T) {
	ResetOpenURLHook()
	if err := OpenURL("https://example.com"); err == nil {
		t.Fatal("expected an error when no test opener hook is installed")
	}
	snapshot := OpenURLHookSnapshot()
	if snapshot.DirectRuntimeOpenCount != 1 || snapshot.UnhandledOpenCount != 1 || snapshot.RealOpenCount != 0 {
		t.Fatalf("unexpected snapshot: %+v", snapshot)
	}
}

func TestOpenURLHookInterceptsBeforePlatformOpen(t *testing.T) {
	ResetOpenURLHook()
	restore := InstallOpenURLHook(func(string) error { return nil })
	defer restore()
	if err := OpenURL("https://example.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	snapshot := OpenURLHookSnapshot()
	if snapshot.DirectRuntimeOpenCount != 1 || snapshot.UnhandledOpenCount != 0 || snapshot.RealOpenCount != 0 {
		t.Fatalf("unexpected snapshot: %+v", snapshot)
	}
}
