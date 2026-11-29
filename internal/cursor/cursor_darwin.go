// Package cursor reports where the mouse pointer is.
package cursor

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

// NSEvent counts y up from the bottom of the primary screen; this flips it to
// count down from the top, as Wails' screen and window positions do.
static void cursorLocation(int *x, int *y) {
	@autoreleasepool {
		NSPoint p = [NSEvent mouseLocation];
		NSScreen *primary = [[NSScreen screens] firstObject];
		CGFloat height = primary != nil ? primary.frame.size.height : 0;
		*x = (int)p.x;
		*y = (int)(height - p.y);
	}
}
*/
import "C"

// Location returns the pointer's position in points, from the top left of the
// primary screen.
func Location() (x, y int) {
	var cx, cy C.int
	C.cursorLocation(&cx, &cy)
	return int(cx), int(cy)
}
