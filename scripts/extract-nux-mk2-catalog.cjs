#!/usr/bin/env node
// extract-nux-mk2-catalog.cjs
//
// Generates internal/nuxmk2/catalog_data.go from tuntorius/mightier_amp (MIT):
// the Dart effect classes the Mighty Lite MKII / Mighty 8BT MKII instantiates
// in MightyMk2Preset.dart are the ground truth for the unit's model names,
// nuxIndex values, parameter byte slots, MIDI CCs, defaults and value
// formatters.
//
// The MKII units run the Mighty's shared amp and cabinet models and their own
// effect sets: the amp and cab rows are the Plug Pro's (see internal/nux), so
// only the four effect heads are generated here.
//
// Both units write the same payload (the 113 bytes a nux://MightyAmp: QR code
// carries), so one catalog serves both.
//
// Usage: node scripts/extract-nux-mk2-catalog.cjs <mightier_amp-dir> <out.go>
'use strict';

const fs = require('fs');
const path = require('path');

const [ampDir, outPath] = process.argv.slice(2);
if (!ampDir || !outPath) {
  console.error('usage: node extract-nux-mk2-catalog.cjs <mightier_amp-dir> <out.go>');
  process.exit(1);
}

function fail(msg) {
  console.error(`extract-nux-mk2-catalog: ${msg}`);
  process.exit(1);
}

// ---------------------------------------------------------------------------
// Constants tables parsed from NuxConstants.dart. The MKII classes address the
// same byte slots the Plug Pro's do (PresetDataIndexPlugPro), so the same
// tables apply.
// ---------------------------------------------------------------------------

function parseConstTable(src, className) {
  const start = src.indexOf(`class ${className}`);
  if (start < 0) fail(`class ${className} not found`);
  const body = src.slice(start);
  const end = body.indexOf('\n}\n');
  const table = {};
  const re = /static const (\w+) = (\d+);/g;
  let m;
  while ((m = re.exec(body.slice(0, end))) !== null) {
    table[m[1]] = Number(m[2]);
  }
  return table;
}

const constantsSrc = fs.readFileSync(
  path.join(ampDir, 'lib/bluetooth/devices/NuxConstants.dart'), 'utf8');
const presetIndex = parseConstTable(constantsSrc, 'PresetDataIndexPlugPro');
const midiCC = parseConstTable(constantsSrc, 'MidiCCValuesPro');

// Heads in the order the MKII preset runs its blocks: the preset's own block
// fields. A MKII unit's chain is fixed (reorderableFXChain is false), so this
// order is the whole chain.
const HEADS = [
  { key: 'gate', head: 'Head_iNG', group: 'NG' },
  { key: 'efx', head: 'Head_iEFX', group: 'EFX' },
  { key: 'amp', head: 'Head_iAMP', group: 'AMP' },
  { key: 'cab', head: 'Head_iCAB', group: 'CAB' },
  { key: 'mod', head: 'Head_iMOD', group: 'MOD' },
  { key: 'delay', head: 'Head_iDLY', group: 'DLY' },
  { key: 'reverb', head: 'Head_iRVB', group: 'RVB' },
];

// ---------------------------------------------------------------------------
// Value formatters (a subset of the Plug Pro's: the MKII effect classes use
// these). The payload byte is always 0..100; the formatter states what the
// byte means.
// ---------------------------------------------------------------------------

const FORMATTERS = {
  percentageMPPro: { kind: 'percent', min: 0, max: 100 },
  percentage: { kind: 'percent', min: 0, max: 127 },
  decibelMPPro: { kind: 'decibel', min: -12, max: 12 },
  decibelEQ: { kind: 'decibel', min: -15, max: 15 },
  lowFreqFormatter: { kind: 'hertz', min: 20, max: 300 },
  highFreqFormatter: { kind: 'hertzlog', min: 0, max: 100, lo: 5000, hi: 20000 },
  brightModePro: { kind: 'switch', options: ['Off', 'On'] },
  boostModePro: { kind: 'switch', options: ['Off', 'On'] },
  scfMode: { kind: 'switch', options: ['Chorus', 'P.M.', 'Flanger'] },
  touchWahDirectionFormatterPro: { kind: 'switch', options: ['Down', 'Up'] },
  tempoPro: { kind: 'tempo', table: [.07972789115646259, .16124716553287982, .5031292517006802, .7398412698412699, .9902292] },
  tempoProMod: { kind: 'tempo', table: [0.01825, 0.198292, 0.5982083, 1.0399583, 1.1918125] },
  tempoProAnalog: { kind: 'tempo', table: [0.0402708333333333, 0.1602916666666667, 0.2803125, 0.3307291666666667, 0.4007708333333333] },
  tempoProTapeEcho: { kind: 'tempo', table: [0.0533125, 0.1883125, 0.3980416666666667, 0.4881458333333333, 0.5459375] },
  vibeModePro: { kind: 'switch', options: ['Chorus', 'Vibrato'] },
  touchWahFormatterLiteMk2: { kind: 'switch', options: ['Cry', 'VX', 'Full', 'Talk'] },
};

