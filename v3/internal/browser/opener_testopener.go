//go:build testopener

package browser

import (
	"errors"
	"sync"
	"sync/atomic"
)

var (
	openerHookMu sync.RWMutex
	openerHook   func(string) error

	directRuntimeOpenCount atomic.Uint64
	unhandledOpenCount     atomic.Uint64
	realOpenCount          atomic.Uint64
)

func openWithHook(url string) error {
	directRuntimeOpenCount.Add(1)
	openerHookMu.RLock()
	hook := openerHook
	openerHookMu.RUnlock()
	if hook == nil {
		unhandledOpenCount.Add(1)
		return errors.New("testopener: no URL opener hook installed")
	}
	return hook(url)
}

func notePlatformOpen() {
	realOpenCount.Add(1)
}

func InstallOpenURLHook(hook func(string) error) func() {
	openerHookMu.Lock()
	previous := openerHook
	openerHook = hook
	openerHookMu.Unlock()
	return func() {
		openerHookMu.Lock()
		openerHook = previous
		openerHookMu.Unlock()
	}
}

type OpenURLHookCounters struct {
	DirectRuntimeOpenCount uint64
	UnhandledOpenCount     uint64
	RealOpenCount          uint64
}

func OpenURLHookSnapshot() OpenURLHookCounters {
	return OpenURLHookCounters{
		DirectRuntimeOpenCount: directRuntimeOpenCount.Load(),
		UnhandledOpenCount:     unhandledOpenCount.Load(),
		RealOpenCount:          realOpenCount.Load(),
	}
}

func ResetOpenURLHook() {
	directRuntimeOpenCount.Store(0)
	unhandledOpenCount.Store(0)
	realOpenCount.Store(0)
}
