// SPDX-License-Identifier: GPL-3.0-or-later
//
// Unit tests for src/js/ht_common.js
//
// Run with:
//   node --test src/js/test_ht_common.js
//
// ht_common.js is a browser-only script. It is evaluated inside a Node.js
// `vm` sandbox with minimal stubs for $, document, and window. Calendar
// helpers come from js/calendar.js plus the mod/amod helpers that the app
// loads from js/astro.js. The test file intentionally does not start with
// "ht_" so the publisher's minifier (which processes files matching "^ht_")
// leaves it out of the generated js/ output.

const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const CALENDAR_PATH = path.join(__dirname, '..', '..', 'js', 'calendar.js');
const ASTRO_PATH = path.join(__dirname, '..', '..', 'js', 'astro.js');
const HT_COMMON_PATH = path.join(__dirname, 'ht_common.js');

const CALENDAR_SRC = fs.readFileSync(CALENDAR_PATH, 'utf8');
const ASTRO_SRC = fs.readFileSync(ASTRO_PATH, 'utf8');
const HT_COMMON_SRC = fs.readFileSync(HT_COMMON_PATH, 'utf8');

// Same values as lang/*/common_keywords.json keywords[144] and keywords[146].
const CODE_RABBIT_LINK = '<a href="https://www.coderabbit.ai/" target="_blank">CodeRabbit</a>';
const QODO_LINK = '<a href="https://www.qodo.ai/" target="_blank">Qodo</a>';

function createSandbox() {
  const calls = [];
  const $ = function (selector) {
    calls.push(['$', selector]);
    const obj = {
      length: 0,
      prop() { calls.push(['prop', ...arguments]); return obj; },
      html() { calls.push(['html', ...arguments]); return obj; },
      append() { calls.push(['append', ...arguments]); return obj; },
      text() { calls.push(['text', ...arguments]); return obj; },
      css() { calls.push(['css', ...arguments]); return obj; },
      val() { calls.push(['val', ...arguments]); return obj; },
      on() { calls.push(['on', ...arguments]); return obj; },
      off() { calls.push(['off', ...arguments]); return obj; },
      each() { calls.push(['each', ...arguments]); return obj; },
      hide() { return obj; },
      show() { return obj; },
      remove() { return obj; },
    };
    return obj;
  };
  $.calls = calls;

  const sandbox = {
    $,
    console,
    Date,
    Intl,
    Math,
    JSON,
    setTimeout,
    clearTimeout,
    setInterval,
    clearInterval,
    URLSearchParams,
    navigator: { language: 'en-US', userLanguage: 'en-US' },
    window: {
      addEventListener() {},
      innerWidth: 1024,
      location: { href: 'http://localhost/', search: '' },
      history: { replaceState() {}, pushState() {} },
      open() { return null; }
    },
    document: {
      addEventListener() {},
      querySelector() { return null; },
      querySelectorAll() { return []; },
      getElementById() { return null; },
      getElementsByClassName() { return []; },
      execCommand() { return false; },
      createElement() { return {}; }
    }
  };

  vm.createContext(sandbox);

  // mod/amod are defined in js/astro.js, which loads before js/calendar.js in
  // the app and provides both the modulo helpers and sunpos() used by the
  // Chinese calendar converter.
  vm.runInContext(
    'function mod(a, b) { return a - (b * Math.floor(a / b)); }' +
    ' function amod(a, b) { return mod(a - 1, b) + 1; }',
    sandbox
  );

  vm.runInContext(ASTRO_SRC, sandbox);
  vm.runInContext(CALENDAR_SRC, sandbox);
  vm.runInContext(HT_COMMON_SRC, sandbox);

  // ht_common.js declares `let keywords = []`; assign through the context so
  // the lexical binding actually used by the functions is populated.
  vm.runInContext(`
    keywords = [];
    for (let i = 0; i < 200; i++) keywords[i] = 'kw' + i;
    keywords[35] = 'Editors of History Tracers';
    keywords[37] = 'Reviewers of History Tracers';
    keywords[41] = 'JD';
    keywords[43] = 'BC';
    keywords[144] = ${JSON.stringify(CODE_RABBIT_LINK)};
    keywords[146] = ${JSON.stringify(QODO_LINK)};
  `, sandbox);

  const run = (expr) => vm.runInContext(expr, sandbox);
  return { sandbox, run, calls };
}

test('htAdjustGregorianZeroYear replaces the last year token with zero', () => {
  const { run } = createSandbox();
  assert.equal(run(`htAdjustGregorianZeroYear('January 1, 2024')`), 'January 1, 0');
  assert.equal(run(`htAdjustGregorianZeroYear('  Jan 5  2024  ')`), 'Jan 5 0');
  assert.equal(run(`htAdjustGregorianZeroYear('2024')`), '0');
  assert.equal(run(`htAdjustGregorianZeroYear('')`), '');
  assert.equal(run(`htAdjustGregorianZeroYear(null)`), '');
  assert.equal(run(`htAdjustGregorianZeroYear(123)`), 123);
});

test('htConvertGregorianYearToJD matches gregorian_to_jd for the current month/day', () => {
  const { run } = createSandbox();
  const now = new Date();
  const expected = run(`gregorian_to_jd(2024, ${now.getMonth()}, ${now.getDate()})`);
  assert.equal(run(`htConvertGregorianYearToJD(2024)`), expected);
});

test('htConvertGregorianYear converts gregorian years', () => {
  const { run } = createSandbox();
  assert.equal(run(`htConvertGregorianYear('gregory', 2024)`), '2024');
  assert.equal(run(`htConvertGregorianYear('gregory', -1000)`), '1000 BC');
  assert.equal(run(`htConvertGregorianYear('gregory', 'now')`), String(new Date().getFullYear()));
  assert.equal(run(`htConvertGregorianYear('hispanic', 2024)`), '2062');
  const now = new Date();
  const jd = run(`gregorian_to_jd(2024, ${now.getMonth()}, ${now.getDate()})`);
  assert.equal(run(`htConvertGregorianYear('julian', 2024)`), jd + ' JD');
  const meso = run(`htConvertGregorianYear('mesoamerican', 2024)`);
  assert.match(meso, /Haab:/);
  assert.match(meso, /Tzolkin:/);
});

