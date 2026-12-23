import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const script = fileURLToPath(new URL('./check-webkit.mjs', import.meta.url));
const folder = mkdtempSync(join(tmpdir(), 'tsynapse-webkit-'));
test.after(() => rmSync(folder, { recursive: true }));

let exports = 0;
function check(files) {
  exports += 1;
  const root = mkdtempSync(join(folder, `${exports}-`));
  for (const [name, text] of Object.entries(files)) writeFileSync(join(root, name), text);
  const { status, stderr } = spawnSync(process.execPath, [script, root], { encoding: 'utf8' });
  return { status, stderr };
}

const passes = (files) => assert.deepEqual(check(files), { status: 0, stderr: '' });
const inModule = (...codes) => codes.map((code) => `__d(function(g,r){${code}},1,[]);`).join('\n');

test('code for the oldest WebKit passes', () => {
  passes({
    'entry.js': inModule(
      'class A{#b=1;static c=2;has(d){return #b in d}}',
      'r.at(-1)?.findLast(x=>x);structuredClone(r);Object.keys(g).map(String);r.d??=1;',
      'const u="$blue10",v=/(?<name>a)/d;',
    ),
    'style.css': '.a{-webkit-user-select:none;user-select:none;inset:0;overflow:hidden}',
    'index.html': '<style>html,body{height:100dvh}</style><p>@container</p>',
  });
});

test('a method that the scripts add themselves passes in every script', () => {
  const add = "Object.defineProperty(Array.prototype,'toSpliced',{value:r})";
  const use = 'const a=g.list.toSpliced(1,1)';
  passes({ 'layout.js': inModule(add), 'entry.js': inModule(use) });
  const { status } = check({ 'layout.js': inModule("r('toSpliced')"), 'entry.js': inModule(use) });
  assert.equal(status, 1);
});

for (const [name, code] of [
  ['toSorted', 'const a=g.list.toSorted()'],
  ['Object.groupBy', 'globalThis.Object.groupBy(g,r)'],
  ['Promise.withResolvers', 'const {promise}=Promise.withResolvers()'],
  ['AbortSignal.timeout', 'fetch(g,{signal:AbortSignal.timeout(1)})'],
  ['requestIdleCallback', 'window.requestIdleCallback(r)'],
  ['values\\(\\)\\.map', 'const n=g.values().map(r)'],
  ['a lookbehind', 'g.replace(/(?<=a)b/,"c")'],
  ['a lookbehind', 'new RegExp("(?<!a)b")'],
  ['a static block', 'class A{static{g()}}'],
  ['syntax after ES2022', 'const a=/[a--b]/v'],
  ['color-mix\\(\\)', 'r({color:"$blue10/50"})'],
  ['a container query', 'r({"$group-hover":{opacity:1}})'],
  ['field-sizing', 'r({style:{fieldSizing:"content"}})'],
]) {
  test(`a script that needs ${name.replaceAll('\\', '')} fails: ${code}`, () => {
    const { status, stderr } = check({ 'entry.js': inModule('g()', code) });
    assert.equal(status, 1);
    assert.match(stderr, new RegExp(`entry\\.js needs ${name}.*Safari 15\\.6 must run it`));
  });
}

for (const [name, css] of [
  ['a container query', '@container (width>1px){a{color:red}}'],
  ['overflow: clip', 'a{overflow-x: clip}'],
  ['nested rules', 'a{&:hover{color:red}}'],
  ['user-select without its prefix', 'a{user-select:none}'],
]) {
  test(`a style that needs ${name} fails, also inside the page`, () => {
    for (const [file, text] of [
      ['style.css', css],
      ['index.html', `<style id="reset">${css}</style>`],
    ]) {
      assert.match(check({ [file]: text }).stderr, new RegExp(`${file} needs ${name}`));
    }
  });
}

test('a module may use what it looks for first', () => {
  passes({
    'entry.js': inModule(
      'if("function"==typeof Promise.withResolvers)Promise.withResolvers()',
      'const f=void 0!==window.requestIdleCallback,h=f?window.requestIdleCallback:r',
      '"checkVisibility"in g&&g.checkVisibility()',
      'g.toSorted?.(r);window.scheduler?.yield()',
      'const s=g.toSorted?g.toSorted():[...g].sort()',
      'const p=CSS.supports("field-sizing","content")?{fieldSizing:"content"}:{}',
    ),
  });
});

test('a test in one module does not excuse another, and neither does calling it', () => {
  const tested = 'if(g.toSorted)g.toSorted()';
  assert.equal(check({ 'entry.js': inModule(tested, 'g.toSorted()') }).status, 1);
  assert.equal(check({ 'entry.js': inModule('if(g.toSorted().length>0)r()') }).status, 1);
});
