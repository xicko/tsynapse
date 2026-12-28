import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const script = fileURLToPath(new URL('./prepare-start.mjs', import.meta.url));
const scripts = '_expo/static/js/web';
const drawings = 'assets/assets/characters';
const hash = '0123456789abcdef0123456789abcdef';
const named = (name) => `/${scripts}/${name}-${hash}.js`;
const lazy = (paths) => `__d(function(){},1,{"0":7,"paths":${JSON.stringify(paths)}});`;

function prepared(t, files) {
  const root = mkdtempSync(join(tmpdir(), 'tsynapse-export-'));
  t.after(() => rmSync(root, { recursive: true }));
  mkdirSync(join(root, scripts), { recursive: true });
  mkdirSync(join(root, drawings), { recursive: true });
  for (const [name, content] of Object.entries(files)) {
    writeFileSync(join(root, named(name)), content);
  }
  for (const name of ['chinchilla-cat.0a1b.png', 'owl.2c3d.png']) {
    writeFileSync(join(root, drawings, name), '');
  }
  const page = join(root, 'index.html');
  writeFileSync(page, `<body><script>0</script><script src="${named('index')}" defer></script>`);
  const { status, stderr } = spawnSync(process.execPath, [script, root], { encoding: 'utf8' });
  return { status, stderr, html: status === 0 ? readFileSync(page, 'utf8') : '' };
}

test('the page asks at once for the start, and names the other screens for later', (t) => {
  const { status, html } = prepared(t, {
    index: lazy({ 2: named('mn'), 3: [named('app'), named('__shared-1')], 4: [named('moving')] }),
    app: lazy({ 5: [named('[deviceId]'), named('__shared-2')], 6: [named('+not-found')] }),
    moving: '',
    mn: '',
    '__shared-1': '',
    '__shared-2': '',
    '[deviceId]': lazy({ 7: [named('__shared-2')] }),
    '+not-found': '',
  });
  assert.equal(status, 0);
  const early = Array.from(
    html.matchAll(/rel="preload" as="script" href="([^"]+)"/g),
    ([, at]) => at,
  );
  assert.deepEqual(early, [named('app'), named('__shared-1'), named('moving')]);
  const [, later] = /<script type="application\/json" id="screens">(.+?)<\/script>/.exec(html);
  assert.deepEqual(JSON.parse(later), [
    named('__shared-2'),
    named('+not-found'),
    named('[deviceId]'),
    named('mn'),
    `/${drawings}/chinchilla-cat.0a1b.png`,
  ]);
  assert.ok(html.indexOf('rel="preload"') < html.indexOf(named('index')));
});

test('an entry that names no start stops the build', (t) => {
  const { status, stderr } = prepared(t, { index: lazy({ 2: named('mn') }), mn: '' });
  assert.notEqual(status, 0);
  assert.match(stderr, /names no script of the start/);
});