test('htConvertGregorianYear handles years beyond the JS Date range', () => {
  const { run } = createSandbox();
  // -2500000 (e.g. the "Humans" entry in families.json) cannot be stored in
  // a Date object; the Julian day must stay a real number so every calendar
  // renders a year instead of "NaN".
  const now = new Date();
  const jd = run(`gregorian_to_jd(-2500000, ${now.getMonth()}, ${now.getDate()})`);
  assert.equal(Number.isFinite(jd), true, 'jd should be finite, got: ' + jd);
  const islamic = run(`htConvertGregorianYear('islamic', -2500000)`);
  assert.match(String(islamic), /^25773\d\d BC$/, 'islamic: ' + islamic);
  const hebrew = run(`htConvertGregorianYear('hebrew', -2500000)`);
  assert.doesNotMatch(String(hebrew), /NaN/);
  assert.match(String(hebrew), /^\d+ BC$/, 'hebrew: ' + hebrew);
  const gregory = run(`htConvertGregorianYear('gregory', -2500000)`);
  assert.equal(gregory, '2500000 BC');
  const julian = run(`htConvertGregorianYear('julian', -2500000)`);
  assert.doesNotMatch(String(julian), /NaN/);
  // Far-future years must work too.
  const future = run(`htConvertGregorianYear('islamic', 2500000)`);
  assert.doesNotMatch(String(future), /NaN/);
});

test('htConvertDate formats gregorian dates', () => {
  const { run } = createSandbox();
  const ct = new Date(2024, 0, 15, 0, 0, 0);
  ct.setFullYear(2024, 0, 15);
  const expected = new Intl.DateTimeFormat('en-US', { dateStyle: 'long', calendar: 'gregory' }).format(ct);
  assert.equal(run(`htConvertDate('gregory', 'en-US', undefined, undefined, [2024, 1, 15])`), expected);
});

test('htConvertDate always uses the full month name by default', () => {
  const { run } = createSandbox();
  const ct = new Date(2024, 0, 15, 0, 0, 0);
  ct.setFullYear(2024, 0, 15);
  const expected = new Intl.DateTimeFormat('en-US', { dateStyle: 'long', calendar: 'gregory' }).format(ct);
  assert.match(expected, /January/);
  assert.equal(run(`htConvertDate('gregory', 'en-US', undefined, undefined, [2024, 1, 15], 'long')`), expected);
  // Omitting the style now gives the same full month name.
  assert.equal(
    run(`htConvertDate('gregory', 'en-US', undefined, undefined, [2024, 1, 15])`),
    expected
  );
});

test('htConvertDate handles year zero and negative years', () => {
  const { run } = createSandbox();
  assert.equal(run(`htConvertDate('gregory', 'en-US', undefined, undefined, [0, 1, 1])`), 'January 1, 0');
  assert.equal(run(`htConvertDate('gregory', 'en-US', undefined, undefined, [-44, 3, 15])`), 'March 15, 45 BC');
});

test('htConvertDate renders islamic dates far outside the JS Date range', () => {
  const { run } = createSandbox();
  // -2500000 years is beyond the ~271,821 years a Date can hold; the pure
  // Intl path would give "Invalid time value"/"NaN".
  const result = run(`htConvertDate('islamic', 'en-US', undefined, undefined, [-2500000, 1, 15])`);
  assert.equal(String(result).includes('NaN'), false, 'no NaN in result: ' + result);
  assert.equal(String(result).includes('Invalid'), false, 'no Invalid in result: ' + result);
  // Year -2500000 converts to islamic year -2577368, month 2 (Safar).
  assert.match(String(result), /^\S+\.? 16, -2577368 AH$/);
  // The full-month style still gets the long month name.
  const longResult = run(`htConvertDate('islamic', 'en-US', undefined, undefined, [-2500000, 1, 15], 'long')`);
  assert.match(String(longResult), /Safar 16, -2577368 AH/);
});

test('htConvertDate renders chinese dates far outside the JS Date range', () => {
  const { run } = createSandbox();
  // The astronomical new-moon series is only fitted around the present.  For
  // -2500000 it used to return year 0 (and undefined stem/branch names);
  // the mean-motion fallback must keep a coherent Chinese date instead.
  const yearOnly = run(`htConvertGregorianYear('chinese', -2500000)`);
  assert.match(String(yearOnly), /^249730[23] BC$/, 'chinese year: ' + yearOnly);
  const result = run(`htConvertDate('chinese', 'en-US', undefined, undefined, [-2500000, 1, 15])`);
  assert.match(String(result), /^Ji-Mao \(Rabbit\) \(12th\), 1[3456], 2497303 BC$/);
  assert.equal(String(result).includes('undefined'), false, 'no undefined in result: ' + result);
  // Just outside the Date range the year must also stay numeric.
  assert.match(String(run(`htConvertGregorianYear('chinese', -272000)`)), /^26930[12] BC$/);
  // Normal dates keep using the astronomical converter.
  assert.match(String(run(`htConvertGregorianYear('chinese', 2000)`)), /^469[78]$/);
  assert.match(String(run(`htConvertDate('chinese', 'en-US', undefined, undefined, [2000, 6, 15])`)),
               /^Geng-Chen \(Dragon\) \(5th\), 1[234], 4698$/);
});

test('every calendar converts extreme years without NaN or year zero', () => {
  const { run } = createSandbox();
  const calendars = ['gregory', 'hebrew', 'hispanic', 'islamic', 'julian',
                    'mesoamerican', 'emesoamerican', 'persian', 'french',
                    'shaka', 'chinese', 'aymara', 'mapuche', 'inca',
                    'javanese', 'japanese'];
  for (const calendar of calendars) {
    for (const year of [-2500000, 2500000]) {
      const result = String(run(`htConvertGregorianYear(${JSON.stringify(calendar)}, ${year})`));
      assert.doesNotMatch(result, /NaN|undefined|Infinity/, `${calendar} ${year}: ${result}`);
      assert.notEqual(result, '0', `${calendar} ${year} returned zero`);
    }
  }
});

