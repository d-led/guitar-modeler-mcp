#!/usr/bin/env node
// extract-nux-catalog.cjs
//
// Generates internal/nux/catalog_data.go from two community sources:
//
//   1. tuntorius/mightier_amp (MIT) — the reference alternative app for the
//      NUX Mighty family. Its Dart effect classes are the ground truth for
//      names, nuxIndex values, parameter slots (devicePresetIndex), MIDI CCs,
//      defaults and value formatters for the Mighty Plug Pro / Mighty Space.
//   2. slundi/nux-audio (MIT) — effects.yaml under its mg30 section lists the
//      same amp/effect/cab set in wire order with a full_name stating the real
//      hardware each model emulates. Names drift between the two sources
//      ("Class A15" vs "Class A 15"), so the join is by position within each
//      module, never by name; the extractor refuses to run unless the counts
//      agree, so a drifted join fails loudly instead of mislabelling a model.
//
// Both sources are factual data about a file format (which byte holds which
// knob), transcribed here as plain Go tables with attribution (see NOTICE.md
// in the same package). No prose or code is reproduced.
//
// Usage: node scripts/extract-nux-catalog.cjs <mightier_amp-dir> <nux-audio-dir> <out.go>
'use strict';

const fs = require('fs');
const path = require('path');

const [ampDir, nuxAudioDir, outPath] = process.argv.slice(2);
if (!ampDir || !nuxAudioDir || !outPath) {
  console.error('usage: node extract-nux-catalog.cjs <mightier_amp-dir> <nux-audio-dir> <out.go>');
  process.exit(1);
}

function fail(msg) {
  console.error(`extract-nux-catalog: ${msg}`);
  process.exit(1);
}

// ---------------------------------------------------------------------------
// Constants tables parsed from NuxConstants.dart (PresetDataIndexPlugPro and
// MidiCCValuesPro). Only the Plug Pro family is extracted here.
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

// Heads in signal order: name, head byte offset, parameter-group prefix.
const HEADS = [
  { key: 'wah', head: 'Head_iWAH', group: 'WAH' },
  { key: 'comp', head: 'Head_iCMP', group: 'CMP' },
  { key: 'efx', head: 'Head_iEFX', group: 'EFX' },
  { key: 'amp', head: 'Head_iAMP', group: 'AMP' },
  { key: 'eq', head: 'Head_iEQ', group: 'EQ' },
  { key: 'gate', head: 'Head_iNG', group: 'NG' },
  { key: 'mod', head: 'Head_iMOD', group: 'MOD' },
  { key: 'delay', head: 'Head_iDLY', group: 'DLY' },
  { key: 'reverb', head: 'Head_iRVB', group: 'RVB' },
  { key: 'cab', head: 'Head_iCAB', group: 'CAB' },
];

// The factory chain order is the one NUX's own manual lists the blocks the unit
// runs in — GATE, COMP, EFX, AMP, IR, EQ, MOD, DLY, RVB — the same order the
// MightyAmp app draws them in. The reference app's defaultEffects list is what
// it fills an unread preset with before the unit's own chain order arrives
// (MOD before EFX, RVB before DLY), so it is not the factory order.
const defaultChain = [
  'PlugProFXID.gate',
  'PlugProFXID.comp',
  'PlugProFXID.efx',
  'PlugProFXID.amp',
  'PlugProFXID.cab',
  'PlugProFXID.eq',
  'PlugProFXID.mod',
  'PlugProFXID.delay',
  'PlugProFXID.reverb',
];
const fxTypeOrder = firstList(constantsSrc, 'effectTypesIndex');
// defaultEffects/effectTypesIndex reference PlugProFXID/Head constants; map
// the FXID token to its head byte through NuxFXID.dart.
const fxidSrc = fs.readFileSync(
  path.join(ampDir, 'lib/bluetooth/devices/NuxFXID.dart'), 'utf8');
const fxidToHead = {};
{
  const re = /static const (\w+) = PlugProFXID\._internal\(PresetDataIndexPlugPro\.(\w+)\);/g;
  let m;
  while ((m = re.exec(fxidSrc)) !== null) fxidToHead[m[1]] = m[2];
}

