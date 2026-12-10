// Package mooer is the device-specific backend for the Mooer multi-effects
// units this build supports: the GE150 Pro / GE150 Pro Li, the classic GE150 and
// the GE200. It models the device's fixed nine-module signal chain and the .mo
// single-preset file format, and is intentionally independent of every other
// device backend (see internal/catalog and internal/rig for the HeadRush
// Gigboard).
//
// The device numbers each module's effect by an 8-bit index (effect_type) into
// that module's own list. Those lists are the same 55 amplifiers, 26 cabinets
// and 151 effects on every unit of the GE150 family, in the same order, so one
// set of tables (mooerAmps, mooerCabs, mooerEffects) serves them all: see
// ge200.go for the models and ge150.go for the two modules the classic GE150
// numbers differently. What the units do not share is the .mo layout: the GE200
// and the GE150 Pro record a binary preset, the classic GE150 a JSON document,
// and each Model carries its own codec.
//
// The model names and the hardware they stand for are the owner's manuals':
// the GE150 Pro / Pro Li manual (Annex 1, "AMPplifier modules"), the GE150
// manual and the GE150 Max manual all print the same 55 models with the same
// "based on" column. The index order is the one the GE150 editor's own preset
// data carries, because a manual's annex is a reading order, not a wire order -
// its delay list, for one, puts DYNAMIC third where the device stores MOD there.
package mooer
