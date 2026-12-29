// Package opacity sets how opaque a window is.
package opacity

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

static void setAlpha(void *window, double alpha) {
	[(__bridge NSWindow *)window setAlphaValue:alpha];
}
*/
import "C"

import "unsafe"

// Set makes an NSWindow alpha opaque, from 0 to 1; a nil window is left alone.
// Call it on the main thread.
func Set(window unsafe.Pointer, alpha float64) {
	C.setAlpha(window, C.double(alpha))
}
