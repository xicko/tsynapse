import assert from 'node:assert/strict';
import { globSync, readFileSync } from 'node:fs';
import { test } from 'node:test';

import { ids } from '../src/testing/every-answer/index.ts';
import { emptyAnswer, fullAnswer } from './all-pages/answers.mjs';
import { categories } from './all-pages/gallery.mjs';
import { leftOut, pages } from './all-pages/pages.mjs';
import { failed, only } from './all-pages/rules.mjs';

const app = new URL('../src/app/', import.meta.url).pathname;
const notFound = '/+not-found';

const routes = globSync('**/*.tsx', { cwd: app })
  .filter((file) => !file.endsWith('_layout.tsx'))
  .map((file) => `/${file.replace(/\.tsx$/, '')}`.replace(/\/\([^)]+\)/g, ''))
  .map((route) => route.replace(/\/index$/, '') || '/');

const parametersIn = (route) => route.split('[').length;
const routeOf = ({ path }) =>
  routes
    .filter((route) =>
      new RegExp(`^${route.replace(/\[[^\]]+\]/g, '[^/]+')}$`).test(path.split('?')[0]),
    )
    .toSorted((one, other) => parametersIn(one) - parametersIn(other))[0] ?? notFound;

const bodyOf = ({ body }) => JSON.parse(body);

test('every route of the app has a page in the list, or a reason why not', () => {
  const opened = new Set(pages.map(routeOf));
  const missing = routes.filter((route) => !opened.has(route) && !leftOut[route]);
  assert.deepEqual(missing, []);
  assert.deepEqual(
    Object.keys(leftOut).filter((route) => opened.has(route) || !routes.includes(route)),
    [],
  );
  assert.equal(new Set(pages.map(({ name }) => name)).size, pages.length);
});

test('a page stands at one address, and what shows it elsewhere is a link', () => {
  const src = `${app}../`;
  const sources = globSync('**/*.{ts,tsx}', { cwd: src })
    .filter((file) => !/\.test\.tsx?$/.test(file))
    .map((file) => ({ file, text: readFileSync(src + file, 'utf8') }));
  const pagesInRoutes = sources.flatMap(({ file, text }) =>
    Array.from(
      text.matchAll(/^export \{ (\w+) as default \} from '@\/(.+)';$/gm),
      ([, page, home]) => ({
        route: file,
        page,
        home: `${home}.tsx`,
      }),
    ),
  );
  assert.ok(pagesInRoutes.length > 20);
  const twice = pagesInRoutes.flatMap(({ route, page, home }) =>
    sources
      .filter(({ file, text }) => file !== route && file !== home && text.includes(`<${page}`))
      .map(({ file }) => `${page} is the page of ${route} and stands in ${file} too`),
  );
  assert.deepEqual(twice, []);
});

test('every category of the gallery is a page of the list', () => {
  const catalog = readFileSync(`${app}../features/gallery/catalog.ts`, 'utf8');
  const ids = Array.from(catalog.matchAll(/^ {4}id: '(\w+)',$/gm), ([, id]) => id);
  assert.deepEqual(ids, categories);
});

test('one thing is the one that was asked for', () => {
  assert.equal(bodyOf(fullAnswer({ path: '/devices/phone' })).id, 'phone');
  const worker = bodyOf(fullAnswer({ path: `/agent-sessions/${ids.worker}` }));
  assert.equal(worker.id, ids.worker);
});

test('a change is answered with what it changed', () => {
  const settings = bodyOf(fullAnswer({ path: '/settings', method: 'PATCH' }));
  assert.deepEqual(settings, bodyOf(fullAnswer({ path: '/settings' })));
});

test('an empty hub has no notes, but still the devices of the tailnet', () => {
  assert.deepEqual(bodyOf(emptyAnswer({ path: '/notes' })).items, []);
  assert.ok(bodyOf(emptyAnswer({ path: '/devices' })).items.length > 0);
});

test('a rule can meet one answer alone', () => {
  const rule = only('/devices/{deviceId}', failed);
  assert.equal(rule({ path: '/devices/phone', operation: '/devices/{deviceId}' }).status, 500);
  assert.equal(rule({ path: '/devices', operation: '/devices' }).status, 200);
});

test('what the contract does not have is not there', () => {
  assert.equal(fullAnswer({ path: '/nothing' }).status, 404);
});
