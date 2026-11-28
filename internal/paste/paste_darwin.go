// Package paste pastes into the app that was in front when the panel opened,
// by bringing it back and posting Cmd+V, which needs Accessibility permission.
package paste

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework ApplicationServices
#import <AppKit/AppKit.h>
#import <ApplicationServices/ApplicationServices.h>

// The pid of the app in front, or 0 when it is this app or there is none.
static int pasteFrontmost(void) {
	@autoreleasepool {
		NSRunningApplication *app = [[NSWorkspace sharedWorkspace] frontmostApplication];
		if (app == nil || [app isEqual:[NSRunningApplication currentApplication]]) return 0;
		return app.processIdentifier;
	}
}

static int pasteActivate(int pid) {
	@autoreleasepool {
		NSRunningApplication *app = [NSRunningApplication runningApplicationWithProcessIdentifier:pid];
		if (app == nil || app.terminated) return 0;
		// Before macOS 14, an app that is not active, as wklejam never is, needs
		// this option for the activation to happen; macOS 14 ignores it.
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations"
		return [app activateWithOptions:NSApplicationActivateIgnoringOtherApps] ? 1 : 0;
#pragma clang diagnostic pop
	}
}

static int pasteTrusted(int prompt) {
	@autoreleasepool {
		if (!prompt) return AXIsProcessTrusted() ? 1 : 0;
		NSDictionary *opts = @{(__bridge NSString *)kAXTrustedCheckOptionPrompt: @YES};
		return AXIsProcessTrustedWithOptions((__bridge CFDictionaryRef)opts) ? 1 : 0;
	}
}

// Posts V down and up with only Command set, so modifiers the user still holds
// (Cmd for Cmd+1…9) do not change the shortcut. kVK_ANSI_V is the key, not the
// letter: on a layout that moves V, the key in its QWERTY place is pressed.
static int pasteCmdV(void) {
	const CGKeyCode v = 9; // kVK_ANSI_V
	CGEventSourceRef src = CGEventSourceCreate(kCGEventSourceStateCombinedSessionState);
	CGEventRef down = CGEventCreateKeyboardEvent(src, v, true);
	CGEventRef up = CGEventCreateKeyboardEvent(src, v, false);
	int ok = down != NULL && up != NULL;
	if (ok) {
		CGEventSetFlags(down, kCGEventFlagMaskCommand);
		CGEventSetFlags(up, kCGEventFlagMaskCommand);
		CGEventPost(kCGSessionEventTap, down);
		CGEventPost(kCGSessionEventTap, up);
	}
	if (down != NULL) CFRelease(down);
	if (up != NULL) CFRelease(up);
	if (src != NULL) CFRelease(src);
	return ok;
}
*/
import "C"

import (
	"errors"
	"sync"
)

// Paster remembers the app in front and pastes into it.
type Paster struct {
	mu  sync.Mutex
	pid int
}

// Remember records the app in front, or none when it is this app.
func (p *Paster) Remember() {
	pid := int(C.pasteFrontmost())
	p.mu.Lock()
	p.pid = pid
	p.mu.Unlock()
}

// Reactivate brings the remembered app to the front. It reports false when
// there is none, or it has quit.
func (p *Paster) Reactivate() bool {
	p.mu.Lock()
	pid := p.pid
	p.mu.Unlock()
	return pid != 0 && C.pasteActivate(C.int(pid)) != 0
}

// Trusted reports whether the app has Accessibility permission, which posting
// Cmd+V needs.
func (*Paster) Trusted() bool { return C.pasteTrusted(0) != 0 }

// Prompt asks macOS to offer the Accessibility grant, unless the app has it,
// and reports whether it has it now.
func (*Paster) Prompt() bool { return C.pasteTrusted(1) != 0 }

// PostCmdV types Cmd+V into the app in front.
func (*Paster) PostCmdV() error {
	if C.pasteCmdV() == 0 {
		return errors.New("paste: cannot create the Cmd+V key events")
	}
	return nil
}
