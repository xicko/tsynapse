import { RuleTester } from 'eslint';
import { after, describe, it } from 'node:test';
import { parser } from 'typescript-eslint';

import { sidesForBrowsers, sidesOfSharedParts } from './sides.mjs';

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.afterAll = after;

const tester = new RuleTester({
  languageOptions: { parser, parserOptions: { ecmaFeatures: { jsx: true } } },
});
const nothing = (name, better) => [
  { message: `${name} does nothing in a browser. Use ${better}, which counts everywhere.` },
];
const stays = (name, better) => [
  { message: `${name} stays where it is on a page from right to left. Use ${better}.` },
];
const line = "borderInlineStartWidth together with borderStyle: 'solid'";

tester.run('side-names', sidesForBrowsers['side-names'], {
  valid: [
    '<View marginInlineStart="$3" ml="$3" />',
    '<Row end={<Arrow />} start={48} />',
    '<View position="absolute" insetInlineStart={0} l={0} />',
    'useVirtualizer({ paddingStart: above })',
    'const at = { start: 1, end: 2 }',
  ],
  invalid: [
    { code: '<View marginStart="$3" />', errors: nothing('marginStart', 'marginInlineStart') },
    { code: 'styled(View, { paddingEnd: 0 })', errors: nothing('paddingEnd', 'paddingInlineEnd') },
    { code: 'const edge = { borderStartWidth: 1 }', errors: nothing('borderStartWidth', line) },
    {
      code: '<View position="absolute" start={0} />',
      errors: nothing('start', 'insetInlineStart'),
    },
  ],
});

tester.run('left-or-right', sidesOfSharedParts['left-or-right'], {
  valid: ['<View px="$3" marginInlineEnd="auto" l={0} r={0} />', 'const box = { left: 1 }'],
  invalid: [
    { code: '<View ml="auto" />', errors: stays('ml', 'marginInlineStart') },
    { code: 'styled(View, { pr: 4 })', errors: stays('pr', 'paddingInlineEnd') },
    { code: 'const card = { borderLeftWidth: 1 }', errors: stays('borderLeftWidth', line) },
  ],
});
