import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

import { neutrals, tones } from '../../../../packages/ui/src/theme/palette.ts';

function widgetColors(folder) {
  const file = readFileSync(
    new URL(`android/src/main/res/${folder}/colors.xml`, import.meta.url),
    'utf8',
  );
  const colors = file.matchAll(/<color name="tsynapse_widget_(\w+)">(#\w+)<\/color>/g);
  return Object.fromEntries([...colors].map(([, name, color]) => [name, color.toLowerCase()]));
}

for (const [theme, folder, online] of [
  ['light', 'values', tones.light.success.solid],
  ['dark', 'values-night', tones.dark.success.text],
]) {
  test(`the widgets have the ${theme} colors of the app`, () => {
    const { surface, text, textMuted, lineStrong } = neutrals[theme];
    assert.deepEqual(widgetColors(folder), {
      surface,
      text,
      muted: textMuted,
      danger: tones[theme].danger.text,
      online,
      waiting: tones[theme].warning.text,
      working: tones[theme].info.text,
      line: lineStrong,
    });
  });
}