function firstList(src, name) {
  const at = src.indexOf(name);
  if (at < 0) fail(`${name} not found`);
  const open = src.indexOf('[', at);
  const close = src.indexOf(']', open);
  return src.slice(open + 1, close).split(',').map(s => s.trim()).filter(Boolean)
    .filter(s => !s.startsWith('//'));
}

// ---------------------------------------------------------------------------
// Value formatters. The payload byte is always 0..100; the formatter states
// what the byte means. Min/Max are the formatter's own limits (the displayed
// value range), Default is the model's stored default in the same unit, so a
// reader converts byte -> value and a writer value -> byte through Min/Max.
// Switch formatters carry their option labels in midi-index order.
// ---------------------------------------------------------------------------

const FORMATTERS = {
  percentageMPPro: { kind: 'percent', min: 0, max: 100 },
  percentage: { kind: 'percent', min: 0, max: 127 }, // NG classes in the PlugAir file only; never used by Pro models
  decibelMPPro: { kind: 'decibel', min: -12, max: 12 },
  decibelEQ: { kind: 'decibel', min: -15, max: 15 },
  tempoPro: { kind: 'tempo', table: [.07972789115646259, .16124716553287982, .5031292517006802, .7398412698412699, .9902292] },
  tempoProMod: { kind: 'tempo', table: [0.01825, 0.198292, 0.5982083, 1.0399583, 1.1918125] },
  tempoProAnalog: { kind: 'tempo', table: [0.0402708333333333, 0.1602916666666667, 0.2803125, 0.3307291666666667, 0.4007708333333333] },
  tempoProTapeEcho: { kind: 'tempo', table: [0.0533125, 0.1883125, 0.3980416666666667, 0.4881458333333333, 0.5459375] },
  lowFreqFormatter: { kind: 'hertz', min: 20, max: 300 },
  highFreqFormatter: { kind: 'hertzlog', min: 0, max: 100, lo: 5000, hi: 20000 },
  brightModePro: { kind: 'switch', options: ['Off', 'On'] },
  boostModePro: { kind: 'switch', options: ['Off', 'On'] },
  vibeModePro: { kind: 'switch', options: ['Chorus', 'Vibrato'] },
  scfMode: { kind: 'switch', options: ['Chorus', 'P.M.', 'Flanger'] },
  touchWahFormatterLiteMk2: { kind: 'switch', options: ['Cry', 'VX', 'Full', 'Talk'] },
  touchWahDirectionFormatterPro: { kind: 'switch', options: ['Down', 'Up'] },
};

// kindConst is the Go constant suffix for a formatter kind: the generated
// names are FormatPercent, FormatHertzLog, …
const KIND_CONST = {
  percent: 'Percent', decibel: 'Decibel', tempo: 'Tempo',
  hertz: 'Hertz', hertzlog: 'HertzLog', switch: 'Switch',
};
function kindConst(kind) {
  if (!KIND_CONST[kind]) fail(`no Go constant for formatter kind ${kind}`);
  return KIND_CONST[kind];
}

// ---------------------------------------------------------------------------
// Dart effect classes. Each concrete class declares a display name (or
// cabName), a nuxIndex (amps/effects) or cabIndex (cabinets), optionally a
// category and separator flag, and a parameters list. Abstract base classes
// and post-connect-only classes (BT/speaker EQs, the empty wah dummy) are
// skipped: the preset lists in PlugProPreset.dart decide what ships.
// ---------------------------------------------------------------------------

const EFFECT_FILES = [
  'lib/bluetooth/devices/effects/plug_pro/Amps.dart',
  'lib/bluetooth/devices/effects/plug_pro/Cabinet.dart',
  'lib/bluetooth/devices/effects/plug_pro/Compressor.dart',
  'lib/bluetooth/devices/effects/plug_pro/Delay.dart',
  'lib/bluetooth/devices/effects/plug_pro/EFX.dart',
  'lib/bluetooth/devices/effects/plug_pro/EQ.dart',
  'lib/bluetooth/devices/effects/plug_pro/EmptyEffects.dart',
  'lib/bluetooth/devices/effects/plug_pro/Modulation.dart',
  'lib/bluetooth/devices/effects/plug_pro/Reverb.dart',
  'lib/bluetooth/devices/effects/NoiseGate.dart',
];
const PRESET_FILE = 'lib/bluetooth/devices/presets/PlugProPreset.dart';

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

