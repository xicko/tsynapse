import assert from 'node:assert/strict';
import { mkdtemp, readdir, readFile, rm, writeFile } from 'node:fs/promises';
import { createRequire } from 'node:module';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { createContext, runInContext } from 'node:vm';

import { findEngine, source } from './hermes/engine.mjs';
import { loadPages } from './hermes/pages.mjs';

const require = createRequire(import.meta.url);

const loader = `
  const known = {};
  global.ErrorUtils = { setGlobalHandler: (handler) => { global.ErrorUtils.handle = handler; } };
  global.__d = (factory, id, dependencies) => { known[id] = { factory, dependencies }; };
  global.__r = (id) => {
    const one = known[id];
    if (one.error) return global.ErrorUtils.handle(one.error);
    if (one.module) return one.module.exports;
    one.module = { exports: {} };
    try {
      one.factory(global, global.__r, null, null, one.module, one.module.exports, one.dependencies);
    } catch (error) {
      one.error = error;
      throw error;
    }
    return one.module.exports;
  };
`;

function appWith(pages, rest = []) {
  const first = 10;
  const files = Object.values(pages);
  const getters = Object.keys(pages).map(
    (page, index) => `
    Object.defineProperty(map, '${page}', { enumerable: true, get: () => require(${first + index}) });`,
  );
  return `
    __d((global, require, a, b, module, exports) => { exports.App = () => require(2); }, 1, [2]);
    __d((global, require, a, b, module) => {
      const map = {};${getters.join('')}
      module.exports = Object.assign((page) => map[page], { keys: () => Object.keys(map), resolve() {} });
    }, 2, [${files.map((_, index) => first + index)}]);
    ${files.map(({ text = '', needs = [] }, index) => `__d((global, require) => { ${text} }, ${first + index}, [${needs}]);`).join('\n')}
    ${rest.map(({ id, text }) => `__d((global, require) => { ${text} }, ${id}, []);`).join('\n')}
    __r(1);`;
}

async function open(app) {
  const said = [];
  const context = createContext({ print: (text) => said.push(text) });
  runInContext('globalThis.global = globalThis;', context);
  const own = (name) => readFile(join(import.meta.dirname, 'hermes', name), 'utf8');
  for (const text of [await own('note-modules.js'), loader, app, await own('load-pages.js')])
    runInContext(text, context);
  const { failures, ...counted } = JSON.parse(said.join(''));
  return {
    ...counted,
    failures: failures.map(({ text, openedBy }) => [text.split('\n')[0], ...openedBy]),
  };
}

async function folderFor(t) {
  const folder = await mkdtemp(join(tmpdir(), 'tsynapse-hermes-test-'));
  t.after(() => rm(folder, { recursive: true, force: true }));
  return folder;
}

async function program(folder, text) {
  const path = join(folder, 'program');
  await writeFile(path, `#!/bin/sh\n${text}\n`, { mode: 0o755 });
  return path;
}

test('a page that throws is named, and the ones after it are loaded too', async () => {
  const missing = { text: 'new Intl.Nothing();' };
  const { pages, modules, failures } = await open(
    appWith({ './one.tsx': {}, './two.tsx': missing, './three.tsx': {}, './four.tsx': missing }),
  );
  assert.deepEqual([pages, modules], [4, 6]);
  const said = 'TypeError: Intl.Nothing is not a constructor';
  assert.deepEqual(failures, [
    [said, './two.tsx'],
    [said, './four.tsx'],
  ]);
});

test('a file that two pages share is told once, with both pages', async () => {
  const shares = { text: 'require(50);', needs: [50] };
  const { failures } = await open(
    appWith({ './one.tsx': shares, './two.tsx': shares }, [
      { id: 50, text: "throw new Error('shared');" },
    ]),
  );
  assert.deepEqual(failures, [['Error: shared', './one.tsx', './two.tsx']]);
});

test('a file that a page loads only later is loaded too', async () => {
  const { modules, failures } = await open(
    appWith({ './one.tsx': {}, './chart.tsx': { needs: [50] } }, [
      { id: 50, text: "throw new Error('drawn');" },
    ]),
  );
  assert.equal(modules, 5);
  assert.deepEqual(failures, [['Error: drawn', './chart.tsx']]);
});

test('an app without its list of pages is not taken for a good one', async () => {
  await assert.rejects(open('__d(() => {}, 1, []); __r(1);'), /the list of pages is not where/);
});

test('an error names the lines of the files, not those of the bundle', async (t) => {
  const folder = await folderFor(t);
  const map = join(folder, 'map');
  const sources = ['/apps/mobile/src/watch.tsx', '/x/node_modules/expo/metro-require/require.js'];
  await writeFile(
    map,
    JSON.stringify({
      version: 3,
      sources: [...sources, '/x/node_modules/kit/a.js'],
      mappings: 'AAIA;ACAA;ACAA',
    }),
  );
  const at = (row) => `    at anonymous (index.android.bundle:${row}:1)`;
  const text = ['TypeError: no', at(1), at(2), '    at apply (native)', at(3)].join('\n');
  const answer = JSON.stringify({
    pages: 1,
    modules: 2,
    failures: [{ text, openedBy: ['./a.tsx'] }],
  });
  const engine = await program(folder, `cat <<'END'\n${answer}\nEND`);
  assert.deepEqual(await loadPages({ engine, bundle: 'index.android.bundle', map }), {
    pages: 1,
    modules: 2,
    problems: [
      './a.tsx: TypeError: no\n  thrown in apps/mobile/src/watch.tsx:5\n  loaded from kit/a.js:5',
    ],
  });
  const ends = await program(folder, `echo 'TypeError: early' >&2; exit 1`);
  const { problems } = await loadPages({ engine: ends, bundle: 'index.android.bundle', map });
  assert.deepEqual(problems, ['the start of the app: TypeError: early']);
});

test('the engine is built once, and again when it does not start any more', async (t) => {
  const caches = await folderFor(t);
  let built = 0;
  const make = async (folder) => {
    built += 1;
    return program(folder, 'exit 0');
  };
  const engine = await findEngine({ caches, make });
  assert.equal(await findEngine({ caches, make }), engine);
  assert.equal(built, 1);
  await writeFile(engine, '#!/bin/sh\nexit 127\n');
  assert.equal(await findEngine({ caches, make }), engine);
  assert.equal(built, 2);
});

test('an engine that cannot be built leaves nothing behind', async (t) => {
  const caches = await folderFor(t);
  const fail = () => Promise.reject(new Error('no compiler'));
  await assert.rejects(findEngine({ caches, make: fail }), /no compiler/);
  assert.deepEqual(await readdir(caches), []);
});

test('the engine is the one that React Native puts into the app', () => {
  const native = createRequire(require.resolve('react-native/package.json'));
  const { version } = native('hermes-compiler/package.json');
  assert.equal(
    source.version,
    version,
    `take the commit of the tag hermes-v${version} of ${source.address}`,
  );
});
