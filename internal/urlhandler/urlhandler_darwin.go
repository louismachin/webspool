//go:build darwin

package urlhandler

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

void goReceiveURL(const char* url); // forward declaration only

@interface WebSpoolURLHandler : NSObject
- (void)handleGetURLEvent:(NSAppleEventDescriptor*)event
           withReplyEvent:(NSAppleEventDescriptor*)reply;
@end

static WebSpoolURLHandler* handler = nil;

@implementation WebSpoolURLHandler
- (void)handleGetURLEvent:(NSAppleEventDescriptor*)event
           withReplyEvent:(NSAppleEventDescriptor*)reply {
    NSString* url = [[event paramDescriptorForKeyword:keyDirectObject] stringValue];
    goReceiveURL([url UTF8String]);
}
@end

void registerURLHandler() {
    handler = [[WebSpoolURLHandler alloc] init];
    [[NSAppleEventManager sharedAppleEventManager]
        setEventHandler:handler
            andSelector:@selector(handleGetURLEvent:withReplyEvent:)
          forEventClass:kInternetEventClass
             andEventID:kAEGetURL];
}
*/
import "C"

func Register(fn func(string)) {
	mu.Lock()
	callback = fn
	mu.Unlock()
	C.registerURLHandler()
}