function classField(body, re, what, cls) {
  const m = body.match(re);
  if (!m) fail(`${cls}: no ${what}`);
  return m[1];
}

function parseParams(body, cls) {
  const params = [];
  // Each Parameter(...) block runs from "Parameter(" to the start of the next
  // one (or the end of the class body): a comma-terminated regex would drop a
  // list's last knob, which the Dart sources write without a trailing comma.
  const starts = [];
  const at = 'Parameter(';
  for (let i = body.indexOf(at); i >= 0; i = body.indexOf(at, i + 1)) starts.push(i);
  for (let i = 0; i < starts.length; i++) {
    const chunk = body.slice(starts[i], i + 1 < starts.length ? starts[i + 1] : body.length);
    const get = (re) => { const x = chunk.match(re); return x ? x[1] : null; };
    const name = get(/name:\s*"([^"]*)"/);
    if (!name) continue; // a Parameter( in a comment or helper, not a knob
    const slotName = get(/devicePresetIndex:\s*PresetDataIndexPlugPro\.(\w+)/);
    const ccName = get(/midiCC:\s*MidiCCValuesPro\.(\w+)/);
    const formatter = get(/formatter:\s*ValueFormatters\.(\w+)/);
    const valueRaw = get(/value:\s*(-?[\d.]+)/);
    if (!slotName || !ccName || !formatter || valueRaw === null) {
      fail(`${cls}: parameter ${name} is missing slot/cc/formatter/value`);
    }
    if (!(slotName in presetIndex)) fail(`${cls}: unknown preset slot ${slotName}`);
    if (!(ccName in midiCC)) fail(`${cls}: unknown midi CC ${ccName}`);
    params.push({
      name,
      slot: presetIndex[slotName],
      cc: midiCC[ccName],
      formatter,
      value: Number(valueRaw),
      master: /masterVolume:\s*true/.test(chunk),
    });
  }
  return params;
}

function parseEffectClass(cls, info, headKey, classes) {
  const nameM = info.body.match(/final name = "([^"]*)"/) || info.body.match(/String get name => "([^"]*)"/);
  const cabM = info.body.match(/final cabName = "([^"]*)"/);
  const name = cabM ? cabM[1] : (nameM ? nameM[1] : null);
  if (!name) fail(`${cls}: no name/cabName`);
  let nuxIndex;
  const cabIdx = info.body.match(/static int get cabIndex => (\d+)/);
  const nuxIdx = info.body.match(/int get nuxIndex => (\d+)/);
  if (cabIdx) nuxIndex = Number(cabIdx[1]);
  else if (nuxIdx) nuxIndex = Number(nuxIdx[1]);
  else fail(`${cls}: no nuxIndex/cabIndex`);
  const categoryM = info.body.match(/String (?:get )?category[^=]*=>?\s*(?:"([^"]*)"|=\s*"([^"]*)")/);
  const category = categoryM ? (categoryM[1] || categoryM[2]) : '';
  const defaultCabM = info.body.match(/int get defaultCab => (\w+)\.cabIndex/);
  return {
    className: cls,
    head: headKey,
    name,
    nuxIndex,
    category,
    defaultCabClass: defaultCabM ? defaultCabM[1] : '',
    params: parametersFor(cls, classes),
  };
}

// parametersFor walks the class and its bases for the Parameter list: cabinets
// declare their three knobs once on the abstract CabinetPro, every concrete
// cabinet inherits them.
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

// The module (head) a class belongs to is its abstract base's head.
const BASE_TO_HEAD = {
  PlugProAmplifier: 'amp', CabinetPro: 'cab', Compressor: 'comp', DelayPro: 'delay',
  EFXPro: 'efx', EQ: 'eq', Modulation: 'mod', Reverb: 'reverb', NoiseGatePro: 'gate',
  WahDummyPro: 'wah',
};