test('htConvertDate converts French Revolutionary and Hispanic dates', () => {
  const { run } = createSandbox();
  // Remote French years must not hang and must still get a coherent date.
  assert.match(String(run(`htConvertGregorianDate('french', 'en-US', -2500000, 1, 15)`)),
               /^Année 2501792 BC Mois Niv&ocirc;se Décade III Jour du Sextidi \(6\)$/);
  // Normal French dates keep the astronomical converter.
  assert.equal(run(`htConvertGregorianDate('french', 'en-US', 2000, 1, 15)`),
               'Année 208 Mois Niv&ocirc;se Décade III Jour du Quintidi (5)');
  // The Hispanic era is 38 years ahead of the Gregorian calendar, for every
  // input type (calendar date, unix epoch and Julian day).
  assert.equal(run(`htConvertGregorianDate('hispanic', 'en-US', 2000, 1, 15)`), 'January 15, 2038');
  assert.equal(run(`htConvertGregorianDate('hispanic', 'en-US', 1131, 1, 1)`), 'January 1, 1169');
  assert.equal(run(`htConvertJulianDate('hispanic', 'en-US', 2451544.5)`), 'January 1, 2038');
  assert.match(String(run(`htConvertUnixDate('hispanic', 'en-US', 947894400)`)), /2038/);
  assert.match(String(run(`htConvertGregorianDate('hispanic', 'en-US', -2500000, 1, 15)`)),
               /^January 15, 2499963 BC$/);
});

test('htConvertDate renders ancient hebrew, persian and gregorian dates', () => {
  const { run } = createSandbox();
  const hebrewResult = run(`htConvertDate('hebrew', 'en-US', undefined, undefined, [-2500000, 1, 15])`);
  assert.match(String(hebrewResult), /-2496211/);
  const persianResult = run(`htConvertDate('persian', 'en-US', undefined, undefined, [-2500000, 1, 15])`);
  assert.match(String(persianResult), /-2500625/);
  // Just past the Date range the gregorian fallback keeps the same format as
  // the in-range engine path ("January 15, 272001 BC").
  const gregorianResult = run(`htConvertDate('gregory', 'en-US', undefined, undefined, [-272000, 1, 15])`);
  assert.equal(String(gregorianResult), 'January 15, 272001 BC');
  const zeroResult = run(`htConvertDate('gregory', 'en-US', undefined, undefined, [-272000, 1, 1])`);
  assert.equal(String(zeroResult).includes('NaN'), false, 'no NaN in result: ' + zeroResult);
});

test('htFormatOutOfRangeCalendar keeps hebrew leap-month names', () => {
  const { run } = createSandbox();
  // Month 12 is "Adar" in non-leap years and "Adar I" in leap years, so the
  // reference year must match the target year's leap structure.
  const leapYear = run(`(function(){for(var y=-2499999;y>=-2500050;y--){if(hebrew_leap(y)) return y} return 0})()`);
  assert.notEqual(leapYear, 0);
  const leapJd = run(`hebrew_to_jd(${leapYear}, 12, 1)`);
  assert.match(String(run(`htFormatOutOfRangeCalendar('hebrew', 'en-US', ${leapJd}, 'medium')`)), /Adar I/);
  assert.equal(run(`hebrew_leap(5778)`), false);
  const nonLeapJd = run(`hebrew_to_jd(5778, 12, 1)`);
  assert.match(String(run(`new Intl.DateTimeFormat('en-US',{dateStyle:'medium',calendar:'hebrew'}).format((function(){var g=jd_to_gregorian(${nonLeapJd});var d=new Date(g[0],g[1]-1,g[2],0,0,0);d.setFullYear(g[0],g[1]-1,g[2]);return d})())`)), / Adar /);
});

test('htConvertDate converts unix epoch to gregorian', () => {
  const { run } = createSandbox();
  const ct = new Date(0);
  ct.setUTCSeconds(0);
  const expected = new Intl.DateTimeFormat('en-US', { dateStyle: 'long', calendar: 'gregory' }).format(ct);
  assert.equal(run(`htConvertDate('gregory', 'en-US', 0)`), expected);
});

test('htConvertDate converts julian epochs', () => {
  const { run } = createSandbox();
  assert.equal(run(`htConvertDate('julian', 'en-US', undefined, 2451545)`), '2451544.5 JD');
});

test('htConvertDate returns a mesoamerican long count with Haab and Tzolkin', () => {
  const { run } = createSandbox();
  const result = run(`htConvertDate('mesoamerican', 'en-US', undefined, undefined, [2024, 1, 15])`);
  assert.match(result, /^\d+\.\d+\.\d+\.\d+\.\d+\.\d+\.\d+\.\d+ \( Haab: \d+ \w+, Tzolkin: \d+ \w+ \)$/);
});

test('htConvertDate converts inca and shaka dates', () => {
  const { run } = createSandbox();
  assert.equal(run(`htConvertDate('inca', 'en-US', undefined, undefined, [2024, 1, 15])`), '26 Capac Raymi, 586');
  assert.equal(run(`htConvertDate('shaka', 'en-US', undefined, undefined, [2024, 1, 15])`), '25.Pausa.1945');
});

test('htConvertDate returns empty string when required parameters are missing', () => {
  const { run } = createSandbox();
  assert.equal(run(`htConvertDate(undefined, 'en-US')`), '');
  assert.equal(run(`htConvertDate('gregory', undefined)`), '');
});

test('date wrapper functions delegate to htConvertDate', () => {
  const { run } = createSandbox();
  assert.equal(
    run(`htConvertGregorianDate('gregory', 'en-US', 2024, 1, 15)`),
    run(`htConvertDate('gregory', 'en-US', undefined, undefined, [2024, 1, 15])`)
  );
  assert.equal(
    run(`htConvertUnixDate('gregory', 'en-US', 0)`),
    run(`htConvertDate('gregory', 'en-US', 0)`)
  );
  assert.equal(
    run(`htConvertJulianDate('julian', 'en-US', 2451545)`),
    run(`htConvertDate('julian', 'en-US', undefined, 2451545)`)
  );
});

test('htResetAnswers ignores non-array vectors', () => {
  const { run, calls } = createSandbox();
  calls.length = 0;
  run(`htResetAnswers('x')`);
  run(`htResetAnswers(null)`);
  run(`htResetAnswers(42)`);
  assert.equal(calls.length, 0);
});

