//go:build windows

package edge

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

type iCoreWebView2NavigationStartingEventArgsVtbl struct {
	_IUnknownVtbl
	GetUri             ComProc
	GetIsUserInitiated ComProc
	GetIsRedirected    ComProc
	GetRequestHeaders  ComProc
	GetCancel          ComProc
	PutCancel          ComProc
	GetNavigationId    ComProc
}

type ICoreWebView2NavigationStartingEventArgs struct {
	vtbl *iCoreWebView2NavigationStartingEventArgsVtbl
}

func (i *ICoreWebView2NavigationStartingEventArgs) GetUri() (string, error) {
	var value *uint16
	hr, _, _ := i.vtbl.GetUri.Call(uintptr(unsafe.Pointer(i)), uintptr(unsafe.Pointer(&value)))
	if windows.Handle(hr) != windows.S_OK {
		return "", syscall.Errno(hr)
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(value))
	return windows.UTF16PtrToString(value), nil
}

func (i *ICoreWebView2NavigationStartingEventArgs) PutCancel(cancel bool) error {
	var value int32
	if cancel {
		value = 1
	}
	hr, _, _ := i.vtbl.PutCancel.Call(uintptr(unsafe.Pointer(i)), uintptr(value))
	if windows.Handle(hr) != windows.S_OK {
		return syscall.Errno(hr)
	}
	return nil
}

func (i *ICoreWebView2NavigationStartingEventArgs) GetNavigationID() (uint64, error) {
	var value uint64
	hr, _, _ := i.vtbl.GetNavigationId.Call(uintptr(unsafe.Pointer(i)), uintptr(unsafe.Pointer(&value)))
	if windows.Handle(hr) != windows.S_OK {
		return 0, syscall.Errno(hr)
	}
	return value, nil
}

type iCoreWebView2NewWindowRequestedEventArgsVtbl struct {
	_IUnknownVtbl
	GetUri             ComProc
	PutNewWindow       ComProc
	GetNewWindow       ComProc
	PutHandled         ComProc
	GetHandled         ComProc
	GetIsUserInitiated ComProc
	GetDeferral        ComProc
	GetWindowFeatures  ComProc
}

type ICoreWebView2NewWindowRequestedEventArgs struct {
	vtbl *iCoreWebView2NewWindowRequestedEventArgsVtbl
}

func (i *ICoreWebView2NewWindowRequestedEventArgs) GetUri() (string, error) {
	var value *uint16
	hr, _, _ := i.vtbl.GetUri.Call(uintptr(unsafe.Pointer(i)), uintptr(unsafe.Pointer(&value)))
	if windows.Handle(hr) != windows.S_OK {
		return "", syscall.Errno(hr)
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(value))
	return windows.UTF16PtrToString(value), nil
}

func (i *ICoreWebView2NewWindowRequestedEventArgs) PutHandled(handled bool) error {
	var value int32
	if handled {
		value = 1
	}
	hr, _, _ := i.vtbl.PutHandled.Call(uintptr(unsafe.Pointer(i)), uintptr(value))
	if windows.Handle(hr) != windows.S_OK {
		return syscall.Errno(hr)
	}
	return nil
}

type iCoreWebView2LaunchingExternalUriSchemeEventArgsVtbl struct {
	_IUnknownVtbl
	GetUri              ComProc
	GetInitiatingOrigin ComProc
	GetIsUserInitiated  ComProc
	GetCancel           ComProc
	PutCancel           ComProc
	GetDeferral         ComProc
}

type ICoreWebView2LaunchingExternalUriSchemeEventArgs struct {
	vtbl *iCoreWebView2LaunchingExternalUriSchemeEventArgsVtbl
}

func (i *ICoreWebView2LaunchingExternalUriSchemeEventArgs) GetUri() (string, error) {
	var value *uint16
	hr, _, _ := i.vtbl.GetUri.Call(uintptr(unsafe.Pointer(i)), uintptr(unsafe.Pointer(&value)))
	if windows.Handle(hr) != windows.S_OK {
		return "", syscall.Errno(hr)
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(value))
	return windows.UTF16PtrToString(value), nil
}

