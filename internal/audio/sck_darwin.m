#import <Foundation/Foundation.h>
#import <ScreenCaptureKit/ScreenCaptureKit.h>
#import <CoreMedia/CoreMedia.h>
#include "sck_darwin.h"

extern void goSCKAudio(uintptr_t handle, int16_t *pcm, int n, int rate);

static int isPermissionError(NSError *e) {
    // SCStreamErrorUserDeclined = -3801; TCC denial surfaces with this code.
    return e != nil && [e.domain isEqualToString:SCStreamErrorDomain] && e.code == SCStreamErrorUserDeclined;
}

static char *dupErr(NSError *e) {
    NSString *s = e ? e.localizedDescription : @"unknown error";
    return strdup(s.UTF8String);
}

static SCShareableContent *fetchContent(NSError **outErr) {
    __block SCShareableContent *content = nil;
    __block NSError *err = nil;
    dispatch_semaphore_t sem = dispatch_semaphore_create(0);
    [SCShareableContent getShareableContentExcludingDesktopWindows:YES onScreenWindowsOnly:NO
        completionHandler:^(SCShareableContent *c, NSError *e) {
            content = c; err = e;
            dispatch_semaphore_signal(sem);
        }];
    dispatch_semaphore_wait(sem, dispatch_time(DISPATCH_TIME_NOW, 10 * NSEC_PER_SEC));
    if (outErr) *outErr = err;
    return content;
}

int sck_list_apps(char **json, char **err, int *perm) {
    @autoreleasepool {
        NSError *e = nil;
        SCShareableContent *content = fetchContent(&e);
        if (!content) {
            *err = dupErr(e); *perm = isPermissionError(e);
            return -1;
        }
        NSMutableArray *apps = [NSMutableArray array];
        NSMutableSet *seen = [NSMutableSet set];
        for (SCWindow *w in content.windows) {
            SCRunningApplication *a = w.owningApplication;
            if (!a || a.bundleIdentifier.length == 0 || [seen containsObject:a.bundleIdentifier]) continue;
            if (a.processID == getpid()) continue;
            [seen addObject:a.bundleIdentifier];
            [apps addObject:@{@"id": a.bundleIdentifier, @"name": a.applicationName ?: a.bundleIdentifier}];
        }
        NSData *d = [NSJSONSerialization dataWithJSONObject:apps options:0 error:nil];
        *json = strndup(d.bytes, d.length);
        return 0;
    }
}

@interface SCKAudioOut : NSObject <SCStreamOutput, SCStreamDelegate>
@property uintptr_t handle;
@property (strong) SCStream *stream;
@end

@implementation SCKAudioOut
- (void)stream:(SCStream *)stream didOutputSampleBuffer:(CMSampleBufferRef)sb ofType:(SCStreamOutputType)type {
    if (type != SCStreamOutputTypeAudio || !CMSampleBufferIsValid(sb)) return;
    CMFormatDescriptionRef fd = CMSampleBufferGetFormatDescription(sb);
    const AudioStreamBasicDescription *asbd = CMAudioFormatDescriptionGetStreamBasicDescription(fd);
    if (!asbd) return;
    size_t ablSize = 0;
    CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer(sb, &ablSize, NULL, 0, NULL, NULL, 0, NULL);
    AudioBufferList *abl = malloc(ablSize);
    CMBlockBufferRef block = NULL;
    OSStatus st = CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer(sb, NULL, abl, ablSize, NULL, NULL,
        kCMSampleBufferFlag_AudioBufferList_Assure16ByteAlignment, &block);
    if (st != noErr) { free(abl); return; }
    // SCK delivers Float32, usually non-interleaved; take channel 0 (mono requested).
    AudioBuffer b = abl->mBuffers[0];
    int ch = (asbd->mFormatFlags & kAudioFormatFlagIsNonInterleaved) ? 1 : (int)asbd->mChannelsPerFrame;
    int n = (int)(b.mDataByteSize / sizeof(float)) / (ch > 0 ? ch : 1);
    float *src = (float *)b.mData;
    int16_t *pcm = malloc(sizeof(int16_t) * n);
    for (int i = 0; i < n; i++) {
        float v = src[i * ch];
        if (v > 1) v = 1; else if (v < -1) v = -1;
        pcm[i] = (int16_t)(v * 32767);
    }
    goSCKAudio(self.handle, pcm, n, (int)asbd->mSampleRate);
    free(pcm);
    free(abl);
    if (block) CFRelease(block);
}
@end

void *sck_start(const char *bundleID, uintptr_t handle, char **err, int *perm) {
    @autoreleasepool {
        NSError *e = nil;
        SCShareableContent *content = fetchContent(&e);
        if (!content) { *err = dupErr(e); *perm = isPermissionError(e); return NULL; }
        SCDisplay *display = content.displays.firstObject;
        if (!display) { *err = strdup("no display"); return NULL; }

        SCContentFilter *filter;
        NSString *bid = [NSString stringWithUTF8String:bundleID];
        if (bid.length == 0) {
            filter = [[SCContentFilter alloc] initWithDisplay:display excludingApplications:@[] exceptingWindows:@[]];
        } else {
            SCRunningApplication *app = nil;
            for (SCRunningApplication *a in content.applications)
                if ([a.bundleIdentifier isEqualToString:bid]) { app = a; break; }
            if (!app) { *err = strdup("source app is not running"); return NULL; }
            filter = [[SCContentFilter alloc] initWithDisplay:display includingApplications:@[app] exceptingWindows:@[]];
        }

        SCStreamConfiguration *cfg = [[SCStreamConfiguration alloc] init];
        cfg.capturesAudio = YES;
        cfg.excludesCurrentProcessAudio = YES;
        cfg.sampleRate = 16000;
        cfg.channelCount = 1;
        // Video is mandatory in SCK; keep it tiny and rare.
        cfg.width = 2; cfg.height = 2;
        cfg.minimumFrameInterval = CMTimeMake(1, 1);

        SCKAudioOut *out = [[SCKAudioOut alloc] init];
        out.handle = handle;
        SCStream *stream = [[SCStream alloc] initWithFilter:filter configuration:cfg delegate:out];
        dispatch_queue_t q = dispatch_queue_create("interp.sck.audio", DISPATCH_QUEUE_SERIAL);
        if (![stream addStreamOutput:out type:SCStreamOutputTypeAudio sampleHandlerQueue:q error:&e]) {
            *err = dupErr(e); return NULL;
        }
        out.stream = stream;

        __block NSError *startErr = nil;
        dispatch_semaphore_t sem = dispatch_semaphore_create(0);
        [stream startCaptureWithCompletionHandler:^(NSError *se) { startErr = se; dispatch_semaphore_signal(sem); }];
        dispatch_semaphore_wait(sem, dispatch_time(DISPATCH_TIME_NOW, 10 * NSEC_PER_SEC));
        if (startErr) { *err = dupErr(startErr); *perm = isPermissionError(startErr); return NULL; }
        return (__bridge_retained void *)out;
    }
}

void sck_stop(void *p) {
    if (!p) return;
    SCKAudioOut *out = (__bridge_transfer SCKAudioOut *)p;
    dispatch_semaphore_t sem = dispatch_semaphore_create(0);
    [out.stream stopCaptureWithCompletionHandler:^(NSError *e) { dispatch_semaphore_signal(sem); }];
    dispatch_semaphore_wait(sem, dispatch_time(DISPATCH_TIME_NOW, 5 * NSEC_PER_SEC));
    out.stream = nil;
}
