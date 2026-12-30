import { globSync, readFileSync } from 'node:fs';
import { dirname, join, normalize } from 'node:path';

const imported = /(?:import|export) (?:type )?(\{[^}]*\}|\w+)(?:, \{[^}]*\})? from '([^']+)'/g;
const importedLater = /\bimport\('([^']+)'\)/g;
const declared = /^(?=(?:export )?(?:async )?(?:const|function) )/m;
const declaredName = /^(?:export )?(?:async )?(?:const|function) (\w+)/;
const address = /['`](\/[a-z][^'`\s]*)['`]/g;
const askedOfHub = /\bapi\.[A-Z]+\(\s*'[^']+'/g;
const said = /\bt(?:`([^`]+)`|\(\{\s*message: '([^']+)')/g;
const rowWithPage = /\btitle=\{t`([^`]+)`\}[^<]*?['`](\/[a-z][^'`\s]*)['`]/g;
const pageWithTitle = /<Stack\.Screen\s+name="([^"]+)"(?:(?!<Stack\.Screen)[^])*/g;
const layout = 'app/(hub)/_layout.tsx';

const wordsIn = (text) => new Set(text.match(/\w+/g));
const isComponent = (file) => file.endsWith('.tsx');

export function readSources(src) {
  const files = globSync('**/*.{ts,tsx}', { cwd: src }).filter(
    (file) => !/\.test\.|^testing\/|\/testing\//.test(file),
  );
  return new Map(files.map((file) => [file, readFileSync(join(src, file), 'utf8')]));
}

function readerOf(sources) {
  const fileOf = (from, name) => {
    const path = name.startsWith('@/') ? name.slice(2) : normalize(join(dirname(from), name));
    return [`${path}.tsx`, `${path}.ts`].find((file) => sources.has(file));
  };

  const partsOf = (file, name) => {
    const text = sources.get(file);
    if (isComponent(file)) return [text];
    const passedOn = Array.from(text.matchAll(imported))
      .filter(([line, names]) => line.startsWith('export') && wordsIn(names).has(name))
      .map(([line]) => line);
    return [
      ...passedOn,
      ...text.split(declared).filter((part) => part.match(declaredName)?.[1] === name),
    ];
  };

  const usedBy = (file, part) => {
    const words = wordsIn(part);
    const text = sources.get(file);
    const elsewhere = Array.from(text.matchAll(imported)).flatMap(([, names, from]) =>
      Array.from(wordsIn(names))
        .filter((name) => words.has(name))
        .map((name) => ({ file: fileOf(file, from), name })),
    );
    const later = Array.from(part.matchAll(importedLater), ([, from]) => ({
      file: fileOf(file, from),
    }));
    const beside = isComponent(file) ? [] : Array.from(words, (name) => ({ file, name }));
    return [...elsewhere, ...later, ...beside].filter((used) => used.file);
  };

  const visit = ({ file, name }, seen) => {
    const key = isComponent(file) ? file : `${file} ${name}`;
    if (seen.has(key)) return [];
    seen.add(key);
    return partsOf(file, name).flatMap((part) => [part, ...reachedFrom(file, part, seen)]);
  };
  const reachedFrom = (file, part, seen = new Set()) =>
    usedBy(file, part).flatMap((used) => visit(used, seen));

  return { partsBehind: (file) => visit({ file }, new Set()), reachedFrom };
}

export function linksOf(sources, routeOf) {
  const { partsBehind } = readerOf(sources);
  return (file) =>
    new Set(
      partsBehind(file).flatMap((part) =>
        Array.from(part.replaceAll(askedOfHub, '').matchAll(address), ([, path]) =>
          routeOf({ path }),
        ),
      ),
    );
}

const textsIn = (parts) =>
  parts.flatMap((part) =>
    Array.from(part.matchAll(said), ([, text, withContext]) => text ?? withContext),
  );

export function namesOnPages(sources, routeOf) {
  const { partsBehind, reachedFrom } = readerOf(sources);
  const linksIn = linksOf(sources, routeOf);
  const titles = Array.from(sources.get(layout).matchAll(pageWithTitle), ([screen, name]) => ({
    route: `/${name.replace(/\/index$/, '')}`,
    names: textsIn([screen, ...reachedFrom(layout, screen)]),
  }));
  const known = new Map();
  const read = (file) => {
    const parts = partsBehind(file);
    const links = linksIn(file);
    return new Map([
      ...textsIn(parts).map((name) => [name, undefined]),
      ...titles
        .filter(({ route }) => links.has(route))
        .flatMap(({ route, names }) => names.map((name) => [name, route])),
      ...parts.flatMap((part) =>
        Array.from(part.matchAll(rowWithPage), ([, name, path]) => [name, routeOf({ path })]),
      ),
    ]);
  };
  return (file) => {
    if (!known.has(file)) known.set(file, read(file));
    return known.get(file);
  };
}

export function brokenStep(way, start, namesOf) {
  const between = way.match(/^(?:, then |, | > )/)[0];
  let page = start;
  let rest = way;
  while (rest.startsWith(between)) {
    rest = rest.slice(between.length);
    const names = namesOf(page);
    const [name] = Array.from(names.keys())
      .filter((known) => rest.startsWith(known) && !/^\w/.test(rest.slice(known.length)))
      .toSorted((one, other) => other.length - one.length);
    if (name === undefined) return `${page} has no "${rest.slice(0, 40)}"`;
    page = names.get(name) ?? page;
    rest = rest.slice(name.length);
  }
  return undefined;
}

export function stepsFrom(starts, linksOfRoute) {
  const steps = new Map(starts.map((route) => [route, 0]));
  for (const [route, before] of steps) {
    for (const next of linksOfRoute(route)) if (!steps.has(next)) steps.set(next, before + 1);
  }
  return steps;
}