func (i *ICoreWebView2LaunchingExternalUriSchemeEventArgs) GetInitiatingOrigin() (string, error) {
	var value *uint16
	hr, _, _ := i.vtbl.GetInitiatingOrigin.Call(uintptr(unsafe.Pointer(i)), uintptr(unsafe.Pointer(&value)))
	if windows.Handle(hr) != windows.S_OK {
		return "", syscall.Errno(hr)
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(value))
	return windows.UTF16PtrToString(value), nil
}

func (i *ICoreWebView2LaunchingExternalUriSchemeEventArgs) PutCancel(cancel bool) error {
	var value int32
	if cancel {
		value = 1
	}
	hr, _, _ := i.vtbl.PutCancel.Call(uintptr(unsafe.Pointer(i)), uintptr(value))
	if windows.Handle(hr) != windows.S_OK {
		return syscall.Errno(hr)
	}
	return nil
}

type iCoreWebView2NewWindowRequestedEventHandlerVtbl struct {
	_IUnknownVtbl
	Invoke ComProc
}

type ICoreWebView2NewWindowRequestedEventHandler struct {
	vtbl *iCoreWebView2NewWindowRequestedEventHandlerVtbl
	impl interface {
		NewWindowRequested(sender *ICoreWebView2, args *ICoreWebView2NewWindowRequestedEventArgs) uintptr
	}
}

func _newWindowQueryInterface(this *ICoreWebView2NewWindowRequestedEventHandler, refiid, object uintptr) uintptr {
	return this.impl.(*Chromium).QueryInterface(refiid, object)
}

func _newWindowAddRef(this *ICoreWebView2NewWindowRequestedEventHandler) uintptr {
	return handlerAddRef(unsafe.Pointer(this))
}

func _newWindowRelease(this *ICoreWebView2NewWindowRequestedEventHandler) uintptr {
	return handlerRelease(unsafe.Pointer(this))
}

func _newWindowInvoke(this *ICoreWebView2NewWindowRequestedEventHandler, sender *ICoreWebView2, args *ICoreWebView2NewWindowRequestedEventArgs) uintptr {
	return this.impl.NewWindowRequested(sender, args)
}

var newWindowHandlerVtbl = iCoreWebView2NewWindowRequestedEventHandlerVtbl{
	_IUnknownVtbl: _IUnknownVtbl{
		QueryInterface: NewComProc(_newWindowQueryInterface),
		AddRef:         NewComProc(_newWindowAddRef),
		Release:        NewComProc(_newWindowRelease),
	},
	Invoke: NewComProc(_newWindowInvoke),
}

func newICoreWebView2NewWindowRequestedEventHandler(impl interface {
	NewWindowRequested(sender *ICoreWebView2, args *ICoreWebView2NewWindowRequestedEventArgs) uintptr
}) *ICoreWebView2NewWindowRequestedEventHandler {
	return &ICoreWebView2NewWindowRequestedEventHandler{vtbl: &newWindowHandlerVtbl, impl: impl}
}

type iCoreWebView2LaunchingExternalUriSchemeEventHandlerVtbl struct {
	_IUnknownVtbl
	Invoke ComProc
}

type ICoreWebView2LaunchingExternalUriSchemeEventHandler struct {
	vtbl *iCoreWebView2LaunchingExternalUriSchemeEventHandlerVtbl
	impl interface {
		LaunchingExternalUriScheme(sender *ICoreWebView2, args *ICoreWebView2LaunchingExternalUriSchemeEventArgs) uintptr
	}
}

func _externalSchemeQueryInterface(this *ICoreWebView2LaunchingExternalUriSchemeEventHandler, refiid, object uintptr) uintptr {
	return this.impl.(*Chromium).QueryInterface(refiid, object)
}