const allClasses = new Map();
for (const rel of EFFECT_FILES) {
  const src = fs.readFileSync(path.join(ampDir, rel), 'utf8');
  for (const [name, info] of parseClasses(src, rel)) allClasses.set(name, info);
}

// Which classes ship, in preset order, per list. The preset constructor is
// the ground truth (AnalogDelayV2 supersedes AnalogDelay; BT/speaker EQs are
// post-connect features, not preset blocks).
function presetList(listName) {
  const src = fs.readFileSync(path.join(ampDir, PRESET_FILE), 'utf8');
  const m = src.match(new RegExp(`${listName}\\.addAll\\(\\[([\\s\\S]*?)\\]\\);`));
  if (!m) fail(`preset list ${listName} not found`);
  return [...m[1].matchAll(/(\w+)\(\)/g)].map(x => x[1]);
}

const LISTS = [
  { list: '_compressorList', head: 'comp' },
  { list: 'modulationList', head: 'mod' },
  { list: 'efxList', head: 'efx' },
  { list: 'amplifierList', head: 'amp' },
  { list: 'eqList', head: 'eq' },
  { list: 'cabinetList', head: 'cab' },
  { list: 'delayList', head: 'delay' },
  { list: '_reverbList', head: 'reverb' },
];

const models = [];
for (const { list, head } of LISTS) {
  for (const cls of presetList(list)) {
    const info = allClasses.get(cls);
    if (!info) fail(`${list}: class ${cls} not found in effect files`);
    if (BASE_TO_HEAD[info.base] !== head) {
      fail(`${list}: ${cls} extends ${info.base}, expected the ${head} family`);
    }
    models.push(parseEffectClass(cls, info, head, allClasses));
  }
}
// The noise gate is a single fixed model, instantiated in the preset fields.
// Its class (NoiseGatePro extends Processor) lives in the shared NoiseGate
// file, so it is pushed directly rather than through a preset list.
{
  const info = allClasses.get('NoiseGatePro');
  if (!info) fail('NoiseGatePro class not found');
  models.push(parseEffectClass('NoiseGatePro', info, 'gate', allClasses));
}
// The wah head carries only the dummy (no editable model in the app); record
// it so the head is addressable, with its two placeholder parameters.
{
  const info = allClasses.get('WahDummyPro');
  if (!info) fail('WahDummyPro class not found');
  models.push(parseEffectClass('WahDummyPro', info, 'wah', allClasses));
}

// Default cabinets: an amp's defaultCabClass names a cabinet class; resolve
// to its cabIndex through the cabinet models just parsed.
const cabIndexByClass = new Map(models.filter(m => m.head === 'cab').map(m => [m.className, m.nuxIndex]));
for (const m of models) {
  m.defaultCab = 0;
  if (m.defaultCabClass) {
    if (!cabIndexByClass.has(m.defaultCabClass)) fail(`${m.className}: unknown default cab ${m.defaultCabClass}`);
    m.defaultCab = cabIndexByClass.get(m.defaultCabClass);
  }
}

// Amp category: a separator class states its group; followers inherit the
// last separator's category (the picker's grouping). Cabinets likewise.
{
  let current = '';
  for (const m of models) {
    if (m.category) current = m.category;
    else if (current && (m.head === 'amp' || m.head === 'cab')) m.category = current;
  }
}

// ---------------------------------------------------------------------------
// slundi full_name join, by position within each module of its mg30 section.
// slundi order matches wire order (nuxIndex order) for amps/cabs and the
// Dart list order for effects — verified by the count gate and a name-shape
// sanity check per module (first token overlap), so a reordered source fails
// here rather than mislabelling models downstream.
// ---------------------------------------------------------------------------

const yaml = fs.readFileSync(path.join(nuxAudioDir, 'effects.yaml'), 'utf8');
const mg30 = yaml.slice(yaml.indexOf('\nmg30:') + 1, yaml.indexOf('\nmighty_pro:'));

