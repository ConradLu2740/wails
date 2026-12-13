//go:build testopener

package application

import "github.com/wailsapp/wails/v3/internal/browser"

type TestOpenerCounters struct {
	DirectRuntimeOpenCount uint64
	UnhandledOpenCount     uint64
	RealOpenCount          uint64
}

func InstallTestOpenerHook(hook func(string) error) func() {
	return browser.InstallOpenURLHook(hook)
}

func ResetTestOpener() {
	browser.ResetOpenURLHook()
}

func TestOpenerSnapshot() TestOpenerCounters {
	snapshot := browser.OpenURLHookSnapshot()
	return TestOpenerCounters{
		DirectRuntimeOpenCount: snapshot.DirectRuntimeOpenCount,
		UnhandledOpenCount:     snapshot.UnhandledOpenCount,
		RealOpenCount:          snapshot.RealOpenCount,
	}
}