const KIND_CONST = {
  percent: 'Percent', decibel: 'Decibel', tempo: 'Tempo',
  hertz: 'Hertz', hertzlog: 'HertzLog', switch: 'Switch',
};
function kindConst(kind) {
  if (!KIND_CONST[kind]) fail(`no Go constant for formatter kind ${kind}`);
  return KIND_CONST[kind];
}

// ---------------------------------------------------------------------------
// Dart effect classes.
// ---------------------------------------------------------------------------

const EFFECT_FILES = [
  'lib/bluetooth/devices/effects/plug_pro/EFX.dart',
  'lib/bluetooth/devices/effects/plug_pro/Modulation.dart',
  'lib/bluetooth/devices/effects/plug_pro/Delay.dart',
  'lib/bluetooth/devices/effects/plug_pro/Reverb.dart',
  'lib/bluetooth/devices/effects/liteMk2/efx.dart',
  'lib/bluetooth/devices/effects/liteMk2/modulation.dart',
  'lib/bluetooth/devices/effects/liteMk2/delay.dart',
  'lib/bluetooth/devices/effects/liteMk2/reverb.dart',
];
const PRESET_FILE = 'lib/bluetooth/devices/presets/MightyMk2Preset.dart';

// The preset lists that make up the MKII effect catalogue. The amp and
// cabinet lists are the shared Mighty models and live in internal/nux.
const LISTS = [
  { list: '_efxList', head: 'efx' },
  { list: '_modulationList', head: 'mod' },
  { list: '_delayList', head: 'delay' },
  { list: '_reverbList', head: 'reverb' },
];

function parseClasses(src, fileLabel) {
  const classes = new Map();
  const classRe = /class (\w+) extends (\w+) \{/g;
  let m;
  const starts = [];
  while ((m = classRe.exec(src)) !== null) starts.push({ name: m[1], base: m[2], at: m.index });
  for (let i = 0; i < starts.length; i++) {
    const end = i + 1 < starts.length ? starts[i + 1].at : src.length;
    const body = src.slice(starts[i].at, end);
    classes.set(starts[i].name, { ...starts[i], body, file: fileLabel });
  }
  return classes;
}

function parseParams(body, cls) {
  const params = [];
  const starts = [];
  const at = 'Parameter(';
  for (let i = body.indexOf(at); i >= 0; i = body.indexOf(at, i + 1)) starts.push(i);
  for (let i = 0; i < starts.length; i++) {
    const chunk = body.slice(starts[i], i + 1 < starts.length ? starts[i + 1] : body.length);
    const get = (re) => { const x = chunk.match(re); return x ? x[1] : null; };
    const name = get(/name:\s*"([^"]*)"/);
    if (!name) continue;
    const slotName = get(/devicePresetIndex:\s*PresetDataIndexPlugPro\.(\w+)/);
    const slotLiteral = slotName ? null : get(/devicePresetIndex:\s*(\d+)/);
    const ccName = get(/midiCC:\s*MidiCCValuesPro\.(\w+)/);
    const formatter = get(/formatter:\s*ValueFormatters\.(\w+)/);
    const valueRaw = get(/value:\s*(-?[\d.]+)/);
    if ((!slotName && slotLiteral === null) || !ccName || !formatter || valueRaw === null) {
      fail(`${cls}: parameter ${name} is missing slot/cc/formatter/value`);
    }
    if (slotName && !(slotName in presetIndex)) fail(`${cls}: unknown preset slot ${slotName}`);
    if (!(ccName in midiCC)) fail(`${cls}: unknown midi CC ${ccName}`);
    // A literal devicePresetIndex of 0 names no byte: the reference app leaves
    // those knobs on the wrong slot (the MKII Touch Wah), and EDITOR_FIXES puts
    // them where the unit keeps them.
    if (slotLiteral !== null && Number(slotLiteral) !== 0) {
      fail(`${cls}: parameter ${name} addresses preset byte ${slotLiteral} by number`);
    }
    params.push({
      name,
      slot: slotName ? presetIndex[slotName] : 'NoSlot',
      cc: midiCC[ccName],
      formatter,
      value: Number(valueRaw),
      master: /masterVolume:\s*true/.test(chunk),
    });
  }
  return params;
}

