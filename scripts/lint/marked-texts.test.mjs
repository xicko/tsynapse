import assert from 'node:assert/strict';
import { test } from 'node:test';

import { Linter } from 'eslint';
import { defineConfig } from 'eslint/config';
import { parser } from 'typescript-eslint';

import { markedTexts } from './marked-texts.mjs';

const rule = 'lingui/no-unlocalized-strings';
const quickly = markedTexts.map((part) => {
  if (!Array.isArray(part.rules[rule])) return part;
  const options = { ...part.rules[rule][1], useTsTypes: false, ignoreMethodsOnTypes: [] };
  return { ...part, rules: { ...part.rules, [rule]: ['error', options] } };
});
const config = defineConfig({
  files: ['**/*.{ts,tsx}'],
  languageOptions: { parser, parserOptions: { ecmaFeatures: { jsx: true } } },
  extends: [quickly],
});
const linter = new Linter({ configType: 'flat' });

const linesFound = (code, filename = 'apps/mobile/src/features/devices/device.tsx') =>
  linter.verify(code, config, { filename }).map(({ line, ruleId }) => `${line} ${ruleId}`);

test('a text that people read has a mark', () => {
  const found = linesFound(`
    const title = 'Restart now?';
    const row = <Row label="Switch off" />;
    const line = <Text>Nothing here yet</Text>;
    const name = 'Background services';
    failed(\`The file \${name} was not saved\`);
  `);
  assert.deepEqual(
    found,
    [2, 3, 4, 5, 6].map((line) => `${line} ${rule}`),
  );
});

test('a word beside a value has a mark', () => {
  const found = linesFound(`
    const chosen = \`\${count} selected\`;
    useTellMissing(query, 'devices');
  `);
  assert.deepEqual(found, ['2 texts/words-alone', '3 texts/words-alone']);
});

test('marked texts, names and words for programs are left alone', () => {
  const found = linesFound(`
    const title = t\`Restart now?\`;
    const many = plural(count, { one: \`\${count} device\`, other: \`\${count} devices\` });
    const row = <Row key={\`\${id} row\`} testID="Row of a device" label="Tailscale" />;
    const headers = new Headers({ accept: 'application/json' });
    const kind = 'not-started';
  `);
  assert.deepEqual(found, []);
});

test('an exception for one file is none for its neighbours', () => {
  const code = "const command = { ask: 'WebSearch' };";
  const steps = 'apps/mobile/src/features/agents/sessions/steps';
  assert.deepEqual(linesFound(code, `${steps}/step-actions.ts`), []);
  assert.deepEqual(linesFound("const ask = 'Web Search';", `${steps}/step-actions.ts`), [
    `1 ${rule}`,
  ]);
  assert.deepEqual(linesFound("const ask = 'WebSearch';", `${steps}/step-row.tsx`), [`1 ${rule}`]);
});
