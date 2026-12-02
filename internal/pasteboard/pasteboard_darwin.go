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

// The data for a pasteboard type given by its UTI, NULL when it has none.
static void *pbData(const char *type, long *len) {
	@autoreleasepool {
		NSString *t = [NSString stringWithUTF8String:type];
		return pbCopy([[NSPasteboard generalPasteboard] dataForType:t], len);
	}
}

// The paths of the file URLs on the pasteboard, one per line.
static void *pbFiles(long *len) {
	@autoreleasepool {
		NSArray<NSURL *> *urls = [[NSPasteboard generalPasteboard]
			readObjectsForClasses:@[[NSURL class]]
			options:@{NSPasteboardURLReadingFileURLsOnlyKey: @YES}];
		NSMutableArray<NSString *> *paths = [NSMutableArray arrayWithCapacity:urls.count];
		for (NSURL *u in urls) {
			if (u.path != nil) [paths addObject:u.path];
		}
		if (paths.count == 0) return pbCopy(nil, len);
		return pbCopy([[paths componentsJoinedByString:@"\n"] dataUsingEncoding:NSUTF8StringEncoding], len);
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

static void *pbFrontmostBundle(long *len) {
	@autoreleasepool {
		NSString *bundle = [[NSWorkspace sharedWorkspace] frontmostApplication].bundleIdentifier;
		return pbCopy([bundle dataUsingEncoding:NSUTF8StringEncoding], len);
	}
}

// Writes file URLs for the paths, given one per line, as Finder's copy does.
// Returns the change count after the write, or -1 when it failed.
static long pbWriteFiles(const char *joined) {
	@autoreleasepool {
		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		NSArray<NSString *> *paths = [[NSString stringWithUTF8String:joined] componentsSeparatedByString:@"\n"];
		NSMutableArray<NSURL *> *urls = [NSMutableArray arrayWithCapacity:paths.count];
		for (NSString *p in paths) {
			if (p.length > 0) [urls addObject:[NSURL fileURLWithPath:p]];
		}
		[pb clearContents];
		BOOL ok = urls.count > 0 && [pb writeObjects:urls];
		return ok ? [pb changeCount] : -1;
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

const (
	rtfType  = "public.rtf"
	htmlType = "public.html"
)

// Board is the general pasteboard, as a history.Source.
type Board struct {
	Log *slog.Logger // for what Read drops; slog.Default() when nil
}

func (Board) ChangeCount() int { return int(C.pbChangeCount()) }

// Read returns the pasteboard's types, the paths of the files it references,
// its text with any RTF and HTML, its image as PNG, and the name and bundle id
// of the app in front, which is taken as the one that copied.
func (b Board) Read(ctx context.Context) (history.Clip, error) {
	if err := ctx.Err(); err != nil {
		return history.Clip{}, err
	}
	c := history.Clip{
		Text:         string(take(func(n *C.long) unsafe.Pointer { return C.pbText(n) })),
		SourceApp:    string(take(func(n *C.long) unsafe.Pointer { return C.pbFrontmostApp(n) })),
		SourceBundle: string(take(func(n *C.long) unsafe.Pointer { return C.pbFrontmostBundle(n) })),
	}
	if types := string(take(func(n *C.long) unsafe.Pointer { return C.pbTypes(n) })); types != "" {
		c.Types = strings.Split(types, "\n")
	}
	if files := string(take(func(n *C.long) unsafe.Pointer { return C.pbFiles(n) })); files != "" {
		c.Files = strings.Split(files, "\n")
	} else {
		c.RTF = data(rtfType)
		c.HTML = data(htmlType)
		// Formatted text wins over the picture some apps add, so skip converting it.
		if !history.Formatted(c) {
			c.PNG = take(func(n *C.long) unsafe.Pointer { return C.pbImage(n) })
		}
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

// WriteFiles puts references to the files at paths on the pasteboard, so that
// pasting them in Finder copies the files.
func (Board) WriteFiles(paths []string) (int, error) {
	joined := C.CString(strings.Join(paths, "\n"))
	defer C.free(unsafe.Pointer(joined))
	n := int(C.pbWriteFiles(joined))
	if n < 0 {
		return 0, errors.New("pasteboard write failed")
	}
	return n, nil
}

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

func data(uti string) []byte {
	t := C.CString(uti)
	defer C.free(unsafe.Pointer(t))
	return take(func(n *C.long) unsafe.Pointer { return C.pbData(t, n) })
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