func _externalSchemeAddRef(this *ICoreWebView2LaunchingExternalUriSchemeEventHandler) uintptr {
	return handlerAddRef(unsafe.Pointer(this))
}

func _externalSchemeRelease(this *ICoreWebView2LaunchingExternalUriSchemeEventHandler) uintptr {
	return handlerRelease(unsafe.Pointer(this))
}

func _externalSchemeInvoke(this *ICoreWebView2LaunchingExternalUriSchemeEventHandler, sender *ICoreWebView2, args *ICoreWebView2LaunchingExternalUriSchemeEventArgs) uintptr {
	return this.impl.LaunchingExternalUriScheme(sender, args)
}

var externalSchemeHandlerVtbl = iCoreWebView2LaunchingExternalUriSchemeEventHandlerVtbl{
	_IUnknownVtbl: _IUnknownVtbl{
		QueryInterface: NewComProc(_externalSchemeQueryInterface),
		AddRef:         NewComProc(_externalSchemeAddRef),
		Release:        NewComProc(_externalSchemeRelease),
	},
	Invoke: NewComProc(_externalSchemeInvoke),
}

func newICoreWebView2LaunchingExternalUriSchemeEventHandler(impl interface {
	LaunchingExternalUriScheme(sender *ICoreWebView2, args *ICoreWebView2LaunchingExternalUriSchemeEventArgs) uintptr
}) *ICoreWebView2LaunchingExternalUriSchemeEventHandler {
	return &ICoreWebView2LaunchingExternalUriSchemeEventHandler{vtbl: &externalSchemeHandlerVtbl, impl: impl}
}

func (i *ICoreWebView2) AddNewWindowRequested(handler *ICoreWebView2NewWindowRequestedEventHandler, token *_EventRegistrationToken) error {
	hr, _, _ := i.vtbl.AddNewWindowRequested.Call(uintptr(unsafe.Pointer(i)), uintptr(unsafe.Pointer(handler)), uintptr(unsafe.Pointer(token)))
	if windows.Handle(hr) != windows.S_OK {
		return syscall.Errno(hr)
	}
	return nil
}

type iCoreWebView2_18Vtbl struct {
	_IUnknownVtbl
	_reserved                        [114]ComProc
	AddLaunchingExternalUriScheme    ComProc
	RemoveLaunchingExternalUriScheme ComProc
}

type ICoreWebView2_18 struct {
	vtbl *iCoreWebView2_18Vtbl
}

func (i *ICoreWebView2) getICoreWebView2_18() *ICoreWebView2_18 {
	var result *ICoreWebView2_18
	iid := windows.GUID{
		Data1: 0x7a626017,
		Data2: 0x28be,
		Data3: 0x49b2,
		Data4: [8]byte{0xb8, 0x65, 0x3b, 0xa2, 0xb3, 0x52, 0x2d, 0x90},
	}
	hr, _, _ := i.vtbl.QueryInterface.Call(uintptr(unsafe.Pointer(i)), uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&result)))
	if windows.Handle(hr) != windows.S_OK {
		return nil
	}
	return result
}

func (i *ICoreWebView2) AddLaunchingExternalUriScheme(handler *ICoreWebView2LaunchingExternalUriSchemeEventHandler, token *_EventRegistrationToken) error {
	webview18 := i.getICoreWebView2_18()
	if webview18 == nil {
		return UnsupportedCapabilityError
	}
	defer webview18.vtbl.Release.Call(uintptr(unsafe.Pointer(webview18)))
	hr, _, _ := webview18.vtbl.AddLaunchingExternalUriScheme.Call(uintptr(unsafe.Pointer(webview18)), uintptr(unsafe.Pointer(handler)), uintptr(unsafe.Pointer(token)))
	if windows.Handle(hr) != windows.S_OK {
		return syscall.Errno(hr)
	}
	return nil
}
