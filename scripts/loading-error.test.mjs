import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { test } from 'node:test';
import { runInNewContext } from 'node:vm';

const fromApp = createRequire(new URL('../apps/mobile/package.json', import.meta.url));
const fromExpo = createRequire(fromApp.resolve('expo/package.json'));
const loader = readFileSync(fromExpo.resolve('@expo/cli/build/metro-require/require'), 'utf8');

test('a file that throws while it is loaded reaches who asked for it and does not end the app', () => {
  const ends = [];
  const app = {
    __DEV__: false,
    __METRO_GLOBAL_PREFIX__: '',
    ErrorUtils: { reportFatalError: (error) => ends.push(error.message) },
  };
  app.global = app;
  runInNewContext(loader, app);
  app.__d(
    () => {
      throw new Error('Intl.ListFormat is not a constructor');
    },
    1,
    [],
  );
  const asked = () => app.__r(1);
  assert.throws(asked, /not a constructor/);
  assert.throws(asked, /not a constructor/);
  assert.deepEqual(ends, []);
});
