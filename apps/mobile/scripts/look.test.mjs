import assert from 'node:assert/strict';
import { test } from 'node:test';

import { readWishes } from './look/wishes.mjs';

const namesOf = (...args) => readWishes(args).views.map(({ name }) => name);

test('a page by its name is seen on both sizes in both themes', () => {
  const { page, steps } = readWishes(['tags']);
  assert.equal(page.path, '/settings/tags');
  assert.deepEqual(steps, []);
  assert.deepEqual(namesOf('tags'), [
    'phone-light-usual',
    'phone-dark-usual',
    'window-light-usual',
    'window-dark-usual',
  ]);
});

test('sizes, themes and states can be chosen', () => {
  const args = ['tags', '--size', '768x1024', '--theme', 'dark', '--data', 'empty,failed'];
  assert.deepEqual(namesOf(...args), ['768x1024-dark-empty', '768x1024-dark-failed']);
  const [empty, failed] = readWishes(args).views;
  assert.deepEqual(empty.size, { width: 768, height: 1024 });
  assert.deepEqual([empty.mayFail, failed.mayFail], [false, true]);
});

test('a page is seen in English unless another language is named', () => {
  assert.equal(readWishes(['tags']).views[0].language, 'en');
  const { views } = readWishes([
    'tags',
    '--size',
    'phone',
    '--theme',
    'dark',
    '--language',
    'en,mn',
  ]);
  assert.deepEqual(
    views.map(({ name, language }) => [name, language]),
    [
      ['phone-dark-usual', 'en'],
      ['phone-dark-usual-mn', 'mn'],
    ],
  );
});

test('what is pressed and typed keeps its order', () => {
  const { page, steps } = readWishes([
    'tags',
    '--press',
    'New tag',
    '--type',
    'Desk',
    '--press',
    'Save',
  ]);
  assert.deepEqual(steps, [
    { does: 'press', text: 'New tag' },
    { does: 'type', text: 'Desk' },
    { does: 'press', text: 'Save' },
  ]);
  assert.equal(page.name, 'tags-new-tag-save');
});

test('the menu of a row is a step like a press', () => {
  const { page, steps } = readWishes(['folder', '--menu', 'Photos', '--press', 'Copy']);
  assert.deepEqual(steps, [
    { does: 'menu', text: 'Photos' },
    { does: 'press', text: 'Copy' },
  ]);
  assert.equal(page.name, 'folder-photos-copy');
});

test('an address works without a name', () => {
  assert.equal(readWishes(['/settings/tags']).page.name, 'tags');
  const { page } = readWishes(['/devices/phone?tab=files']);
  assert.deepEqual(page, { name: 'devices-phone-tab-files', path: '/devices/phone?tab=files' });
});

test('a wrong word is answered with the right ones', () => {
  assert.equal(readWishes([]), undefined);
  assert.throws(() => readWishes(['tag']), /no page "tag"\. "pnpm look" names all of them/);
  assert.throws(() => readWishes(['tags', '--size', 'big']), /no size "big", only phone, window/);
  assert.throws(() => readWishes(['tags', '--data', 'none']), /only usual, empty, loading/);
});
