import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

import { accents, neutrals, tones } from '../../../../packages/ui/src/theme/palette.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const resources = 'android/src/main/res';

function bubbleColors(folder) {
  const file = read(`${resources}/${folder}/bubble.xml`);
  const colors = file.matchAll(/<color name="tsynapse_bubble_(\w+)">(#\w+)<\/color>/g);
  return Object.fromEntries([...colors].map(([, name, color]) => [name, color.toLowerCase()]));
}

const folders = [
  ['light', 'values'],
  ['dark', 'values-night'],
];

for (const [theme, folder] of folders) {
  test(`a bubble has the ${theme} colors of the app`, () => {
    const neutral = neutrals[theme];
    const { danger } = tones[theme];
    assert.deepEqual(bubbleColors(folder), {
      surface: neutral.surface,
      raised: neutral.surfaceHover,
      field: neutral.field,
      control: neutral.control,
      press: neutral.controlPress,
      line: neutral.line,
      text: neutral.text,
      muted: neutral.textMuted,
      danger: danger.text,
      danger_surface: danger.surface,
      danger_line: danger.border,
    });
  });
}

for (const [theme, folder] of folders) {
  test(`Android has each ${theme} color of the app`, () => {
    const file = read(`${resources}/${folder}/accents.xml`);
    const colors = file.matchAll(/<color name="tsynapse_(\w+)">(#\w+)<\/color>/g);
    const expected = Object.entries(accents[theme]).flatMap(([name, { solid, on }]) => [
      [`accent_${name}`, solid[0]],
      [`on_${name}`, on],
    ]);
    assert.deepEqual(
      [...colors].map(([, name, color]) => [name, color.toLowerCase()]),
      expected,
    );
  });
}

test('the icons have solid colors of the app that a white letter can be read on', () => {
  const icons = [...read(`${resources}/values/bubble.xml`).matchAll(/<item>(#\w+)<\/item>/g)];
  const { info, success, warning, violet, cyan } = tones.light;
  assert.deepEqual(
    icons.map(([, color]) => color.toLowerCase()),
    [
      accents.light.indigo.solid[0],
      ...[info, success, warning, violet, cyan].map(({ solid }) => solid),
    ],
  );
});

test('a bubble writes out the same hidden characters as the app', () => {
  const app = read('../../src/features/agents/text/plain-text.ts');
  const bubble = read('android/src/main/java/expo/modules/tsynapsenative/bubble/HiddenText.kt');
  for (const name of ['hiddenRanges', 'keycapRanges', 'emojiRanges']) {
    const inApp = app.slice(app.indexOf(`const ${name}`), app.indexOf('];', app.indexOf(name)));
    const start = bubble.indexOf(`val ${name}`);
    const end = bubble.indexOf('\n\n', start);
    const ranges = [...inApp.matchAll(/\[(0x\w+), (0x\w+)\]/g)].map(([, ...range]) => range);
    const ported = bubble.slice(start, end).matchAll(/(0x\w+)\.\.(0x\w+)/g);
    assert.ok(ranges.length > 0);
    assert.deepEqual(
      [...ported].map(([, ...range]) => range),
      ranges,
    );
  }
});