test('htResetAnswers clears answers, checkboxes and explanations', () => {
  const { run, calls } = createSandbox();
  calls.length = 0;
  run(`htResetAnswers([0, 0])`);

  const selectors = calls.filter(([type]) => type === '$').map(([, sel]) => sel);
  for (const expected of [
    '#answer0', '#answer1',
    'input[name="exercise0"]', 'input[name="exercise1"]',
    '#explanation0', '#explanation1'
  ]) {
    assert.ok(selectors.includes(expected), `expected $(${JSON.stringify(expected)}) to be used`);
  }

  assert.ok(calls.some(([type, value]) => type === 'text' && value === ''));
  assert.ok(calls.some(([type, key, value]) => type === 'prop' && key === 'checked' && value === false));
  assert.equal(calls.filter(([type]) => type === 'css').length, 2);
});

test('htFillWebPage joins array reviewers and substitutes CodeRabbit', () => {
  const { run } = createSandbox();
  run(`
    captured = [];
    htFillClassContentV2 = function (table, last_update, page_authors, page_reviewers, index) {
      captured.push(page_reviewers);
    };
  `);

  function reviewersOf(reviewers) {
    run(`captured.length = 0; htFillWebPage('p', { title: 'T', last_update: 1787192329, authors: null, reviewers: ${JSON.stringify(reviewers)}, type: 'class', version: 2, index: 0 });`);
    return run(`captured[0]`);
  }

  assert.equal(reviewersOf(['CodeRabbit']), CODE_RABBIT_LINK);
  assert.equal(reviewersOf(['Alice', 'Bob']), 'Alice, Bob');
  assert.equal(reviewersOf(['Alice', 'CodeRabbit']), 'Alice, ' + CODE_RABBIT_LINK);
  assert.equal(reviewersOf(['CodeRabbit', 'CodeRabbit']), CODE_RABBIT_LINK + ', ' + CODE_RABBIT_LINK);
  assert.equal(reviewersOf('CodeRabbit'), CODE_RABBIT_LINK);
  assert.equal(reviewersOf('CodeRabbit and Team'), CODE_RABBIT_LINK + ' and Team');
  assert.equal(reviewersOf('Alice, CodeRabbit'), 'Alice, ' + CODE_RABBIT_LINK);
  assert.equal(reviewersOf('CodeRabbit, CodeRabbit and Team'), CODE_RABBIT_LINK + ', ' + CODE_RABBIT_LINK + ' and Team');
  assert.equal(reviewersOf(null), 'Reviewers of History Tracers');
  assert.equal(reviewersOf([]), 'Reviewers of History Tracers');
  assert.equal(reviewersOf(['']), 'Reviewers of History Tracers');
  assert.equal(reviewersOf(['   ']), 'Reviewers of History Tracers');
  assert.equal(reviewersOf('   '), 'Reviewers of History Tracers');
  assert.equal(reviewersOf(['Alice', '']), 'Alice');
  assert.equal(reviewersOf(['', 'CodeRabbit', '']), CODE_RABBIT_LINK);
});

test('htFillWebPage joins array reviewers and substitutes Qodo', () => {
  const { run } = createSandbox();
  run(`
    captured = [];
    htFillClassContentV2 = function (table, last_update, page_authors, page_reviewers, index) {
      captured.push(page_reviewers);
    };
  `);

  function reviewersOf(reviewers) {
    run(`captured.length = 0; htFillWebPage('p', { title: 'T', last_update: 1787192329, authors: null, reviewers: ${JSON.stringify(reviewers)}, type: 'class', version: 2, index: 0 });`);
    return run(`captured[0]`);
  }

  assert.equal(reviewersOf(['Qodo']), QODO_LINK);
  assert.equal(reviewersOf(['Alice', 'Qodo']), 'Alice, ' + QODO_LINK);
  assert.equal(reviewersOf('Qodo'), QODO_LINK);
  assert.equal(reviewersOf('Qodo and Team'), QODO_LINK + ' and Team');
  assert.equal(reviewersOf(['Alice', 'CodeRabbit', 'Qodo']), 'Alice, ' + CODE_RABBIT_LINK + ', ' + QODO_LINK);
});

const TREE_FAMILIES = `[{ people: [
  { id: 'a', fullname: 'A', is_real: true, marriages: [{ id: 'w', name: 'Wife', type: 'theory' }],
    children: [{ id: 'b', name: 'b', marriage_id: 'w', type: 'theory' }, { id: 'leaf', name: 'Leaf', type: 'hypothesis' }] },
  { id: 'b', fullname: 'B', is_real: true,
    parents: [{ father_id: 'a', father_name: 'A', mother_id: 'w', mother_name: 'Wife', type: 'hypothesis' }],
    children: [{ id: 'c', name: 'c', type: 'theory' }] },
  { id: 'c', fullname: 'C', is_real: false,
    parents: [{ father_id: 'c', father_name: 'C', mother_id: 'b', mother_name: 'B', type: 'theory' }] }
] }]`;

test('htBuildFamilyTree merges both sides of the relationships and the hypothetical type wins', () => {
  const { run } = createSandbox();
  run(`var t = htBuildFamilyTree(${TREE_FAMILIES})`);
  assert.equal(run(`JSON.stringify([...t.children.get('a')])`), '[["b",false],["leaf",false]]');
  assert.equal(run(`JSON.stringify([...t.parents.get('b')])`), '[["a",false],["w",false]]');
  assert.equal(run(`t.people.get('b').name`), 'B');
  // People without an entry are real only when a proved relationship says so.
  assert.equal(run(`t.people.get('w').real`), true);
  assert.equal(run(`t.people.get('leaf').real`), false);
  assert.equal(run(`t.people.get('c').real`), false);
});

test('htFamilyTreeBranch follows both directions and stops on loops', () => {
  const { run } = createSandbox();
  run(`var t = htBuildFamilyTree(${TREE_FAMILIES})`);
  // "c" is listed as their own father in the data.
  assert.equal(run(`JSON.stringify(htFamilyTreeBranch(t, 'c', 'parents').map(n => n.id))`), '["b"]');
  assert.equal(run(`htFamilyTreeBranch(t, 'c', 'parents')[0].branches.length`), 2);
  assert.equal(run(`htFamilyTreeBranch(t, 'a', 'children').find(n => n.id === 'b').branches[0].id`), 'c');
  run(`t.children.set('c', new Map([['a', true]]))`);
  assert.equal(run(`htFamilyTreeBranch(t, 'a', 'children').find(n => n.id === 'b').branches[0].branches.length`), 0);
});