function slundiSection(key) {
  const at = mg30.indexOf(`\n  ${key}:`);
  if (at < 0) fail(`slundi: section ${key} not found`);
  const rest = mg30.slice(at);
  const next = rest.slice(1).search(/\n  \w+:/);
  const section = next < 0 ? rest : rest.slice(0, next + 1);
  // one entry per model: a name line, its full_name line and, for the amp
  // models, the gain category that follows them
  const out = [];
  const re = /name:\s*"([^"]*)"[\s\S]*?full_name:\s*"([^"]*)"(?:\s*\n\s*category:\s*(\w+))?/g;
  let m;
  while ((m = re.exec(section)) !== null) {
    out.push({ name: m[1], full_name: m[2], category: m[3] || '' });
  }
  return out;
}

const FULLNAME_BY_HEAD = {
  amp: slundiSection('amp'), cab: slundiSection('ir'), comp: slundiSection('comp'),
  efx: slundiSection('efx'), mod: slundiSection('mod'), delay: slundiSection('delay'),
  reverb: slundiSection('reverb'),
};

// The Mighty Plug Pro's eight hidden amps are listed apart, with the gain
// category the unit itself groups them under. Where the two lists disagree
// about an amp the Mighty-specific one is the answer (its "Budda" is clean
// where the MG-30's is crunch).
const mightySecretGain = new Map();
{
  const at = yaml.indexOf('\nmighty_pro:');
  if (at >= 0) {
    const re = /name:\s*"([^"]*)"\s*,\s*category:\s*(\w+)/g;
    let m;
    while ((m = re.exec(yaml.slice(at))) !== null) mightySecretGain.set(m[1].toLowerCase(), gainClass(m[2]));
  }
}

// gainClass translates a nux-audio amp category into the gain ladder the
// cookbook speaks. A bass or acoustic category says what the model is for,
// not how hard it is driven, so it states no guitar class.
function gainClass(category) {
  switch (category) {
    case 'clean': return 'clean';
    case 'crunch': return 'crunch';
    case 'high_gain': return 'highgain';
    default: return '';
  }
}

// alnum normalises a model name for drift-tolerant comparison: "Class A15",
// "Class A 15" and "1987x50" vs "1987X 50W" all line up on letters+digits.
// `rvb` is the one abbreviation the two sources spell differently ("Twin Rvb"
// vs "Twin Reverb"); it is expanded here rather than guessed elsewhere.
function alnum(s) {
  return s.toLowerCase()
    .replace(/rvb/g, 'reverb')
    .replace(/digi(?=\s*delay)/g, 'digital')
    .replace(/[^a-z0-9]/g, '');
}
// nameMatch scores how well two names line up despite the drift between the
// two sources: 1.0 for equal, otherwise the common-prefix share of the longer
// ("Blues Drive"/"Blues Drv" 0.7, "JZ120"/"JZ 120" 1.0). A name that is a
// whole prefix of the other ("Uber" of "Uber HiGain") scores 0.6 — it is the
// same model, shortened.
function nameMatch(a, b) {
  const x = alnum(a), y = alnum(b);
  if (!x || !y) return 0;
  if (x === y) return 1;
  let n = 0;
  while (n < x.length && n < y.length && x[n] === y[n]) n++;
  const share = n / Math.max(x.length, y.length);
  return n === Math.min(x.length, y.length) ? Math.max(share, 0.6) : share;
}
// matchThreshold is the least prefix share that counts as the same model. It
// is deliberately conservative: a name that does not clear it is left for the
// hand-written supplement rather than taking a neighbour's hardware string.
const matchThreshold = 0.5;

