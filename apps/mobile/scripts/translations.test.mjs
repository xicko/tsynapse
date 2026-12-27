import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { formatter } from '@lingui/format-po';
import { compileMessage } from '@lingui/message-utils/compileMessage';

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

for (const name of catalogs) {
  test(`each translation in ${name} has the values of its English text`, () => {
    const texts = Object.values(
      formatter().parse(readFileSync(join(folder, name), 'utf8'), {
        locale: name.slice(0, -'.po'.length),
        sourceLocale: 'en',
        filename: name,
      }),
    );
    const translated = texts.filter(({ translation }) => translation);
    assert.ok(translated.length > 0);
    for (const { message, translation } of translated) {
      assert.deepEqual(valuesOf(translation), valuesOf(message), message);
    }
  });
}
