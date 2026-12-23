import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { test } from 'node:test';

const require = createRequire(import.meta.url);
const preset = require.resolve('expo/internal/babel-preset');
const { transformSync } = require(require.resolve('@babel/core', { paths: [preset] }));

function compile(code) {
  return transformSync(code, {
    babelrc: false,
    configFile: false,
    filename: 'screen.ts',
    parserOpts: { plugins: ['typescript'] },
    plugins: [require.resolve('./icon-imports.js')],
  }).code;
}

test('each icon comes from its own file', () => {
  assert.equal(
    compile("import { Copy, X as Close, type Check } from '@tamagui/lucide-icons';"),
    [
      'import { Copy } from "@tamagui/lucide-icons/icons/Copy";',
      'import { X as Close } from "@tamagui/lucide-icons/icons/X";',
    ].join('\n'),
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
