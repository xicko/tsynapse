import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { formatter } from '@lingui/format-po';
import { JSDOM } from 'jsdom';

const from = (path) => readFileSync(join(import.meta.dirname, '..', path), 'utf8');
const html = from('public/index.html');
const texts = Object.values(
  formatter().parse(from('src/language/mn.po'), {
    locale: 'mn',
    sourceLocale: 'en',
    filename: 'mn.po',
  }),
);

function openPage(before) {
  const { window } = new JSDOM(html, {
    runScripts: 'dangerously',
    url: 'https://hub.test/devices',
    beforeParse: before,
  });
  return window;
}

const wordsOf = ({ document }) =>
  Array.from(document.querySelectorAll('#opening [data-mn]'), (one) => one.textContent.trim());

test('the first words are those of the app, in both languages', () => {
  const english = wordsOf(openPage());
  const mongolian = wordsOf(
    openPage((window) => window.localStorage.setItem('tsynapse\\language', 'mn')),
  );
  assert.equal(english.length, 3);
  for (const [index, message] of english.entries()) {
    const known = texts.find((text) => text.message === message);
    assert.equal(known?.translation, mongolian[index], message);
  }
});

test('a script that does not come leaves a way to try again', () => {
  const window = openPage();
  const { document } = window;
  const [loading, failed] = document.querySelectorAll('#opening p');
  const button = document.querySelector('#opening button');
  assert.deepEqual([loading.hidden, failed.hidden, button.hidden], [false, true, true]);

  const script = document.body.appendChild(document.createElement('script'));
  script.dispatchEvent(new window.Event('error'));
  assert.deepEqual([loading.hidden, failed.hidden, button.hidden], [true, false, false]);
});
