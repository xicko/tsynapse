import { readFileSync } from 'node:fs';
import { join, posix } from 'node:path';

import { findDecisions } from './decisions.mjs';
import { openPromises } from './promises.mjs';

const hubFolder = 'server/internal';
const nodeFolder = 'server/internal/node';
const appFolder = 'apps/mobile/src';
const pageFolder = 'apps/mobile/src/app';
const ofTests = /(_test\.go|\.test\.tsx?)$|\/testing\//;
const oneWord = (word) => word.toLowerCase().replace(/s$/, '');

function countInto(counts, key, amount = 1) {
  counts.set(key, (counts.get(key) ?? 0) + amount);
}

const mostFirst = (counts) => [...counts].sort((a, b) => b[1] - a[1]).map(([key]) => key);

function readRoutes(read) {
  const { paths } = JSON.parse(read('packages/api/openapi.json'));
  return Object.entries(paths).flatMap(([path, ways]) =>
    Object.entries(ways)
      .filter(([, operation]) => operation.operationId)
      .map(([way, { operationId, tags }]) => ({
        id: operationId,
        part: tags[0],
        name: `${way.toUpperCase()} ${path.replace('/api/v1', '')}`,
      })),
  );
}

function readMessages(files, read) {
  const names = new Map();
  for (const file of files.filter((path) => path.startsWith(`${hubFolder}/nodelink/`))) {
    for (const [, name, message] of read(file).matchAll(/\b(Method\w+)\s*= "([\w.]+)"/g)) {
      names.set(name, message);
    }
  }
  return names;
}

function findHubFolders(files, read, routes) {
  const partOf = new Map(routes.map(({ id, part }) => [id, part]));
  const found = new Map();
  for (const file of files.filter((path) => path.startsWith(`${hubFolder}/`))) {
    for (const [, id] of read(file).matchAll(/Operation\(\s*"([^"]+)"/g)) {
      if (!partOf.has(id)) continue;
      const folders =
        found.get(partOf.get(id)) ?? found.set(partOf.get(id), new Map()).get(partOf.get(id));
      countInto(folders, posix.dirname(file));
    }
  }
  return found;
}

function findMessages(files, read, names) {
  const found = new Map();
  for (const file of files.filter((path) => path.startsWith(`${hubFolder}/`))) {
    const folder = posix.dirname(file);
    for (const [, name] of read(file).matchAll(/\bnodelink\.(Method\w+)/g)) {
      if (!names.has(name)) continue;
      (found.get(folder) ?? found.set(folder, new Set()).get(folder)).add(names.get(name));
    }
  }
  return found;
}

function findCalls(files, read, routes) {
  const partOf = new Map(routes.map(({ name, part }) => [name, part]));
  const found = new Map();
  for (const file of files.filter((path) => path.startsWith(`${appFolder}/`))) {
    const folder = file.split('/').slice(0, file.startsWith(`${appFolder}/features/`) ? 5 : 4);
    for (const [, way, path] of read(file).matchAll(
      /\.(GET|POST|PUT|PATCH|DELETE)\(\s*'(\/[^']+)'/g,
    )) {
      const part = partOf.get(`${way} ${path}`);
      if (!part) continue;
      countInto(found.get(part) ?? found.set(part, new Map()).get(part), folder.join('/'));
    }
  }
  return found;
}

function readFeatures(files, read) {
  const found = new Map();
  for (const file of files.filter((path) => path.startsWith(`${appFolder}/`))) {
    const used = [...read(file).matchAll(/from '@\/features\/([^/']+)/g)].map(([, name]) => name);
    if (used.length > 0) found.set(file, new Set(used));
  }
  return found;
}

function addressOf(file) {
  const address = file.slice(pageFolder.length, -'.tsx'.length).replace(/\/\([^)]*\)/g, '');
  return address.replace(/\/index$/, '') || '/';
}

function findPages(features, folder) {
  const name = posix.basename(folder);
  const users = [...features].filter(([, used]) => used.has(name)).map(([file]) => file);
  const pagesOf = (paths) =>
    paths.filter((path) => path.startsWith(`${pageFolder}/`) && !/_layout|\+/.test(path));
  const own = pagesOf(users);
  const others = users.map((file) => /\/features\/([^/]+)\//.exec(file)?.[1]).filter(Boolean);
  const around = [...features]
    .filter(([, used]) => others.some((other) => used.has(other)))
    .map(([file]) => file);
  const chosen = own.length > 0 ? own : pagesOf(around);
  return chosen.map((file) => `${addressOf(file)}  ${file}`);
}

function readDocuments(read) {
  const rows = read('docs/architecture.md').matchAll(/^\| \[[^\]]+\]\(([^)]+)\) \| (.+) \|$/gm);
  return [...rows].map(([, path, about]) => ({
    file: posix.join('docs', path),
    words: new Set(`${posix.basename(path, '.md')} ${about}`.split(/[^\w]+/).map(oneWord)),
  }));
}

export function findParts(files, root) {
  const read = (file) => readFileSync(join(root, file), 'utf8');
  const sources = files.filter((file) => /\.(go|tsx?)$/.test(file) && !ofTests.test(file));
  const routes = readRoutes(read);
  const names = readMessages(sources, read);
  const hubFolders = findHubFolders(sources, read, routes);
  const messages = findMessages(sources, read, names);
  const calls = findCalls(sources, read, routes);
  const features = readFeatures(sources, read);
  const documents = readDocuments(read);
  const promisesIn = openPromises(files, read);
  const isOfNode = (folder) => `${folder}/`.startsWith(`${nodeFolder}/`);
  const nodeFolders = new Set(sources.map((file) => posix.dirname(file)).filter(isOfNode));
  return [...new Set(routes.map(({ part }) => part))].sort().map((name) => {
    const hub = mostFirst(hubFolders.get(name) ?? []);
    const link = new Set(hub.flatMap((folder) => [...(messages.get(folder) ?? [])]));
    const app = mostFirst(calls.get(name) ?? []);
    const words = [name, ...hub.map((folder) => posix.basename(folder))].map(oneWord);
    const reading = documents
      .filter((one) => words.some((word) => one.words.has(word)))
      .map(({ file }) => file);
    const node = new Map();
    for (const folder of nodeFolders) {
      const shared = [...(messages.get(folder) ?? [])].filter((message) => link.has(message));
      const isNamedSo = words.includes(oneWord(posix.basename(folder)));
      if (shared.length > 0 || isNamedSo) node.set(folder, shared.length);
    }
    return {
      name,
      hub,
      routes: routes.filter(({ part }) => part === name).map((route) => route.name),
      link: [...link].sort(),
      node: mostFirst(node),
      app,
      pages: app.length > 0 ? findPages(features, app[0]) : [],
      read: reading,
      keep: promisesIn(name, [...hub, ...mostFirst(node)]),
      why: findDecisions(reading, read),
    };
  });
}
