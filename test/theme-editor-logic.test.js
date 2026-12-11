'use strict';
// The theme editor (#172): reading and writing a theme file, and the values
// its controls show, from the same file the editor page loads. Not in multichat.
const test = require('node:test');
const assert = require('node:assert/strict');
const E = require('../public/theme-editor-logic');

const vars = o => new Map(Object.entries(o));

test('a file without the block gets one at the end', () => {
  const hand = ':root {\n  --size: 20px;\n}\n.msg { line-height: 1.4; }\n';
  const p = E.split(hand);
  assert.equal(p.had, false);
  assert.equal(p.before, hand);
  const out = E.join(p, vars({ '--size': '22px', '--text': '#fff' }));
  assert.ok(out.startsWith(hand.trimEnd() + '\n\n' + E.START));
  assert.ok(out.endsWith(E.END + '\n'));
  assert.match(out, /:root \{\n {2}--size: 22px;\n {2}--text: #fff;\n\}/);
  // hand-written rules are untouched, and the block comes after them so it wins
  assert.ok(out.indexOf('.msg { line-height: 1.4; }') < out.indexOf(E.START));
});

test('an empty file is just the block', () => {
  const out = E.join(E.split(''), vars({ '--size': '22px' }));
  assert.ok(out.startsWith(E.START));
  assert.equal(E.join(E.split(''), new Map()), '');
});

test('reading the block back and rewriting it keeps the rest byte for byte', () => {
  const head = '/* my brand */\n:root { --radius: 0; }\n\n';
  const tail = '\n.vbar { display: none; }\n';
  const file = head + E.block(vars({ '--size': '22px', '--bg-opacity': '0.5' })) + tail;
  const p = E.split(file);
  assert.equal(p.had, true);
  assert.equal(p.before, head);
  assert.equal(p.after, tail);
  assert.deepEqual([...p.vars], [['--size', '22px'], ['--bg-opacity', '0.5']]);
  assert.equal(E.join(p, p.vars), file);
  p.vars.set('--size', '30px');
  assert.equal(E.join(p, p.vars), file.replace('22px', '30px'));
});

test('a block emptied out goes away and leaves the rest', () => {
  const file = '.a{}\n\n' + E.block(vars({ '--size': '1px' })) + '\n.b{}\n';
  assert.equal(E.join(E.split(file), new Map()), '.a{}\n.b{}\n');
});

test('values with url() and commas survive', () => {
  const file = E.block(vars({ '--font': '"My Font", system-ui, sans-serif', '--bg': 'rgba(1, 2, 3, var(--bg-opacity))' }));
  assert.deepEqual([...E.split(file).vars.values()], ['"My Font", system-ui, sans-serif', 'rgba(1, 2, 3, var(--bg-opacity))']);
});

test('safe keeps declarations from escaping the block', () => {
  for (const ok of ['#fff', '17px', '"Inter", sans-serif', 'rgba(1, 2, 3, 0.5)']) assert.ok(E.safe(ok), ok);
  for (const bad of ['', '  ', 'red; } body { x', 'red }', '</style>', 'a /* b', null]) assert.ok(!E.safe(bad), String(bad));
});

test('colours read the way pages give them back', () => {
  assert.deepEqual(E.parseColor('#FFF'), { hex: '#ffffff', a: 1 });
  assert.deepEqual(E.parseColor(' #9147ff66'), { hex: '#9147ff', a: 0.4 });
  assert.deepEqual(E.parseColor('#abcd'), { hex: '#aabbcc', a: 0.87 });
  assert.deepEqual(E.parseColor('rgba(10, 10, 14, 0.62)'), { hex: '#0a0a0e', a: 0.62 });
  assert.deepEqual(E.parseColor('rgb(255 0 0 / 50%)'), { hex: '#ff0000', a: 0.5 });
  assert.deepEqual(E.parseColor('transparent'), { hex: '#000000', a: 0 });
  assert.equal(E.parseColor('hsl(0 50% 50%)'), null);
  assert.equal(E.parseColor('rebeccapurple'), null);
  assert.equal(E.formatColor('#FFB454', 1), '#ffb454');
  assert.equal(E.formatColor('#0a0a0e', 0.555), 'rgba(10, 10, 14, 0.56)');
});

test('the bubble keeps its opacity in --bg-opacity, so ?bg= still works', () => {
  assert.deepEqual(E.bubble('#102030', 0.8), [['--bg', 'rgba(16, 32, 48, var(--bg-opacity))'], ['--bg-opacity', '0.8']]);
});

test('lengths and fonts', () => {
  assert.equal(E.parseLength(' 17px', 'px'), 17);
  assert.equal(E.parseLength('1.55em', 'em'), 1.55);
  assert.equal(E.parseLength('380ms', 'ms'), 380);
  assert.equal(E.parseLength('7px 12px', 'px'), null);
  assert.equal(E.parseLength('1em', 'px'), null);
  assert.equal(E.formatLength(1.5 + 0.05, 'em'), '1.55em');
  assert.equal(E.parseFont('"Segoe UI", "Inter", system-ui'), 'Segoe UI');
  assert.equal(E.parseFont("'Bebas Neue'"), 'Bebas Neue');
  assert.equal(E.formatFont('Bebas Neue'), '"Bebas Neue", "Segoe UI", system-ui, sans-serif');
  assert.equal(E.formatFont('system-ui'), 'system-ui, "Segoe UI", system-ui, sans-serif');
  assert.equal(E.formatFont('Evil"; } x'), '"Evil x", "Segoe UI", system-ui, sans-serif');
  assert.equal(E.formatFont('  '), null);
});

test('what a control shows comes from the page', () => {
  const page = { '--size': '17px', '--text': '#ffffff', '--bg': 'rgba(10, 10, 14, 0.62)', '--name-weight': '700', '--font': '"Segoe UI", sans-serif', '--pad': '7px 12px' };
  const get = v => page[v];
  const f = v => E.FIELDS.overlay.find(x => x.v === v);
  assert.equal(E.fieldValue(f('--size'), get), 17);
  assert.deepEqual(E.fieldValue(f('--text'), get), { hex: '#ffffff', a: 1 });
  assert.deepEqual(E.fieldValue(f('--bg'), get), { hex: '#0a0a0e', a: 0.62 });
  assert.equal(E.fieldValue(f('--name-weight'), get), '700');
  assert.equal(E.fieldValue(f('--font'), get), 'Segoe UI');
  assert.equal(E.fieldValue(f('--radius'), get), null);   // nothing there
});

test('every field is a variable the page declares', () => {
  const fs = require('node:fs');
  const overlay = fs.readFileSync(require.resolve('../public/overlay.css'), 'utf8');
  const dock = fs.readFileSync(require.resolve('../public/dock.html'), 'utf8');
  for (const f of E.FIELDS.overlay) assert.match(overlay, new RegExp('\\s' + f.v + ':'), f.v);
  for (const f of E.FIELDS.dock) assert.match(dock, new RegExp('\\s' + f.v + ':'), f.v);
});

test('names to save under', () => {
  assert.equal(E.nameFor('Brand', true, ['Brand']), 'Brand');
  assert.equal(E.nameFor('minimal', false, ['default', 'minimal']), 'my-minimal');
  assert.equal(E.nameFor('minimal', false, ['my-minimal', 'MY-MINIMAL-2']), 'my-minimal-3');
  assert.equal(E.nameFor('default', false, []), 'my-theme');
  assert.equal(E.nameProblem('Neon Nights', ['minimal']), '');
  assert.match(E.nameProblem('minimal', ['minimal']), /preset/);
  assert.match(E.nameProblem('Default', []), /built-in look/);
  for (const bad of ['', '.hidden', 'a/b', 'a..b', 'x'.repeat(65)]) assert.notEqual(E.nameProblem(bad, []), '', bad);
});
