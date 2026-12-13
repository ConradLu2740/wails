//go:build linux && cgo && gtk3 && !android && !server

package application

/*
#cgo linux pkg-config: gtk+-3.0 webkit2gtk-4.1 gdk-3.0
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>

static int policy_is_navigation(WebKitPolicyDecision *decision) {
    return WEBKIT_IS_NAVIGATION_POLICY_DECISION(decision);
}
static WebKitURIRequest *policy_request(WebKitPolicyDecision *decision) {
    return webkit_navigation_policy_decision_get_request(WEBKIT_NAVIGATION_POLICY_DECISION(decision));
}
static WebKitNavigationAction *policy_action(WebKitPolicyDecision *decision) {
    return webkit_navigation_policy_decision_get_navigation_action(WEBKIT_NAVIGATION_POLICY_DECISION(decision));
}
static WebKitFrame *policy_frame(WebKitPolicyDecision *decision) {
    return webkit_navigation_policy_decision_get_frame(WEBKIT_NAVIGATION_POLICY_DECISION(decision));
}
static int policy_frame_is_main(WebKitWebView *webview, WebKitPolicyDecision *decision) {
    WebKitFrame *frame = policy_frame(decision);
    return frame == NULL || frame == webkit_web_view_get_main_frame(webview);
}
*/
import "C"

//export handleNavigationPolicy
func handleNavigationPolicy(webview *C.WebKitWebView, decision *C.WebKitPolicyDecision, data C.uintptr_t) C.gboolean {
	guard := linuxNavigationGuard(uint(data))
	if guard == nil {
		return C.gboolean(0)
	}
	uri := ""
	origin := ""
	popup := false
	if C.policy_is_navigation(decision) != 0 {
		if C.policy_frame_is_main(webview, decision) == 0 {
			return C.gboolean(0)
		}
		request := C.policy_request(decision)
		action := C.policy_action(decision)
		frame := C.policy_frame(decision)
		if request != nil {
			uri = C.GoString(C.webkit_uri_request_get_uri(request))
		}
		if frame != nil {
			origin = C.GoString(C.webkit_web_frame_get_uri(frame))
		}
		if action != nil {
			popup = C.webkit_navigation_action_get_navigation_type(action) == C.WEBKIT_NAVIGATION_TYPE_OTHER
		}
	} else {
		return C.gboolean(0)
	}
	if guard.allows(uri) {
		return C.gboolean(0)
	}
	C.webkit_policy_decision_cancel(decision)
	guard.dispatch(linuxNavigationKind(uri, popup), uri, origin, 0)
	return C.gboolean(1)
}

//export handleWebViewCreate
func handleWebViewCreate(webview *C.WebKitWebView, action *C.WebKitNavigationAction, data C.uintptr_t) *C.WebKitWebView {
	guard := linuxNavigationGuard(uint(data))
	if guard == nil || action == nil {
		return nil
	}
	request := C.webkit_navigation_action_get_request(action)
	if request == nil {
		return nil
	}
	uri := C.GoString(C.webkit_uri_request_get_uri(request))
	origin := C.GoString(C.webkit_web_view_get_uri(webview))
	guard.dispatch(NavigationNewWindow, uri, origin, 0)
	return nil
}