test('htFamilyTreeDepth respects the available columns and rows', () => {
  const { run } = createSandbox();
  run(`var b = htFamilyTreeBranch(htBuildFamilyTree(${TREE_FAMILIES}), 'c', 'parents')`);
  assert.equal(run(`htFamilyTreeDepth(b, 1, 10)`), 1);
  assert.equal(run(`htFamilyTreeDepth(b, 4, 10)`), 4);
  assert.equal(run(`htFamilyTreeDepth(b, 4, 1)`), 1);
  assert.equal(run(`htFamilyTreeDepth([], 3, 10)`), 3);
});

test('htFamilyTreeSpouses lists the spouses and children know their other parent', () => {
  const { run } = createSandbox();
  run(`var t = htBuildFamilyTree(${TREE_FAMILIES})`);
  assert.equal(run(`JSON.stringify(htFamilyTreeSpouses(t, 'a'))`), '[{"id":"w","name":"Wife","real":true,"haplogroups":[],"realRelation":true}]');
  // The marriage is only listed by the husband, but the wife has it as well.
  assert.equal(run(`htFamilyTreeSpouses(t, 'w')[0].id`), 'a');
  // Children without a known mother come first and start from the person.
  assert.equal(run(`JSON.stringify(htFamilyTreeBranch(t, 'a', 'children').map(n => [n.id, n.otherParent]))`), '[["leaf",null],["b","w"]]');
  assert.equal(run(`htFamilyTreeSpouses(t, 'c').length`), 0);
});

test('htBuildFamilyTree shows parents of a child together without a marriage entry', () => {
  const { run } = createSandbox();
  run(`var t = htBuildFamilyTree([{ people: [{ id: 'k', fullname: 'K', is_real: true,
    parents: [{ father_id: 'f', father_name: 'F', mother_id: 'm', mother_name: 'M', type: 'theory' }] }] }])`);
  assert.equal(run(`JSON.stringify(htFamilyTreeSpouses(t, 'f').map(n => [n.id, n.realRelation]))`), '[["m",true]]');
  assert.equal(run(`t.otherParent.get('m|k')`), 'f');
});

test('the family tree carries the haplogroups of the people who have them', () => {
  const { run } = createSandbox();
  run(`var t = htBuildFamilyTree([{ people: [
    { id: 'm', fullname: 'M', is_real: true, haplogroup: [{ type: 'Y', haplogroup: 'E1b1a' }, { type: 'mtDNA', haplogroup: 'L0a' }],
      children: [{ id: 'k', name: 'K', type: 'theory' }] },
    { id: 'k', fullname: 'K', is_real: true, haplogroup: null }] }])`);
  assert.equal(run(`htFamilyTreeBranch(t, 'k', 'parents')[0].haplogroups.map(h => h.type + ':' + h.haplogroup).join()`), 'Y:E1b1a,mtDNA:L0a');
  assert.equal(run(`htFamilyTreeBranch(t, 'm', 'children')[0].haplogroups.length`), 0);
});

test('the family tree follows the links to other files, in both directions, only once', async () => {
  const { sandbox, run } = createSandbox();
  const files = {
    f1: [{ people: [{ id: 'h', fullname: 'Helena', is_real: true, haplogroup: [{ type: 'mtDNA', haplogroup: 'A2' }],
      marriages: [{ id: 'p', name: 'Pedro', type: 'theory', family_id: 'F2', external_family_file: true }] }] }],
    f2: [{ people: [{ id: 'p', fullname: 'Pedro', is_real: true,
      marriages: [{ id: 'h', name: 'Helena', type: 'theory', family_id: 'F1', external_family_file: true }],
      children: [{ id: 'b', name: 'Braz', marriage_id: 'h', type: 'theory', family_id: 'BLOCK', external_family_file: false }] }] }]
  };
  const ids = { F1: '11111111-1111-1111-1111-111111111111', F2: '22222222-2222-2222-2222-222222222222', BLOCK: '33333333-3333-3333-3333-333333333333' };
  const json = (name) => JSON.parse(JSON.stringify(files[name]).replace(/F1|F2|BLOCK/g, (m) => ids[m]));
  const requested = [];
  run(`htLoadPageMountURL = (id) => id`);
  sandbox.$.ajax = (options) => { requested.push(options.url); return Promise.resolve({ families: json('f2') }); };
  sandbox.f1 = json('f1');
  const result = await run(`htLoadFamilyTreeFiles(f1, ['${ids.F1}'])`);
  assert.deepEqual(requested, [ids.F2]);
  assert.equal(result.complete, true);
  sandbox.merged = result.families;
  run(`var t = htBuildFamilyTree(merged)`);
  assert.equal(run(`htFamilyTreeBranch(t, 'h', 'children')[0].id`), 'b');
  assert.equal(run(`t.people.get('h').haplogroups[0].haplogroup`), 'A2');

  // A file that cannot be loaded keeps the people of the current file.
  sandbox.$.ajax = () => Promise.reject(new Error('404'));
  const failed = await run(`htLoadFamilyTreeFiles(f1, ['${ids.F1}'])`);
  assert.equal(failed.complete, false);
  assert.equal(failed.families.length, 1);
});

test('the details of the tree tell what the person inherited from each parent', () => {
  const { run } = createSandbox();
  run(`keywords[163] = 'mt'; keywords[165] = 'Y chromosome'; keywords[167] = 'half';`);
  run(`var t = htBuildFamilyTree([{ people: [
    { id: 'c', fullname: 'C', is_real: true, sex: 'masculino', haplogroup: [{ type: 'mtDNA', haplogroup: 'A2' }, { type: 'Y', haplogroup: 'R1b' }],
      parents: [{ type: 'theory', father_id: 'f', father_name: 'F', mother_id: 'm', mother_name: 'M' }],
      children: [{ id: 'k', name: 'K', type: 'theory' }] },
    { id: 'd', fullname: 'D', is_real: true, sex: 'female' }] }, { treeFile: 'other', people: [{ id: 'k', fullname: 'K', sex: 'female', surname: 'Leme' }] }])`);
  const dna = (id) => run(`htMountInheritedDNA(t.people.get('${id}'))`);
  assert.match(dna('c'), /mt \(A2\).*Y chromosome \(R1b\).*half/);
  assert.match(dna('f'), /Y chromosome \(R1b\)</);
  assert.match(dna('m'), /mt \(A2\)</);
  for (const id of ['m', 'd', 'k']) {
    assert.match(dna(id), /mt.*half/);
    assert.doesNotMatch(dna(id), /Y chromosome/);
  }
  // Without an own entry, the person is in the entry of a relative.
  assert.equal(run(`t.people.get('f').place.personID`), 'c');
  assert.equal(run(`t.people.get('f').details`), null);
  // The own entry of the other file is better than a mention in this one.
  assert.equal(run(`t.people.get('k').place.file + t.people.get('k').place.personID + t.people.get('k').details.surname`), 'otherkLeme');
});

