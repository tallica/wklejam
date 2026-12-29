// Package corners sets which corners of a window are rounded.
package corners

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework QuartzCore
#import <AppKit/AppKit.h>
#import <QuartzCore/QuartzCore.h>

static void roundTop(void *window) {
	NSView *view = [(__bridge NSWindow *)window contentView];
	// The layer's y axis points up, so its top corners are at max y.
	view.layer.maskedCorners = kCALayerMinXMaxYCorner | kCALayerMaxXMaxYCorner;
}
*/
import "C"

import "unsafe"

// RoundTop leaves only the top corners of an NSWindow with a corner radius
// rounded; a nil window is left alone. Call it on the main thread.
func RoundTop(window unsafe.Pointer) {
	C.roundTop(window)
}
