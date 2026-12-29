// Package about shows the standard macOS About panel.
package about

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#include <stdlib.h>
#import <AppKit/AppKit.h>

static void aboutShow(const char *name, const char *version, const char *build,
                      const char *description, const char *link) {
	@autoreleasepool {
		NSMutableParagraphStyle *centered = [[NSMutableParagraphStyle alloc] init];
		centered.alignment = NSTextAlignmentCenter;
		NSDictionary *attrs = @{
			NSFontAttributeName: [NSFont systemFontOfSize:[NSFont smallSystemFontSize]],
			NSForegroundColorAttributeName: NSColor.labelColor,
			NSParagraphStyleAttributeName: centered,
		};
		NSString *url = @(link);
		NSMutableAttributedString *credits = [[NSMutableAttributedString alloc]
			initWithString:[NSString stringWithFormat:@"%@\n%@", @(description), url]
			    attributes:attrs];
		[credits addAttribute:NSLinkAttributeName
		                value:[NSURL URLWithString:url]
		                range:NSMakeRange(credits.length - url.length, url.length)];
		// A menu bar app is not active, so the panel would open behind the app in front.
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations"
		[NSApp activateIgnoringOtherApps:YES];
#pragma clang diagnostic pop
		[NSApp orderFrontStandardAboutPanelWithOptions:@{
			NSAboutPanelOptionApplicationName: @(name),
			NSAboutPanelOptionApplicationVersion: @(version),
			NSAboutPanelOptionVersion: @(build),
			NSAboutPanelOptionCredits: credits,
		}];
	}
}
*/
import "C"

import "unsafe"

// Show opens the About panel, or brings it to the front. The icon and the
// copyright come from the app bundle. Call it on the main thread.
func Show(info Info) {
	name, version, build := C.CString(info.Name), C.CString(info.Version), C.CString(info.Build)
	description, link := C.CString(info.Description), C.CString(info.URL)
	defer func() {
		for _, s := range []*C.char{name, version, build, description, link} {
			C.free(unsafe.Pointer(s))
		}
	}()
	C.aboutShow(name, version, build, description, link)
}
