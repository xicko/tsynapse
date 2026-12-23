import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { test } from 'node:test';

const require = createRequire(import.meta.url);
const preset = require.resolve('expo/internal/babel-preset');
const { transformSync } = require(require.resolve('@babel/core', { paths: [preset] }));

const { plugins } = require('../babel.config.js')({ cache: { forever: () => undefined } });

function transform(code, options) {
  return transformSync(code, {
    ...options,
    babelrc: false,
    configFile: false,
    filename: 'screen.ts',
    parserOpts: { plugins: ['typescript'] },
    plugins,
  });
}

const compile = (code) => transform(code).code;

test('each icon comes from its own file', () => {
  assert.equal(
    compile("import { Copy, X as Close, type Check } from '@tamagui/lucide-icons';"),
    [
      'import { Copy } from "@tamagui/lucide-icons/icons/Copy";',
      'import { X as Close } from "@tamagui/lucide-icons/icons/X";',
    ].join('\n'),
  );
});

test('Metro sees an import by its place in the file, else it takes the CommonJS build', () => {
  const { ast } = transform("import { Copy, X } from '@tamagui/lucide-icons';", { ast: true });
  assert.deepEqual(
    ast.program.body.map(({ loc }) => loc?.start.line),
    [1, 1],
  );
});

test('types and other packages stay as they are', () => {
  for (const code of [
    "import type { Copy } from '@tamagui/lucide-icons';",
    "import { Text } from 'tamagui';",
  ]) {
    assert.equal(compile(code), code);
  }
});

test('the whole library cannot be imported', () => {
  assert.throws(() => compile("import * as icons from '@tamagui/lucide-icons';"), /by its name/);
});