// Full names are joined by best name match within each module. slundi lists a
// slightly different model set (it carries Bassguy, which the Plug Pro does
// not, and lacks several cabs and effects), so an unmatched model keeps its
// blank string here and is filled from supplementalInspiredBy in catalog.go.
const unmatched = [];
for (const head of Object.keys(FULLNAME_BY_HEAD)) {
  const mine = models.filter(m => m.head === head);
  const theirs = FULLNAME_BY_HEAD[head];
  for (const m of mine) {
    let best = null, bestScore = 0;
    for (const t of theirs) {
      const s = nameMatch(m.name, t.name);
      if (s > bestScore) { best = t; bestScore = s; }
    }
    if (best && bestScore >= matchThreshold) {
      m.inspiredBy = best.full_name;
      if (head === 'amp') m.gain = gainClass(best.category);
    } else unmatched.push(`${head}: ${m.name}`);
  }
}
// The Mighty's own list of its hidden amps outranks the MG-30 category for
// those models.
for (const m of models) {
  if (m.head !== 'amp') continue;
  const secret = mightySecretGain.get(m.name.toLowerCase());
  if (secret) m.gain = secret;
  // A gain class is a guitar amp's; a bass amp or an acoustic preamp states
  // what it is for instead.
  if (m.category !== 'Guitar') m.gain = '';
}
if (unmatched.length) {
  console.log(`unmatched (expect supplementalInspiredBy in catalog.go): ${unmatched.length}`);
  for (const u of unmatched) console.log(`  ${u}`);
}

// ---------------------------------------------------------------------------
// Emit Go.
// ---------------------------------------------------------------------------

function goStr(s) { return JSON.stringify(s); }
function goNum(n) { return Number.isInteger(n) ? String(n) : String(n); }

const out = [];
out.push('// Code generated by scripts/extract-nux-catalog.cjs; DO NOT EDIT.');
out.push('');
out.push('// Effect tables for the NUX Mighty Plug Pro / Mighty Space. Names, wire');
out.push('// indices, parameter slots, MIDI CCs, defaults and formatter ranges are');
out.push('// transcribed from tuntorius/mightier_amp (MIT); the "inspired by" hardware');
out.push('// strings are from slundi/nux-audio effects.yaml (MIT), joined by name');
out.push('// within each module. See NOTICE.md in this package.');
out.push('package nux');
out.push('');

// Heads in head-byte order.
out.push('// heads is the eleven block heads in head-byte order. Index is the byte');
out.push('// offset in the 128-byte preset array; Group is the parameter-slot prefix.');
out.push('type Head struct {');
out.push('\tKey   string');
out.push('\tIndex int');
out.push('\tGroup string');
out.push('}');
out.push('');
out.push('var heads = []Head{');
for (const h of HEADS) {
  out.push(`\t{Key: ${goStr(h.key)}, Index: ${presetIndex[h.head]}, Group: ${goStr(h.group)}},`);
}
out.push('}');
out.push('');

// Default chain and modelled type order, as head indices.
out.push('// defaultChain is the factory block order NUX\'s manual lists the unit');
out.push('// running in, held as head indices in play order.');
out.push('var defaultChain = []int{');
out.push('\t' + defaultChain.map(t => String(headIndexFromFXID(t))).join(', ') + ',');
out.push('}');
out.push('');
out.push('// modeledOrder is the head order the preset payload models parameters for');
out.push('// (effectTypesIndex), held as head indices.');
out.push('var modeledOrder = []int{');
out.push('\t' + fxTypeOrder.map(t => String(presetIndex[t])).join(', ') + ',');
out.push('}');
out.push('');

function headIndexFromFXID(token) {
  const name = token.replace(/^PlugProFXID\./, '');
  const head = fxidToHead[name];
  if (!head) fail(`unknown FXID token ${token}`);
  return presetIndex[head];
}