test('the boxes of the tree have the known dates of real people', () => {
  const { run } = createSandbox();
  run(`keywords[91] = 'or'; htMountSpecificDate = (date) => date.year;
    var event = (...years) => years.map((year) => ({ date: [{ type: 'gregory', year: year, month: '-1', day: '-1' }] }));
    var t = htBuildFamilyTree([{ people: [
      { id: 'a', fullname: 'A', is_real: true, birth: event('1500'), baptism: [{ date: [] }], death: event('1560', '1561', '1560') },
      { id: 'h', fullname: 'H', is_real: false, birth: event('1500') },
      { id: 'n', fullname: 'N', is_real: true, children: [{ id: 'k', name: 'K', type: 'theory' }] }] }])`);
  const dates = (id) => run(`htFamilyTreeDates(t.people.get('${id}')).map((e) => e.label + e.text).join('; ')`);
  assert.equal(dates('a'), 'kw921500; kw941560 or 1561');
  for (const id of ['h', 'n', 'k']) {
    assert.equal(dates(id), '');
  }
});

test('the tree knows the date of a marriage from any of the spouses', () => {
  const { run } = createSandbox();
  run(`htMountSpecificDate = (date) => date.year;
    var t = htBuildFamilyTree([{ people: [
      { id: 'h', fullname: 'H', is_real: true, marriages: [{ id: 'w', name: 'W', type: 'theory', date_time: { date: null, sources: null } }, { id: 'x', name: 'X', type: 'theory' }] },
      { id: 'w', fullname: 'W', is_real: true, marriages: [{ id: 'h', name: 'H', type: 'theory', date_time: { date: [{ type: 'gregory', year: '922' }] } }] }] }])`);
  assert.equal(run(`[...t.marriages.keys()].join()`), 'h|w');
  assert.equal(run(`htFamilyTreeDateText(t.marriages.get('h|w'))`), '922');
  assert.equal(run(`htFamilyTreeDateText(t.marriages.get('h|x'))`), '');
});

test('the options of the tree are stored in the browser and in the viewer', async () => {
  const { run } = createSandbox();
  // Each call of open() is a new tree; store is the browser, saved is the viewer.
  run(`var store = {}, saved = {}, posts = [], changes = 0, token = '';
    htPrefsRead = (key) => store[key] || ''; htPrefsWrite = (key, value) => { store[key] = value; };
    htViewerToken = () => token;
    window.fetch = (url, request) => { if (request.method === 'POST') { posts.push(request.body); }
      return Promise.resolve({ json: () => Promise.resolve(saved) }); };
    var open = (selected) => {
      var box = { addEventListener: (name, run) => { box.click = () => { box.checked = !box.checked; run(); }; } };
      htEnableFamilyTreeOption({ isConnected: true, querySelector: () => box, classList: { toggle: () => {} } },
        { id: 'o' + selected, pref: 'p' + selected, viewer: 'v' + selected, value: selected ? 'yes' : 'no', onChange: () => { changes++; } });
      return box;
    };`);
  const wait = () => new Promise((resolve) => setTimeout(resolve, 5));
  assert.equal(run(`open(true).checked + ' ' + open(false).checked`), 'true false');
  run(`open(false).click()`);
  assert.equal(run(`open(false).checked + ' ' + store.pfalse + ' ' + changes + ' ' + posts.length`), 'true yes 1 0');
  // A new run of the viewer: the browser is empty, the options are not.
  run(`store = {}; changes = 0; token = 'T'; htFamilyTreeOptionsLoaded.clear(); saved = { vtrue: 'no', vfalse: 'yes' }; var a = open(true), b = open(false);`);
  await wait();
  assert.equal(run(`a.checked + ' ' + b.checked + ' ' + changes`), 'false true 2');
  run(`b.click()`);
  assert.equal(run(`posts.join() + ' ' + store.pfalse`), 'vfalse=no no');
  // A choice made while the options are loading wins.
  run(`store = {}; htFamilyTreeOptionsLoaded.clear(); saved = { vfalse: 'no' }; b = open(false); b.click();`);
  await wait();
  assert.equal(run(`b.checked + ' ' + store.pfalse`), 'true yes');
  // A select has its own values, and an unknown one is ignored.
  assert.equal(run(`['men', 'banana', ''].map((value) => { store.s = value; var field = { addEventListener: () => {} };
    htEnableFamilyTreeOption({ querySelector: () => field }, { id: 's', pref: 's', viewer: 's', values: ['lineage', 'men'], value: 'lineage' });
    return field.value; }).join()`), 'men,lineage,lineage');
});

test('women or men are on the top of the couples when the reader selects it', () => {
  const { run } = createSandbox();
  run(`var t = htBuildFamilyTree([{ people: [
    { id: 'c', fullname: 'C', is_real: true, parents: [{ father_id: 'f', father_name: 'F', mother_id: 'm', mother_name: 'M', type: 'theory' },
      { father_id: 'g', father_name: 'G', mother_id: 'n', mother_name: 'N', type: 'hypothesis' }, { father_id: 'f', father_name: 'F', mother_id: 'o', mother_name: 'O', type: 'hypothesis' }] }] }])`);
  const parents = (order, ids) => run(`htFamilyTreeParentsOrder(t, '${ids}'.split(''), '${order}').join('')`);
  assert.equal(parents('lineage', 'fmgno'), 'fmgno');
  assert.equal(parents('men', 'fmgno'), 'fmgno');
  assert.equal(parents('men', 'mofng'), 'fmogn');
  assert.equal(parents('women', 'fmgno'), 'mofng');
  // The child has no known sex, and never goes above a woman.
  const isOnTop = (order, person, spouse) => run(`htFamilyTreeIsOnTop('${order}', t.people.get('${person}'), t.people.get('${spouse}'))`);
  assert.deepEqual([isOnTop('women', 'm', 'c'), isOnTop('women', 'c', 'm'), isOnTop('women', 'c', 'f'), isOnTop('lineage', 'm', 'f')], [true, false, false, false]);
});

