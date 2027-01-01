import assert from 'node:assert/strict';
import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { crc32 } from 'node:zlib';

import { workerText } from '../../apps/mobile/scripts/phone-map.mjs';
import { checkMap, checkPages, planPages } from './pages.mjs';

function archiveWith(name, content) {
  const about = Buffer.alloc(26);
  about.writeUInt16LE(20, 0);
  about.writeUInt32LE(crc32(content), 10);
  about.writeUInt32LE(content.length, 14);
  about.writeUInt32LE(content.length, 18);
  about.writeUInt16LE(name.length, 22);
  const file = [Buffer.from('PK\x03\x04'), about, Buffer.from(name), Buffer.from(content)];
  const start = file.reduce((sum, { length }) => sum + length, 0);
  const listed = Buffer.concat([
    Buffer.from('PK\x01\x02\x14\x00'),
    about,
    Buffer.alloc(14),
    Buffer.from(name),
  ]);
  const end = Buffer.alloc(18);
  end.writeUInt16LE(1, 4);
  end.writeUInt16LE(1, 6);
  end.writeUInt32LE(listed.length, 8);
  end.writeUInt32LE(start, 12);
  return Buffer.concat([...file, listed, Buffer.from('PK\x05\x06'), end]);
}

async function appFor(t, name = 'assets/index.android.bundle', content = 'the bytecode') {
  const folder = await mkdtemp(join(tmpdir(), 'tsynapse-pages-test-'));
  t.after(() => rm(folder, { recursive: true, force: true }));
  const apk = join(folder, 'app.apk');
  await writeFile(apk, archiveWith(name, Buffer.from(content)));
  return apk;
}

test('a page that throws in Hermes stops the release and is named', async (t) => {
  const apk = await appFor(t);
  const seen = [];
  const load =
    (problems) =>
    async ({ bundle, map }) => {
      seen.push(await readFile(bundle, 'utf8'), map);
      return { pages: 2, problems };
    };
  const known = { engine: 'hermes', generated: 'android' };
  await checkPages(apk, { ...known, load: load([]) });
  assert.equal(seen[0], 'the bytecode');
  assert.match(seen[1], /^android.*release.index\.android\.bundle\.map$/);
  await assert.rejects(
    checkPages(apk, { ...known, load: load(['./agents.tsx: TypeError: no']) }),
    /would end on a phone:\n\.\/agents\.tsx: TypeError: no/,
  );
});

test('a computer that cannot build Hermes makes the release, and the summary says so', async () => {
  const { engine, summary } = await planPages('/sdk', () =>
    Promise.reject(new Error('cmake could not be started\nlong text')),
  );
  assert.equal(engine, undefined);
  assert.match(summary[0], /nothing loads its pages .* cmake could not be started$/);
  await checkPages('/nowhere.apk', { engine });
  assert.deepEqual(await planPages('/sdk', async () => 'hermes'), {
    engine: 'hermes',
    summary: [],
  });
});

test('an app whose map has no worker stops the release', async (t) => {
  const page = (worker) => `const a='maplibregl-canvas',b=${JSON.stringify(worker)};`;
  const withMap = (worker) =>
    appFor(t, 'assets/www.bundle/_expo/static/js/web/map.js', page(worker));
  await checkMap(await withMap(workerText));
  await assert.rejects(checkMap(await withMap('')), /map would not start on a phone/);
});
