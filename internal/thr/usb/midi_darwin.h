#ifndef GUITAR_MODELER_MCP_MIDI_DARWIN_H
#define GUITAR_MODELER_MCP_MIDI_DARWIN_H

#include <stddef.h>

typedef struct thrMIDI thrMIDI;

// thrMIDIOpen finds a CoreMIDI destination/source pair (empty wanted name
// prefers the USB THR endpoint), creates the in/out ports and connects the
// source. On success it returns an opaque handle; on failure NULL and a
// human-readable message in errbuf.
thrMIDI *thrMIDIOpen(int id, const char *wanted, char *errbuf, size_t errlen);

// thrMIDISend sends one SysEx message (at most 256 bytes in this protocol).
int thrMIDISend(thrMIDI *m, const unsigned char *bytes, int len);

// thrMIDIClose disposes the ports and client and frees the handle.
void thrMIDIClose(thrMIDI *m);

#endif
