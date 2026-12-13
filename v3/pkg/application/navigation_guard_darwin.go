//go:build darwin && cgo && !server

package application

/*
#include "webview_window_darwin.h"
*/
import "C"

//export navigationAllowed
func navigationAllowed(windowID C.uint, uri *C.char) C.bool {
	window, ok := globalApplication.Window.GetByID(uint(windowID))
	if !ok || window == nil {
		return C.bool(false)
	}
	webviewWindow, ok := window.(*WebviewWindow)
	if !ok {
		return C.bool(false)
	}
	implementation, ok := webviewWindow.impl.(*macosWebviewWindow)
	if !ok || implementation.navigation == nil {
		return C.bool(false)
	}
	return C.bool(implementation.navigation.allows(C.GoString(uri)))
}

//export dispatchPlatformNavigation
func dispatchPlatformNavigation(windowID C.uint, uri *C.char, origin *C.char, kind C.int) {
	window, ok := globalApplication.Window.GetByID(uint(windowID))
	if !ok || window == nil {
		return
	}
	webviewWindow, ok := window.(*WebviewWindow)
	if !ok {
		return
	}
	implementation, ok := webviewWindow.impl.(*macosWebviewWindow)
	if !ok || implementation.navigation == nil {
		return
	}
	navigationKind := NavigationTopLevel
	switch kind {
	case 1:
		navigationKind = NavigationNewWindow
	case 2:
		navigationKind = NavigationExternalURIScheme
	}
	implementation.navigation.dispatch(navigationKind, C.GoString(uri), C.GoString(origin), 0)
}