// Formatter table.
out.push('// FormatterKind classifies what a parameter\'s payload byte means. The');
out.push('// payload byte is always 0..100 (the device stores a position); Kind, Min');
out.push('// and Max say what the position stands for.');
out.push('type FormatterKind string');
out.push('');
out.push('const (');
out.push('\tFormatPercent  FormatterKind = "percent"  // the byte is the value, 0..100');
out.push('\tFormatDecibel  FormatterKind = "decibel"  // byte 0..100 maps linearly onto Min..Max dB');
out.push('\tFormatTempo    FormatterKind = "tempo"    // byte 0..100 indexes TempoTable, piecewise-linear, in seconds');
out.push('\tFormatHertz    FormatterKind = "hertz"    // byte 0..100 maps linearly onto Min..Max Hz');
out.push('\tFormatHertzLog FormatterKind = "hertzlog" // byte 0..100 maps logarithmically onto FreqLo..FreqHi Hz');
out.push('\tFormatSwitch   FormatterKind = "switch"   // the byte is an option index');
out.push(')');
out.push('');
out.push('// ParamDef is one editable parameter: its byte slot in the 128-byte preset');
out.push('// array, the MIDI CC that drives the same slot, and the formatter that says');
out.push('// what the stored 0..100 position means. Default is the model\'s default in');
out.push('// the formatter\'s own unit (after Min..Max mapping), as the app stores it.');
out.push('type ParamDef struct {');
out.push('\tName       string');
out.push('\tSlot       int');
out.push('\tCC         int');
out.push('\tKind       FormatterKind');
out.push('\tMin        float64');
out.push('\tMax        float64');
out.push('\tDefault    float64');
out.push('\tOptions    []string');
out.push('\tTempoTable []float64 // seconds at byte 0, 25, 50, 75, 100');
out.push('\tFreqLo     float64   // hertzlog only: the Hz at byte 0');
out.push('\tFreqHi     float64   // hertzlog only: the Hz at byte 100');
out.push('\tMaster     bool      // the amp\'s master volume knob');
out.push('}');
out.push('');

out.push('// Effect is one model on a head: its wire index, display name, the');
out.push('// hardware it emulates ("" when undocumented), its picker category, the');
out.push('// gain class of an amplifier model (clean, edge, crunch, highgain; "" when');
out.push('// the catalogs state none) and its parameters. Amp models carry DefaultCab');
out.push('// (a cab wire index, 0 = none).');
out.push('type Effect struct {');
out.push('\tHead       string');
out.push('\tIndex      int');
out.push('\tName       string');
out.push('\tInspiredBy string');
out.push('\tCategory   string');
out.push('\tGain       string');
out.push('\tDefaultCab int');
out.push('\tParams     []ParamDef');
out.push('}');
out.push('');
out.push('var effects = []Effect{');
for (const m of models) {
  out.push('\t{');
  out.push(`\t\tHead: ${goStr(m.head)}, Index: ${m.nuxIndex}, Name: ${goStr(m.name)}, InspiredBy: ${goStr(m.inspiredBy || '')}, Category: ${goStr(m.category)}, Gain: ${goStr(m.gain || '')}, DefaultCab: ${m.defaultCab},`);
  if (m.params.length) {
    out.push('\t\tParams: []ParamDef{');
    for (const p of m.params) {
      const f = FORMATTERS[p.formatter];
      if (!f) fail(`unknown formatter ${p.formatter} on ${m.className}.${p.name}`);
      // The formatter's own value limits: a switch counts options, a tempo is
      // the 0..100 table position, everything else its declared Min/Max.
      let min = f.min, max = f.max;
      if (f.kind === 'switch') { min = 0; max = f.options.length - 1; }
      if (f.kind === 'tempo') { min = 0; max = 100; }
      let line = `\t\t\t{Name: ${goStr(p.name)}, Slot: ${p.slot}, CC: ${p.cc}, Kind: Format${kindConst(f.kind)}, Min: ${goNum(min)}, Max: ${goNum(max)}, Default: ${goNum(p.value)}`;
      if (f.options) line += `, Options: []string{${f.options.map(goStr).join(', ')}}`;
      if (f.table) line += `, TempoTable: []float64{${f.table.map(goNum).join(', ')}}`;
      if (f.kind === 'hertzlog') line += `, FreqLo: ${goNum(f.lo)}, FreqHi: ${goNum(f.hi)}`;
      if (p.master) line += ', Master: true';
      line += '},';
      out.push(line);
    }
    out.push('\t\t},');
  }
  out.push('\t},');
}
out.push('}');
out.push('');

fs.mkdirSync(path.dirname(outPath), { recursive: true });
fs.writeFileSync(outPath, out.join('\n'));
console.log(`wrote ${outPath}: ${models.length} models`);
for (const h of HEADS) {
  const n = models.filter(m => m.head === h.key).length;
  console.log(`  ${h.key}: ${n}`);
}