// Package pasteboard reads and writes the macOS general pasteboard.
package pasteboard

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>
#include <stdlib.h>
#include <string.h>

static long pbChangeCount(void) {
	@autoreleasepool {
		return [[NSPasteboard generalPasteboard] changeCount];
	}
}

// The bytes are malloc'd for the caller to free; NULL when data is nil.
static void *pbCopy(NSData *data, long *len) {
	*len = 0;
	if (data == nil) return NULL;
	*len = (long)data.length;
	void *buf = malloc(data.length > 0 ? data.length : 1);
	if (buf != NULL) memcpy(buf, data.bytes, data.length);
	return buf;
}

static void *pbTypes(long *len) {
	@autoreleasepool {
		NSArray<NSPasteboardType> *types = [[NSPasteboard generalPasteboard] types];
		NSString *joined = [types componentsJoinedByString:@"\n"];
		return pbCopy([joined dataUsingEncoding:NSUTF8StringEncoding], len);
	}
}

static void *pbText(long *len) {
	@autoreleasepool {
		NSString *s = [[NSPasteboard generalPasteboard] stringForType:NSPasteboardTypeString];
		return pbCopy([s dataUsingEncoding:NSUTF8StringEncoding], len);
	}
}

// PNG data as it is on the pasteboard, or converted from TIFF.
static void *pbImage(long *len) {
	@autoreleasepool {
		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		NSData *png = [pb dataForType:NSPasteboardTypePNG];
		if (png == nil) {
			NSData *tiff = [pb dataForType:NSPasteboardTypeTIFF];
			if (tiff != nil) {
				NSBitmapImageRep *rep = [NSBitmapImageRep imageRepWithData:tiff];
				png = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
			}
		}
		return pbCopy(png, len);
	}
}

static void *pbFrontmostApp(long *len) {
	@autoreleasepool {
		NSString *name = [[NSWorkspace sharedWorkspace] frontmostApplication].localizedName;
		return pbCopy([name dataUsingEncoding:NSUTF8StringEncoding], len);
	}
}

// Returns the change count after the write, or -1 when it failed.
static long pbWrite(const void *bytes, long len, int isText) {
	@autoreleasepool {
		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		NSData *data = [NSData dataWithBytes:bytes length:len];
		[pb clearContents];
		BOOL ok;
		if (isText) {
			NSString *s = [[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding];
			ok = s != nil && [pb setString:s forType:NSPasteboardTypeString];
		} else {
			ok = [pb setData:data forType:NSPasteboardTypePNG];
		}
		return ok ? [pb changeCount] : -1;
	}
}
*/
import "C"

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"unsafe"

	"github.com/tallica/wklejam/internal/history"
)

// Board is the general pasteboard, as a history.Source.
type Board struct {
	Log *slog.Logger // for what Read drops; slog.Default() when nil
}

func (Board) ChangeCount() int { return int(C.pbChangeCount()) }

// Read returns the pasteboard's types, its text and its image as PNG, and the
// name of the app in front, which is taken as the one that copied.
func (b Board) Read(ctx context.Context) (history.Clip, error) {
	if err := ctx.Err(); err != nil {
		return history.Clip{}, err
	}
	c := history.Clip{
		Text:      string(take(func(n *C.long) unsafe.Pointer { return C.pbText(n) })),
		PNG:       take(func(n *C.long) unsafe.Pointer { return C.pbImage(n) }),
		SourceApp: string(take(func(n *C.long) unsafe.Pointer { return C.pbFrontmostApp(n) })),
	}
	if types := string(take(func(n *C.long) unsafe.Pointer { return C.pbTypes(n) })); types != "" {
		c.Types = strings.Split(types, "\n")
	}
	log := b.Log
	if log == nil {
		log = slog.Default()
	}
	return withImageSize(c, log), nil
}

// WriteText puts text on the pasteboard and returns the change count after.
func (Board) WriteText(text string) (int, error) { return write([]byte(text), true) }

// WritePNG is WriteText for a PNG image.
func (Board) WritePNG(data []byte) (int, error) { return write(data, false) }

func write(data []byte, isText bool) (int, error) {
	text := C.int(0)
	if isText {
		text = 1
	}
	buf := C.CBytes(data)
	defer C.free(buf)
	n := int(C.pbWrite(buf, C.long(len(data)), text))
	if n < 0 {
		return 0, errors.New("pasteboard write failed")
	}
	return n, nil
}

func take(read func(*C.long) unsafe.Pointer) []byte {
	var n C.long
	p := read(&n)
	if p == nil {
		return nil
	}
	defer C.free(p)
	return C.GoBytes(p, C.int(n))
}
