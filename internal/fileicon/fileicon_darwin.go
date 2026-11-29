// Package fileicon renders the icons Finder shows for files and apps.
package fileicon

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>
#include <stdlib.h>
#include <string.h>

// Draws into a bitmap of its own, not the screen, so it need not run on the
// main thread. The PNG is malloc'd for the caller to free; NULL on failure.
static void *fiPNG(const char *path, int px, long *len) {
	@autoreleasepool {
		*len = 0;
		NSImage *icon = [[NSWorkspace sharedWorkspace] iconForFile:[NSString stringWithUTF8String:path]];
		NSBitmapImageRep *rep = [[NSBitmapImageRep alloc] initWithBitmapDataPlanes:NULL
			pixelsWide:px pixelsHigh:px bitsPerSample:8 samplesPerPixel:4 hasAlpha:YES isPlanar:NO
			colorSpaceName:NSDeviceRGBColorSpace bytesPerRow:0 bitsPerPixel:0];
		if (icon == nil || rep == nil) return NULL;
		[NSGraphicsContext saveGraphicsState];
		[NSGraphicsContext setCurrentContext:[NSGraphicsContext graphicsContextWithBitmapImageRep:rep]];
		[icon drawInRect:NSMakeRect(0, 0, px, px) fromRect:NSZeroRect
			operation:NSCompositingOperationCopy fraction:1.0];
		[NSGraphicsContext restoreGraphicsState];
		NSData *png = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
		if (png == nil) return NULL;
		*len = (long)png.length;
		void *buf = malloc(png.length);
		if (buf != NULL) memcpy(buf, png.bytes, png.length);
		return buf;
	}
}

// The app's path is malloc'd for the caller to free; NULL when none is found.
static char *fiAppPath(const char *bundle) {
	@autoreleasepool {
		NSURL *url = [[NSWorkspace sharedWorkspace]
			URLForApplicationWithBundleIdentifier:[NSString stringWithUTF8String:bundle]];
		return url.path != nil ? strdup(url.path.fileSystemRepresentation) : NULL;
	}
}
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"unsafe"
)

// AppPNG returns the icon of the app with bundle id bundle as a px by px PNG.
func AppPNG(ctx context.Context, bundle string, px int) ([]byte, error) {
	cbundle := C.CString(bundle)
	defer C.free(unsafe.Pointer(cbundle))
	p := C.fiAppPath(cbundle)
	if p == nil {
		return nil, fmt.Errorf("app %s: %w", bundle, fs.ErrNotExist)
	}
	defer C.free(unsafe.Pointer(p))
	return PNG(ctx, C.GoString(p), px)
}

// PNG returns the icon of the file at path as a px by px PNG. A file that is
// not there is an error, so that it does not get a generic icon.
func PNG(ctx context.Context, path string, px int) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if _, err := os.Lstat(path); err != nil {
		return nil, err
	}
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	var n C.long
	p := C.fiPNG(cpath, C.int(px), &n)
	if p == nil {
		return nil, errors.New("the file icon could not be drawn")
	}
	defer C.free(p)
	return C.GoBytes(p, C.int(n)), nil
}
