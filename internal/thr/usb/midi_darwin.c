#include "_cgo_export.h"
#include "midi_darwin.h"

#include <CoreFoundation/CoreFoundation.h>
#include <CoreMIDI/CoreMIDI.h>
#include <ctype.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

struct thrMIDI {
    MIDIClientRef client;
    MIDIPortRef in;
    MIDIPortRef out;
    MIDIEndpointRef dest;
    MIDIEndpointRef src;
    int id;
};

static int copyDisplayName(MIDIEndpointRef ep, char *buf, size_t len) {
    CFStringRef s = NULL;
    if (MIDIObjectGetStringProperty(ep, kMIDIPropertyDisplayName, &s) != noErr || !s) {
        return -1;
    }
    int ok = CFStringGetCString(s, buf, (CFIndex)len, kCFStringEncodingUTF8);
    CFRelease(s);
    return ok ? 0 : -1;
}

static int equalsNoCase(const char *a, const char *b) {
    while (*a && *b) {
        if (tolower((unsigned char)*a) != tolower((unsigned char)*b)) {
            return 0;
        }
        a++;
        b++;
    }
    return *a == 0 && *b == 0;
}

static int containsNoCase(const char *hay, const char *needle) {
    size_t n = strlen(needle);
    if (n == 0) {
        return 1;
    }
    for (const char *p = hay; *p; p++) {
        size_t i = 0;
        while (i < n && p[i] && tolower((unsigned char)p[i]) == tolower((unsigned char)needle[i])) {
            i++;
        }
        if (i == n) {
            return 1;
        }
    }
    return 0;
}

static void setErr(char *errbuf, size_t errlen, const char *msg) {
    if (errbuf && errlen) {
        snprintf(errbuf, errlen, "%s", msg);
    }
}

static MIDIEndpointRef pickDestination(const char *wanted, char *name, size_t namelen) {
    MIDIEndpointRef exact = 0, contains = 0, usb = 0, anyThr = 0;
    char exactName[256] = {0}, containsName[256] = {0}, usbName[256] = {0}, anyName[256] = {0};
    ItemCount n = MIDIGetNumberOfDestinations();
    for (ItemCount i = 0; i < n; i++) {
        MIDIEndpointRef ep = MIDIGetDestination(i);
        char buf[256];
        if (copyDisplayName(ep, buf, sizeof buf) != 0) {
            continue;
        }
        if (wanted && *wanted) {
            if (!exact && equalsNoCase(buf, wanted)) {
                exact = ep;
                snprintf(exactName, sizeof exactName, "%s", buf);
            }
            if (!contains && containsNoCase(buf, wanted)) {
                contains = ep;
                snprintf(containsName, sizeof containsName, "%s", buf);
            }
            continue;
        }
        if (containsNoCase(buf, "thr")) {
            if (!anyThr) {
                anyThr = ep;
                snprintf(anyName, sizeof anyName, "%s", buf);
            }
            if (!usb && !containsNoCase(buf, "bluetooth") && !containsNoCase(buf, "le_")) {
                usb = ep;
                snprintf(usbName, sizeof usbName, "%s", buf);
            }
        }
    }
    if (exact) {
        snprintf(name, namelen, "%s", exactName);
        return exact;
    }
    if (contains) {
        snprintf(name, namelen, "%s", containsName);
        return contains;
    }
    if (usb) {
        snprintf(name, namelen, "%s", usbName);
        return usb;
    }
    if (anyThr) {
        snprintf(name, namelen, "%s", anyName);
        return anyThr;
    }
    return 0;
}

static MIDIEndpointRef pickSource(const char *destName) {
    MIDIEndpointRef exact = 0, contains = 0;
    ItemCount n = MIDIGetNumberOfSources();
    for (ItemCount i = 0; i < n; i++) {
        MIDIEndpointRef ep = MIDIGetSource(i);
        char buf[256];
        if (copyDisplayName(ep, buf, sizeof buf) != 0) {
            continue;
        }
        if (!exact && equalsNoCase(buf, destName)) {
            exact = ep;
        }
        if (!contains && containsNoCase(buf, destName)) {
            contains = ep;
        }
    }
    return exact ? exact : contains;
}

static void readProc(const MIDIPacketList *pktlist, void *refCon, void *srcConnRefCon) {
    (void)srcConnRefCon;
    thrMIDI *m = (thrMIDI *)refCon;
    const MIDIPacket *p = &pktlist->packet[0];
    for (UInt32 i = 0; i < pktlist->numPackets; i++) {
        goMIDIReceive(m->id, (void *)p->data, (int)p->length);
        p = MIDIPacketNext(p);
    }
}

thrMIDI *thrMIDIOpen(int id, const char *wanted, char *errbuf, size_t errlen) {
    setErr(errbuf, errlen, "");
    char destName[256] = {0};
    MIDIEndpointRef dst = pickDestination(wanted, destName, sizeof destName);
    if (!dst) {
        setErr(errbuf, errlen, "no matching MIDI destination found (is the THR connected and CoreMIDI-visible?)");
        return NULL;
    }
    MIDIEndpointRef src = pickSource(destName);
    if (!src) {
        setErr(errbuf, errlen, "the MIDI destination has no matching source endpoint");
        return NULL;
    }

    thrMIDI *m = (thrMIDI *)calloc(1, sizeof(thrMIDI));
    if (!m) {
        setErr(errbuf, errlen, "out of memory");
        return NULL;
    }
    m->id = id;
    m->dest = dst;
    m->src = src;

    if (MIDIClientCreate(CFSTR("guitar-modeler-mcp"), NULL, NULL, &m->client) != noErr) {
        setErr(errbuf, errlen, "MIDIClientCreate failed");
        free(m);
        return NULL;
    }
    if (MIDIInputPortCreate(m->client, CFSTR("thr-in"), readProc, m, &m->in) != noErr) {
        setErr(errbuf, errlen, "MIDIInputPortCreate failed");
        thrMIDIClose(m);
        return NULL;
    }
    if (MIDIOutputPortCreate(m->client, CFSTR("thr-out"), &m->out) != noErr) {
        setErr(errbuf, errlen, "MIDIOutputPortCreate failed");
        thrMIDIClose(m);
        return NULL;
    }
    if (MIDIPortConnectSource(m->in, m->src, NULL) != noErr) {
        setErr(errbuf, errlen, "MIDIPortConnectSource failed");
        thrMIDIClose(m);
        return NULL;
    }
    return m;
}

int thrMIDISend(thrMIDI *m, const unsigned char *bytes, int len) {
    if (!m || !bytes || len <= 0) {
        return -1;
    }
    if (len > 256) {
        return -2;
    }
    unsigned char buf[1024];
    MIDIPacketList *pl = (MIDIPacketList *)buf;
    MIDIPacket *pkt = MIDIPacketListInit(pl);
    pkt = MIDIPacketListAdd(pl, sizeof buf, pkt, 0, (ByteCount)len, bytes);
    if (!pkt) {
        return -3;
    }
    OSStatus err = MIDISend(m->out, m->dest, pl);
    return err == noErr ? 0 : (int)err;
}

void thrMIDIClose(thrMIDI *m) {
    if (!m) {
        return;
    }
    if (m->in) {
        MIDIPortDispose(m->in);
    }
    if (m->out) {
        MIDIPortDispose(m->out);
    }
    if (m->client) {
        MIDIClientDispose(m->client);
    }
    free(m);
}
