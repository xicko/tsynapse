import assert from 'node:assert/strict';
import { globSync, readFileSync } from 'node:fs';
import { test } from 'node:test';

import { ids } from '../src/testing/every-answer/index.ts';
import { emptyAnswer, fullAnswer } from './all-pages/answers.mjs';
import { categories } from './all-pages/gallery.mjs';
import { leftOut, onlyFromOutside, pages } from './all-pages/pages.mjs';
import { failed, only } from './all-pages/rules.mjs';
import { brokenStep, linksOf, namesOnPages, readSources, stepsFrom } from './all-pages/ways.mjs';

const app = new URL('../src/app/', import.meta.url).pathname;
const repository = new URL('../../../', import.meta.url).pathname;
const notFound = '/+not-found';

const fileOfRoute = new Map(
  globSync('**/*.tsx', { cwd: app })
    .filter((file) => !file.endsWith('_layout.tsx'))
    .map((file) => {
      const path = `/${file.replace(/\.tsx$/, '')}`.replace(/\/\([^)]+\)/g, '');
      return [path.replace(/\/index$/, '') || '/', `app/${file}`];
    }),
);
const routes = Array.from(fileOfRoute.keys());
const sources = readSources(`${app}../`);

const parametersIn = (route) => route.split('[').length;
const routeOf = ({ path }) =>
  routes
    .filter((route) =>
      new RegExp(`^${route.replace(/\[[^\]]+\]/g, '[^/]+')}$`).test(path.split('?')[0]),
    )
    .toSorted((one, other) => parametersIn(one) - parametersIn(other))[0] ?? notFound;

const changedElsewhere = {
  agentPolicies: ['the start of an agent offers to keep what was chosen there'],
  agentPolicyExceptions: [
    'a computer that is gone has no page, so the list forgets its choice',
    'a new computer takes the choice of another one over',
  ],
};

const wayInAText = /(?<!System )\bSettings((?:, | > )[^`\n]+)/g;
const wayInADocument = /(?<!System )\bSettings( > [^\n]+)/g;
const toldOutside = [
  '*.md',
  '.github/**/*.{md,yml}',
  'install.sh',
  'docs/**/*.md',
  'server/**/*.go',
  'apps/desktop/src-tauri/src/**/*.rs',
];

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
  const pagesInRoutes = Array.from(sources).flatMap(([file, text]) =>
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
    Array.from(sources)
      .filter(([file, text]) => file !== route && file !== home && text.includes(`<${page}`))
      .map(([file]) => `${page} is the page of ${route} and stands in ${file} too`),
  );
  assert.deepEqual(twice, []);
});

test('every page is at most two steps from the bar or from the settings', () => {
  const linksIn = linksOf(sources, routeOf);
  const places = routes.filter((route) => fileOfRoute.get(route).includes('/(tabs)/'));
  assert.ok(places.length > 5);
  const steps = stepsFrom([...places, '/settings'], (route) => linksIn(fileOfRoute.get(route)));
  const reasons = { ...leftOut, ...onlyFromOutside, [notFound]: 'is no page' };
  const tooFar = routes.filter((route) => !reasons[route] && !(steps.get(route) <= 2));
  assert.deepEqual(tooFar, []);
  assert.deepEqual(
    Object.keys(onlyFromOutside).filter((route) => steps.has(route)),
    [],
  );
});

test('a text that says the way to a setting names the pages as they are', () => {
  const waysIn = (file, text, pattern) =>
    Array.from(text.matchAll(pattern), ([, way]) => ({ file, way }));
  const ways = [
    ...Array.from(sources).flatMap(([file, text]) =>
      waysIn(file, text.match(/\bt`[^`]*`/g)?.join('\n') ?? '', wayInAText),
    ),
    ...globSync(toldOutside, { cwd: repository }).flatMap((file) =>
      waysIn(file, readFileSync(`${repository}${file}`, 'utf8'), wayInADocument),
    ),
  ];
  assert.ok(ways.length > 20);
  const namesOf = namesOnPages(sources, routeOf);
  const wrong = ways.flatMap(({ file, way }) => {
    const step = brokenStep(way, '/settings', (route) => namesOf(fileOfRoute.get(route)));
    return step ? [`${file}: ${step}`] : [];
  });
  assert.deepEqual(wrong, []);
});

test('a setting of the hub is changed on one page', () => {
  const change = sources.get('features/settings/settings-change.ts');
  const settings = Array.from(change.matchAll(/^ {2}\| '(\w+)'$/gm), ([, setting]) => setting);
  assert.ok(settings.length > 10);
  const placesOf = (setting) => {
    const changes = new RegExp(`\\b(?:save|mutate|onChange)\\(\\{\\s*${setting}\\b`);
    return Array.from(sources).flatMap(([file, text]) => (changes.test(text) ? [file] : []));
  };
  const found = Object.fromEntries(settings.map((setting) => [setting, placesOf(setting)]));
  const wrong = Object.entries(found).filter(
    ([setting, files]) => files.length !== 1 && !changedElsewhere[setting],
  );
  assert.deepEqual(wrong, []);
  assert.deepEqual(
    Object.keys(changedElsewhere).filter(
      (setting) => found[setting]?.length !== changedElsewhere[setting].length + 1,
    ),
    [],
  );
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