test('the symbols of the tree follow the maternal and paternal lines', () => {
  const { run } = createSandbox();
  run(`var t = htBuildFamilyTree([{ people: [
    { id: 'f', fullname: 'F', is_real: true, sex: 'male', marriages: [{ id: 'm', name: 'M', type: 'theory' }, { id: 'w', name: 'W', type: 'theory' }], children: [
      { id: 's', name: 'S', type: 'theory', marriage_id: 'm' }, { id: 'd', name: 'D', type: 'hypothesis', marriage_id: 'm' },
      { id: 'o', name: 'O', type: 'theory', marriage_id: 'w' }, { id: 'x', name: 'X', type: 'theory', marriage_id: 'w' }] },
    { id: 's', fullname: 'S', is_real: true, sex: 'male', marriages: [{ id: 'e', name: 'E', type: 'theory' }], children: [{ id: 'g', name: 'G', type: 'theory', marriage_id: 'e' }] },
    { id: 'd', fullname: 'D', is_real: true, sex: 'female' },
    { id: 'o', fullname: 'O', is_real: true, sex: 'male', parents: [{ father_id: 'z', father_name: 'Z', type: 'hypothesis' }] },
    { id: 'g', fullname: 'G', is_real: true, sex: 'male' },
    { id: 'h', fullname: 'H', is_real: false, sex: 'male', children: [{ id: 'k', name: 'K', type: 'theory' }] },
    { id: 'k', fullname: 'K', is_real: true, sex: 'male' }] }]); var painted = htSetFamilyTreeColors(t, [...t.people.keys()]);`);
  const marks = (id) => run(`htFamilyTreeMarkColors(t, '${id}')`);
  // Y chromosome: father, sons and grandson. A proved father is preferred.
  for (const id of ['s', 'o', 'g']) {
    assert.equal(marks(id).Y, marks('f').Y);
  }
  // Mitochondrial DNA: the mother and her children, but not the grandchildren.
  assert.equal(marks('s').mtDNA, marks('m').mtDNA);
  assert.notEqual(marks('d').mtDNA, marks('m').mtDNA); // hypothetical relationship
  assert.equal(marks('g').mtDNA, marks('e').mtDNA);
  assert.equal(marks('o').mtDNA, marks('w').mtDNA);
  assert.equal(new Set(['f', 'm', 'w', 'e'].map((id) => marks(id).mtDNA)).size, 4);
  assert.equal(marks('d').Y, undefined);            // women have no Y chromosome
  assert.equal(marks('x').Y, undefined);            // unknown sex
  assert.equal(marks('h'), null);                     // hypothetical person
  assert.notEqual(marks('k').Y, marks('f').Y);
  // Different lines never look the same, and the next screen keeps the colors.
  const colors = run(`JSON.stringify([...t.colors.values()])`);
  assert.ok(run(`[...t.colors.values()].every((c, i, all) => htColorDistance(c, all.filter((o, k) => k !== i)) >= 0.15)`));
  run(`htSetFamilyTreeColors(t, ['g', 's', 'f'])`);
  assert.equal(run(`JSON.stringify([...t.colors.values()])`), colors);
  // Two lines that look the same get different colors when they meet on a screen.
  run(`t.colors.set(t.people.get('k').lines.Y, '#257de0'); t.colors.set(t.people.get('f').lines.Y, '#2a80e2'); htSetFamilyTreeColors(t, ['f', 'k'])`);
  assert.ok(run(`htColorDistance(htFamilyTreeMarkColors(t, 'f').Y, [htFamilyTreeMarkColors(t, 'k').Y])`) >= 0.15);

  // The same haplogroup has the same color; different ones never have.
  run(`t = htBuildFamilyTree([{ people: ['A2', 'A2', 'B2'].map((name, i) => (
    { id: 'p' + i, fullname: 'P', is_real: true, sex: 'female', haplogroup: [{ type: 'mtDNA', haplogroup: name }] })) }]);
    htSetFamilyTreeColors(t, ['p0', 'p1', 'p2']);`);
  assert.equal(marks('p0').mtDNA, marks('p1').mtDNA);
  assert.notEqual(marks('p0').mtDNA, marks('p2').mtDNA);
});

test('in-laws have different colors also when the tree has more lines than colors', () => {
  const { run } = createSandbox();
  // Thirty couples: each son marries a woman from another family.
  run(`var people = []; for (var i = 0; i < 30; i++) {
      people.push({ id: 'f' + i, fullname: 'F', is_real: true, sex: 'male', marriages: [{ id: 'm' + i, name: 'M', type: 'theory' }],
        children: [{ id: 'f' + (i + 1), name: 'S', type: 'theory', marriage_id: 'm' + i }] }); }
    var t = htBuildFamilyTree([{ people: people }]); htSetFamilyTreeColors(t, [...t.people.keys()]);`);
  assert.ok(run(`t.colors.size`) >= 31);
  for (let i = 0; i < 29; i++) {
    const distance = run(`htColorDistance(htFamilyTreeMarkColors(t, 'm${i}').mtDNA, [htFamilyTreeMarkColors(t, 'm${i + 1}').mtDNA])`);
    assert.ok(distance >= 0.15, `m${i} and her daughter-in-law: ${distance}`);
  }
  // Two sisters who married a father and his son are relatives: one color.
  run(`t = htBuildFamilyTree([{ people: [
    { id: 'g', fullname: 'G', is_real: true, sex: 'female', children: [{ id: 'a', name: 'A', type: 'theory', sex: 'female' }, { id: 'b', name: 'B', type: 'theory', sex: 'female' }] },
    { id: 'f', fullname: 'F', is_real: true, sex: 'male', marriages: [{ id: 'a', name: 'A', type: 'theory' }], children: [{ id: 's', name: 'S', type: 'theory', marriage_id: 'a' }] },
    { id: 's', fullname: 'S', is_real: true, sex: 'male', marriages: [{ id: 'b', name: 'B', type: 'theory' }] }] }]); htSetFamilyTreeColors(t, [...t.people.keys()]);`);
  assert.equal(run(`htFamilyTreeMarkColors(t, 'a').mtDNA`), run(`htFamilyTreeMarkColors(t, 'b').mtDNA`));
});

