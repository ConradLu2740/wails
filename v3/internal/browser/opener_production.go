//go:build !testopener

package browser

func openWithHook(url string) error {
	return open(url)
}

func notePlatformOpen() {}
