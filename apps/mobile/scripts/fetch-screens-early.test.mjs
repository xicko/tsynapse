import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const script = fileURLToPath(new URL('./fetch-screens-early.mjs', import.meta.url));
const scripts = '_expo/static/js/web';

const drawings = 'assets/assets/characters';

test('the page asks early for the scripts it does not load itself and for the quiet cat', () => {
  const root = mkdtempSync(join(tmpdir(), 'tsynapse-export-'));
  try {
    mkdirSync(join(root, scripts), { recursive: true });
    for (const name of ['entry-1.js', '[deviceId]-2.js', '+not-found-3.js', 'entry-1.js.map']) {
      writeFileSync(join(root, scripts, name), '');
    }
    mkdirSync(join(root, drawings), { recursive: true });
    for (const name of ['chinchilla-cat.0a1b.png', 'owl.2c3d.png']) {
      writeFileSync(join(root, drawings, name), '');
    }
    const page = join(root, 'index.html');
    writeFileSync(page, `<head></head><script src="/${scripts}/entry-1.js" defer></script>`);
    assert.equal(spawnSync(process.execPath, [script, root]).status, 0);
    const early = [
      ...readFileSync(page, 'utf8').matchAll(/rel="prefetch" as="(\w+)" href="([^"]+)"/g),
    ];
    assert.deepEqual(
      early.map(([, kind, address]) => [kind, address]),
      [
        ['script', `/${scripts}/+not-found-3.js`],
        ['script', `/${scripts}/[deviceId]-2.js`],
        ['image', `/${drawings}/chinchilla-cat.0a1b.png`],
      ],
    );
  } finally {
    rmSync(root, { recursive: true });
  }
});
