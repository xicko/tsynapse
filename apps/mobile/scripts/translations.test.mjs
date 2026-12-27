import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { formatter } from '@lingui/format-po';
import { compileMessage } from '@lingui/message-utils/compileMessage';
import { getConfig } from 'expo/config';

const folder = join(import.meta.dirname, '../src/language');
const catalogs = readdirSync(folder).filter((name) => name.endsWith('.po'));

function valuesOf(text) {
  const found = new Set();
  const collect = (tokens) => {
    for (const token of tokens) {
      if (!Array.isArray(token)) continue;
      const [name, , branches] = token;
      found.add(name);
      for (const branch of Object.values(branches ?? {})) {
        if (Array.isArray(branch)) collect(branch);
      }
    }
  };
  collect(compileMessage(text));
  return [...found].sort();
}

test('the settings of Android offer English and every language with a catalog', () => {
  const { plugins } = getConfig(join(import.meta.dirname, '..')).exp;
  const [, { supportedLocales }] = plugins.find(([name]) => name === 'expo-localization');
  const translated = catalogs.map((name) => name.slice(0, -'.po'.length));
  assert.deepEqual(supportedLocales, { android: ['en', ...translated] });
});

for (const name of catalogs) {
  test(`a page or a switch has its own name in the texts of ${name}`, () => {
    const texts = textsOf(name);
    const names = namesOfTheApp(texts, name.slice(0, -'.po'.length));
    const wrong = texts.flatMap(({ message, translation }) =>
      namedIn(message, names)
        .filter(
          (named) =>
            !names
              .get(named)
              ?.some((words) => translation.toLowerCase().includes(words.toLowerCase())),
        )
        .map((named) => ({ named, message, translation, itsName: names.get(named) })),
    );
    assert.deepEqual(wrong, []);
  });
  test(`an option of a command stays as it is typed in ${name}`, () => {
    const changed = textsOf(name).flatMap(({ message, translation }) =>
      (message.match(/(?<!\S)(?:--[a-z][a-z-]*|[a-z]+(?= in --))/g) ?? [])
        .filter((option) => !translation.split(/[\s,.]+/).includes(option))
        .map((option) => ({ option, message, translation })),
    );
    assert.deepEqual(changed, []);
  });
  test(`each translation in ${name} has the values of its English text`, () => {
    const translated = textsOf(name).filter(({ translation }) => translation);
    assert.ok(translated.length > 0);
    for (const { message, translation } of translated) {
      assert.deepEqual(valuesOf(translation), valuesOf(message), message);
    }
  });
}

test('the word for a computer has the same endings in the app, the hub and the desktop app', () => {
  const places = [
    'apps/mobile/src/language/mn.po',
    'apps/mobile/modules/tsynapse-native/android/src/main/res/values-mn/strings.xml',
    'apps/desktop/src-tauri/src/words/mongolian.rs',
    'server/internal/wording/mongolian.json',
    'server/internal/wording/mongolian-answers.json',
  ];
  const wrong = places.flatMap((place) => {
    const text = readFileSync(join(import.meta.dirname, '../../..', place), 'utf8');
    return [...text.matchAll(/компьютер(?:ы|т?о)\p{L}+/giu)].map(([word]) => ({ place, word }));
  });
  assert.deepEqual(wrong, []);
});
