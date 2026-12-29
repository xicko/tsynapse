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

function textsOf(name) {
  return Object.values(
    formatter().parse(readFileSync(join(folder, name), 'utf8'), {
      locale: name.slice(0, -'.po'.length),
      sourceLocale: 'en',
      filename: name,
    }),
  );
}

const ofOtherPrograms = [
  'Advanced',
  'Allow this device to wake the computer',
  'Always',
  'Choose what the power buttons do',
  'Control Panel > Power Options',
  'Message Contains',
  'Power Management',
  'S0ix power state',
  'System Settings > Privacy & Security > Local Network',
  'Wake for network access',
  'Wake on Magic Packet',
  'Your code is 482913',
];

const translatedByAndroid = {
  mn: {
    'All conversations can bubble': 'Бүх харилцан яриаг бөмбөлөг болгох боломжтой',
    'Always allow from this computer': 'Энэ компьютерээс орохыг байнга зөвшөөрөх',
  },
};

function androidTexts(values) {
  const file = `../modules/tsynapse-native/android/src/main/res/${values}/strings.xml`;
  const xml = readFileSync(join(import.meta.dirname, file), 'utf8');
  return new Map(
    [...xml.matchAll(/<string name="(\w+)"[^>]*>([^<]*)</g)].map(([, key, text]) => [key, text]),
  );
}

function namesOfTheApp(texts, language) {
  const names = new Map(ofOtherPrograms.map((name) => [name, [name]]));
  const add = (name, translation) => {
    const key = name.replace(/…$/, '');
    names.set(key, [...(names.get(key) ?? []), translation.replace(/…$/, '').toLowerCase()]);
  };
  for (const { message, translation } of texts) add(message, translation);
  for (const pair of Object.entries(translatedByAndroid[language] ?? {})) add(...pair);
  const translated = androidTexts(`values-${language}`);
  for (const [key, text] of androidTexts('values')) add(text, translated.get(key) ?? text);
  return new Map([...names].sort(([one], [other]) => other.length - one.length));
}

const isAt = (text, name) =>
  text.startsWith(name) && !/^(?:\w| [A-Z])/.test(text.slice(name.length));

function namedIn(text, names) {
  const quoted = [...text.matchAll(/[“"]([A-Z][^{}”"]*)[”"]/g)].map(([, name]) => name);
  const places = [...text.matchAll(/\b(?:[Uu]nder|Go to) ([A-Z][^.:"]*)/g)]
    .flatMap(([, path]) => path.split(/, (?:then )?/))
    .filter((part) => /^[A-Z]/.test(part))
    .map((part) => [...names.keys()].find((name) => isAt(part, name)) ?? part);
  return [...quoted.map((name) => name.replace(/…$/, '')), ...places];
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
  test(`no text in ${name} is marked as unread, because nothing asks for the mark`, () => {
    const marked = textsOf(name).filter(({ extra }) => extra?.flags?.includes('fuzzy'));
    assert.deepEqual(
      marked.map(({ message }) => message),
      [],
    );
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

test('the words that a reader of Mongolian refused do not come back', () => {
  const refused = [
    { english: /\brestart/i, words: /дахин ас/i },
    { english: /\banyway\b/i, words: /албадан/i },
    { english: /^(?!.*\bphone\b).*\b(?:sleep|asleep|awake)/i, words: /(?<!\p{L})унт(?!а?р)/iu },
    { english: /\bnot pinned\b/i, words: /бэхлээгүй/i },
    { english: /background services/i, words: /арын үйлчилгээ/i },
    { english: /\btakes?\b/i, words: /орж болно/i },
    { english: /\b(?:tsynapse|Tailscale)\b/, words: /(?:tsynapse|Tailscale)-ийг/ },
    { english: /\bowner/i, words: /(?<!\p{L})эзэн/iu },
  ];
  const translated = androidTexts('values-mn');
  const ofTheHub = ['mongolian.json', 'mongolian-answers.json'].flatMap((name) => {
    const file = join(import.meta.dirname, '../../../server/internal/wording', name);
    return Object.entries(JSON.parse(readFileSync(file, 'utf8')));
  });
  const all = [
    ...textsOf('mn.po').map(({ message, translation }) => [message, translation]),
    ...[...androidTexts('values')].map(([key, text]) => [text, translated.get(key) ?? '']),
    ...ofTheHub,
  ];
  const wrong = all.filter(([message, translation]) =>
    refused.some(({ english, words }) => english.test(message) && words.test(translation)),
  );
  assert.deepEqual(wrong, []);
});
