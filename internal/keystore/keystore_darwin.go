package keystore

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Security -framework Foundation
#import <Foundation/Foundation.h>
#import <Security/Security.h>
#include <stdlib.h>
#include <string.h>

static NSMutableDictionary *ksQuery(const char *service, const char *account) {
	return [@{
		(__bridge id)kSecClass: (__bridge id)kSecClassGenericPassword,
		(__bridge id)kSecAttrService: [NSString stringWithUTF8String:service],
		(__bridge id)kSecAttrAccount: [NSString stringWithUTF8String:account],
	} mutableCopy];
}

typedef struct {
	OSStatus status;
	void *data; // malloc'd for the caller to free
	long len;
} ksResult;

static ksResult ksGet(const char *service, const char *account) {
	@autoreleasepool {
		ksResult out = {errSecSuccess, NULL, 0};
		NSMutableDictionary *q = ksQuery(service, account);
		q[(__bridge id)kSecReturnData] = @YES;
		q[(__bridge id)kSecMatchLimit] = (__bridge id)kSecMatchLimitOne;
		CFTypeRef result = NULL;
		out.status = SecItemCopyMatching((__bridge CFDictionaryRef)q, &result);
		if (out.status != errSecSuccess) return out;
		NSData *data = (__bridge_transfer NSData *)result;
		if (![data isKindOfClass:[NSData class]]) {
			out.status = errSecDecode;
			return out;
		}
		out.data = malloc(data.length > 0 ? data.length : 1);
		if (out.data == NULL) {
			out.status = errSecAllocate;
			return out;
		}
		out.len = (long)data.length;
		memcpy(out.data, data.bytes, data.length);
		return out;
	}
}

static OSStatus ksAdd(const char *service, const char *account, const char *label, const void *key, long len) {
	@autoreleasepool {
		NSMutableDictionary *q = ksQuery(service, account);
		q[(__bridge id)kSecAttrLabel] = [NSString stringWithUTF8String:label];
		q[(__bridge id)kSecValueData] = [NSData dataWithBytes:key length:(NSUInteger)len];
		q[(__bridge id)kSecAttrAccessible] = (__bridge id)kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly;
		return SecItemAdd((__bridge CFDictionaryRef)q, NULL);
	}
}
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"unsafe"
)

// OSStatus values from Security/SecBase.h and MacTypes.h.
const (
	errSecItemNotFound          = -25300
	errSecAuthFailed            = -25293
	errSecInteractionNotAllowed = -25308
	userCanceledErr             = -128
)

// Login is the user's login Keychain. Reading it may show the macOS "allow
// access" prompt, which blocks until answered.
type Login struct{}

func (Login) Get(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	service, account := C.CString(Service), C.CString(Account)
	defer C.free(unsafe.Pointer(service))
	defer C.free(unsafe.Pointer(account))
	out := C.ksGet(service, account)
	if err := statusError(int32(out.status)); err != nil {
		return nil, err
	}
	defer C.free(out.data)
	return C.GoBytes(out.data, C.int(out.len)), nil
}

func (Login) Create(ctx context.Context, key []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(key) == 0 {
		return errors.New("keychain: empty key")
	}
	service, account, label := C.CString(Service), C.CString(Account), C.CString(Label)
	defer C.free(unsafe.Pointer(service))
	defer C.free(unsafe.Pointer(account))
	defer C.free(unsafe.Pointer(label))
	return statusError(int32(C.ksAdd(service, account, label, unsafe.Pointer(&key[0]), C.long(len(key)))))
}

// statusError maps an OSStatus to ErrNotFound, ErrDenied, another error, or
// nil for success.
func statusError(status int32) error {
	switch status {
	case 0:
		return nil
	case errSecItemNotFound:
		return ErrNotFound
	case errSecAuthFailed, errSecInteractionNotAllowed, userCanceledErr:
		return fmt.Errorf("%w (status %d)", ErrDenied, status)
	default:
		return fmt.Errorf("keychain: status %d", status)
	}
}