test('children without an entry use the sex of the list, and adoptions do not pass DNA', () => {
  const { run } = createSandbox();
  run(`var t = htBuildFamilyTree([{ people: [
    { id: 'f', fullname: 'F', is_real: true, sex: 'male', haplogroup: [{ type: 'Y', haplogroup: 'Q1b' }],
      marriages: [{ id: 'm', name: 'M', type: 'theory' }], children: [
      { id: 's', name: 'S', type: 'theory', marriage_id: 'm', sex: 'masculino' },
      { id: 'd', name: 'D', type: 'theory', marriage_id: 'm', sex: 'female' },
      { id: 'a', name: 'A', type: 'theory', marriage_id: 'm', sex: 'male', adopted_child: true }] }] }]); htSetFamilyTreeColors(t, [...t.people.keys()])`);
  const marks = (id) => run(`htFamilyTreeMarkColors(t, '${id}')`);
  assert.equal(marks('s').Y, marks('f').Y);
  assert.equal(marks('s').mtDNA, marks('m').mtDNA);
  assert.equal(marks('d').Y, undefined);
  assert.equal(marks('d').mtDNA, marks('m').mtDNA);
  assert.notEqual(marks('a').Y, marks('f').Y);
  assert.notEqual(marks('a').mtDNA, marks('m').mtDNA);
  assert.equal(run(`t.people.get('s').haplogroups[0].haplogroup + t.people.get('a').haplogroups.length`), 'Q1b0');
  // A spouse without children and without an own entry has only one color.
  run(`t = htBuildFamilyTree([{ people: [{ id: 'f', fullname: 'F', is_real: true, sex: 'male', marriages: [{ id: 'w', name: 'W', type: 'theory' }] }] }]);
    htSetFamilyTreeColors(t, [...t.people.keys()])`);
  assert.equal(marks('w').Y, undefined);
  assert.notEqual(marks('w').mtDNA, marks('f').mtDNA);
});

test('haplogroups are deduced along the proved maternal and paternal lines', () => {
  const { run } = createSandbox();
  const tree = (children, extra) => run(`var t = htBuildFamilyTree([{ people: [
    { id: 'f', fullname: 'F', is_real: true, sex: 'male', haplogroup: [{ type: 'Y', haplogroup: 'Q1b' }, { type: 'mtDNA', haplogroup: 'B2' }],
      children: ${children} }].concat(${extra || '[]'}) }])`);
  const list = (id) => run(`t.people.get('${id}').haplogroups.map((h) => h.type + h.haplogroup + (h.deducedFrom ? '<' + h.deducedFrom : '')).join()`);
  const kids = `[{ id: 's', name: 'S', type: 'theory', marriage_id: 'm' }, { id: 'd', name: 'D', type: 'theory', marriage_id: 'm' },
    { id: 'x', name: 'X', type: 'theory', marriage_id: 'm' }, { id: 'h', name: 'H', type: 'hypothesis', marriage_id: 'm' }]`;
  const mother = `{ father_id: 'f', father_name: 'F', mother_id: 'm', mother_name: 'M', type: 'theory' }`;
  const people = (haplogroup) => `[{ id: 's', fullname: 'S', is_real: true, sex: 'masculino', parents: [${mother}], haplogroup: [{ type: 'mtDNA', haplogroup: 'C1b' }],
      children: [{ id: 'g', name: 'G', type: 'theory' }] },
    { id: 'd', fullname: 'D', is_real: true, sex: 'femenino', haplogroup: ${haplogroup}, children: [{ id: 'n', name: 'N', type: 'theory' }] }]`;

  tree(kids, people('[]'));
  assert.equal(list('m'), 'mtDNAC1b<S');        // from the son to the mother
  assert.equal(list('d'), 'mtDNAC1b<S');        // to the sister, without the Y chromosome
  assert.equal(list('n'), 'mtDNAC1b<S');        // to the children of the sister
  assert.equal(list('x'), 'mtDNAC1b<S');        // unknown sex: no Y chromosome
  assert.equal(list('s'), 'mtDNAC1b,YQ1b<F');   // the son has the Y chromosome of the father
  assert.equal(list('f'), 'YQ1b,mtDNAB2');      // nothing passes between husband and wife
  assert.equal(list('g'), '');                  // the mtDNA of a man is not inherited
  assert.equal(list('h'), '');                  // hypothetical relationship

  // Documented haplogroups that contradict each other: nothing is deduced.
  tree(kids, people(`[{ type: 'mtDNA', haplogroup: 'A2' }]`));
  assert.equal(list('m') + list('x') + list('n'), '');
  assert.equal(list('d'), 'mtDNAA2');
});

test('htLinkPrefs adds the language and calendar only when a new page would open with others', () => {
  const { sandbox, run } = createSandbox();
  const values = { '#site_language': 'pt-BR', '#site_calendar': 'hebrew' };
  const stored = {};
  sandbox.$ = (selector) => ({ val: () => values[selector] });
  sandbox.document.querySelector = () => ({});
  sandbox.localStorage = { getItem: (key) => stored[key] || null, setItem() {} };

  // Nothing stored: the new page would open in English and Gregorian.
  assert.equal(run('htLinkPrefs()'), '&lang=pt-BR&cal=hebrew');

  // The stored choice is restored by the new page.
  stored.ht_lang = 'pt-BR';
  stored.ht_calendar = 'hebrew';
  assert.equal(run('htLinkPrefs()'), '');

  // Another tab stored a different choice.
  stored.ht_lang = 'es-ES';
  assert.equal(run('htLinkPrefs()'), '&lang=pt-BR');

  // Defaults without storage, as search engines see the page.
  delete sandbox.localStorage;
  values['#site_language'] = 'en-US';
  values['#site_calendar'] = 'gregory';
  assert.equal(run('htLinkPrefs()'), '');
});
