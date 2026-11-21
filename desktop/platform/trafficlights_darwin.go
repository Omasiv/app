//go:build darwin

package platform

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

static NSPoint prLightHome[3];
static BOOL prLightHomeKnown = NO;

// prNudgeTrafficLights puts the close, minimise and zoom buttons dx points right and dy points
// down from where AppKit lays them out. AppKit resets them on resize, so the caller repeats it.
static void prNudgeTrafficLights(void *handle, double dx, double dy) {
	dispatch_async(dispatch_get_main_queue(), ^{
		NSWindow *win = (__bridge NSWindow *)handle;
		if (win.styleMask & NSWindowStyleMaskFullScreen) return;
		NSWindowButton kinds[3] = {NSWindowCloseButton, NSWindowMiniaturizeButton, NSWindowZoomButton};
		for (int i = 0; i < 3; i++) {
			NSButton *b = [win standardWindowButton:kinds[i]];
			if (!b) continue;
			if (!prLightHomeKnown) prLightHome[i] = b.frame.origin;
			[b setFrameOrigin:NSMakePoint(prLightHome[i].x + dx, prLightHome[i].y - dy)];
		}
		prLightHomeKnown = YES;
	});
}
*/
import "C"

import "unsafe"

// NudgeTrafficLights moves the macOS window buttons dx points right and dy points down
// (Wails has no option for their position). window is the native NSWindow.
func NudgeTrafficLights(window unsafe.Pointer, dx, dy float64) {
	if window == nil {
		return
	}
	C.prNudgeTrafficLights(window, C.double(dx), C.double(dy))
}
