import { globSync, readFileSync } from 'node:fs';
import { dirname, join, normalize } from 'node:path';

const imported = /(?:import|export) (?:type )?(\{[^}]*\}|\w+)(?:, \{[^}]*\})? from '([^']+)'/g;
const importedLater = /\bimport\('([^']+)'\)/g;
const declared = /^(?=(?:export )?(?:async )?(?:const|function) )/m;
const declaredName = /^(?:export )?(?:async )?(?:const|function) (\w+)/;
const address = /['`](\/[a-z][^'`\s]*)['`]/g;
const askedOfHub = /\bapi\.[A-Z]+\(\s*'[^']+'/g;

const wordsIn = (text) => new Set(text.match(/\w+/g));
const isComponent = (file) => file.endsWith('.tsx');

export function readSources(src) {
  const files = globSync('**/*.{ts,tsx}', { cwd: src }).filter(
    (file) => !/\.test\.|^testing\/|\/testing\//.test(file),
  );
  return new Map(files.map((file) => [file, readFileSync(join(src, file), 'utf8')]));
}

export function linksOf(sources, routeOf) {
  const fileOf = (from, name) => {
    const path = name.startsWith('@/') ? name.slice(2) : normalize(join(dirname(from), name));
    return [`${path}.tsx`, `${path}.ts`].find((file) => sources.has(file));
  };

  const partsOf = (file, name) => {
    const text = sources.get(file);
    if (isComponent(file)) return [text];
    return text.split(declared).filter((part) => part.match(declaredName)?.[1] === name);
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
    return partsOf(file, name).flatMap((part) => [
      ...Array.from(part.replaceAll(askedOfHub, '').matchAll(address), ([, path]) =>
        routeOf({ path }),
      ),
      ...usedBy(file, part).flatMap((used) => visit(used, seen)),
    ]);
  };
  return (file) => new Set(visit({ file }, new Set()));
}

export function stepsFrom(starts, linksOfRoute) {
  const steps = new Map(starts.map((route) => [route, 0]));
  for (const [route, before] of steps) {
    for (const next of linksOfRoute(route)) if (!steps.has(next)) steps.set(next, before + 1);
  }
  return steps;
}