// parametersFor walks the class and its bases for the Parameter list: a class
// that only renames a shared effect inherits its knobs.
function parametersFor(cls, classes) {
  const seen = new Set();
  let cur = cls;
  while (cur && classes.has(cur) && !seen.has(cur)) {
    seen.add(cur);
    const info = classes.get(cur);
    const params = parseParams(info.body, cls);
    if (params.length) return params;
    cur = info.base;
  }
  return [];
}

// familyHead names the head a class belongs to by walking its bases to the
// abstract class the effect files declare (EFXPro, DelayPro, Modulation, …).
const BASE_TO_HEAD = {
  DelayPro: 'delay', EFXPro: 'efx', Modulation: 'mod', Reverb: 'reverb',
};
function familyHead(info, classes) {
  const seen = new Set();
  let cur = info;
  while (cur && !seen.has(cur.name)) {
    seen.add(cur.name);
    if (BASE_TO_HEAD[cur.base]) return BASE_TO_HEAD[cur.base];
    cur = classes.get(cur.base);
  }
  return '';
}

// inheritedName walks the class chain for the display name: a MKII class that
// only renumbers a shared effect (FlangerLiteMk2 extends FlangerPro) carries
// the base's name.
function inheritedName(info, classes) {
  const seen = new Set();
  let cur = info;
  while (cur && !seen.has(cur.name)) {
    seen.add(cur.name);
    const m = cur.body.match(/final name = "([^"]*)"/) || cur.body.match(/String get name => "([^"]*)"/);
    if (m) return m[1];
    cur = classes.get(cur.base);
  }
  return null;
}

function parseEffectClass(cls, info, headKey, classes) {
  const name = inheritedName(info, classes);
  if (!name) fail(`${cls}: no name`);
  const nuxIdx = info.body.match(/int get nuxIndex => (\d+)/);
  if (!nuxIdx) fail(`${cls}: no nuxIndex`);
  return {
    className: cls,
    head: headKey,
    name,
    nuxIndex: Number(nuxIdx[1]),
    params: parametersFor(cls, classes),
  };
}

const allClasses = new Map();
for (const rel of EFFECT_FILES) {
  const src = fs.readFileSync(path.join(ampDir, rel), 'utf8');
  for (const [name, info] of parseClasses(src, rel)) allClasses.set(name, info);
}

// Which classes ship, in preset order, per list: the preset constructor is
// the ground truth.
function presetList(listName) {
  const src = fs.readFileSync(path.join(ampDir, PRESET_FILE), 'utf8');
  const m = src.match(new RegExp(`${listName}\\.addAll\\(\\[([\\s\\S]*?)\\]\\);`));
  if (!m) fail(`preset list ${listName} not found`);
  return [...m[1].matchAll(/(\w+)\(\)/g)].map(x => x[1]);
}

// NUX's own Mighty Editor (2.4.7.5) embeds a per-device catalog that states the
// byte slot and default of every knob. It corrects the reference app in three
// places for this unit: the MKII pair has no compressor head, so the K Comp sits
// on the efx slots rather than the Plug Pro's CMP slots, and the Touch Wah's
// slots are efx slots — the reference app leaves all three at 0 — with its own
// defaults. The slot is the head's group base (EFX_Para1 = 20) plus the
// editor's offset.
const EDITOR_FIXES = {
  'efx/K Comp': { slots: [20, 21, 22] },
  'efx/Touch Wah': { slots: [20, 21, 22], defaults: [0, 35, 90] },
};

// ampIndices is the amplifier list the unit offers: the shared Mighty amplifier
// indices, minus the eight the unit's picker leaves out (Twin Rvb 5, Class A15
// 8, Vibro King 18, Budda 19, Brit Blues 22, Match 23, Brit 2000 24, Uber 25).
const ampIndices = [1, 2, 3, 4, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 20, 21, 26, 27, 28, 29];

const models = [];
for (const { list, head } of LISTS) {
  for (const cls of presetList(list)) {
    const info = allClasses.get(cls);
    if (!info) fail(`${list}: class ${cls} not found in effect files`);
    const family = familyHead(info, allClasses);
    if (family !== head) fail(`${list}: ${cls} extends ${info.base} (${family || 'unknown'}), expected the ${head} family`);
    const model = parseEffectClass(cls, info, head, allClasses);
    const fix = EDITOR_FIXES[`${model.head}/${model.name}`];
    if (fix) {
      if (fix.slots.length !== model.params.length) fail(`${model.name}: the editor's fix names ${fix.slots.length} slots, the class has ${model.params.length} knobs`);
      model.params.forEach((p, i) => {
        p.slot = fix.slots[i];
        if (fix.defaults) p.value = fix.defaults[i];
      });
    }
    models.push(model);
  }
}

// ---------------------------------------------------------------------------
// Go source.
// ---------------------------------------------------------------------------

function paramLiteral(p) {
  const f = FORMATTERS[p.formatter];
  if (!f) fail(`unknown formatter ${p.formatter} on ${p.name}`);
  const parts = [`Name: ${JSON.stringify(p.name)}`, `Slot: ${p.slot}`, `CC: ${p.cc}`,
    `Kind: Format${kindConst(f.kind)}`];
  if (f.kind === 'tempo') {
    parts.push('Min: 0', 'Max: 100', `TempoTable: []float64{${f.table.join(', ')}}`);
  } else if (f.options) {
    parts.push('Min: 0', `Max: ${f.options.length - 1}`);
  } else {
    parts.push(`Min: ${f.min}`, `Max: ${f.max}`);
  }
  if (f.options) parts.push(`Options: []string{${f.options.map(o => JSON.stringify(o)).join(', ')}}`);
  if (f.kind === 'hertzlog') parts.push(`FreqLo: ${f.lo}`, `FreqHi: ${f.hi}`);
  parts.push(`Default: ${p.value}`);
  if (p.master) parts.push('Master: true');
  return `{${parts.join(', ')}}`;
}

const headTable = HEADS.map(h => {
  if (!(h.head in presetIndex)) fail(`unknown head constant ${h.head}`);
  return `\t{Key: ${JSON.stringify(h.key)}, Index: ${presetIndex[h.head]}, Group: ${JSON.stringify(h.group)}}`;
}).join(',\n');

// Models that share a knob layout share the list: the four Mighty delays are
// the same three knobs in the same slots, and a table that says so once keeps
// the payload layout readable.
const paramSets = [];
function paramSetName(model) {
  const rendered = model.params.map(paramLiteral).join(', ');
  let set = paramSets.find(p => p.rendered === rendered);
  if (!set) {
    set = { name: `${camel(model.head + ' ' + model.name)}Params`, rendered, params: model.params };
    paramSets.push(set);
  }
  return set;
}

// camel turns a head and model name into a Go identifier prefix: "efx T
// Screamer" -> "efxTScreamer", "mod S.C.F." -> "modScf".
function camel(s) {
  const words = s.replace(/[^A-Za-z0-9]+/g, ' ').trim().toLowerCase().split(/\s+/);
  return words.map((w, i) => i === 0 ? w : w[0].toUpperCase() + w.slice(1)).join('');
}

const body = models.map(m => {
  const set = paramSetName(m);
  return `\t{
\t\tHead: ${JSON.stringify(m.head)}, Index: ${m.nuxIndex}, Name: ${JSON.stringify(m.name)},
\t\tParams: ${set.name},
\t},`;
}).join('\n');

const sets = paramSets.map(set => `var ${set.name} = []ParamDef{
${set.params.map(p => `\t${paramLiteral(p)},`).join('\n')}
}`).join('\n\n');

const out = `// Code generated by scripts/extract-nux-mk2-catalog.cjs; DO NOT EDIT.

// Effect tables for the NUX Mighty Lite MKII / Mighty 8BT MKII. Names, wire
// indices, parameter slots, MIDI CCs, defaults and formatter ranges are
// transcribed from tuntorius/mightier_amp (MIT), the reference app that reads
// and writes these units; the amp, cabinet and gate models are the shared
// Mighty ones and live in internal/nux. See NOTICE.md in this package.
package nuxmk2

// heads is the seven block heads in the order the unit runs them. Index is
// the byte offset in the preset payload.
var heads = []Head{
${headTable},
}

// defaultChain is the unit's block order: a MKII unit's chain is not
// reorderable, so this is the only order there is.
var defaultChain = []int{
${HEADS.map(h => `\t${presetIndex[h.head]},`).join('\n')}
}

// ampIndices is the amplifier list the unit offers, as wire indices of the
// shared Mighty amplifier list.
var ampIndices = []int{
${ampIndices.map(i => `\t${i},`).join('\n')}
}

// The knob lists the models share, named for the layout they describe.
${sets}

var effects = []Effect{
${body}
}
`;

fs.mkdirSync(path.dirname(outPath), { recursive: true });
fs.writeFileSync(outPath, out);
console.log(`wrote ${outPath}: ${models.length} models`);
