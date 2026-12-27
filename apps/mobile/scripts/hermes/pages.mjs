import { spawnSync } from 'node:child_process';
import { readFile } from 'node:fs/promises';
import { SourceMap } from 'node:module';
import { join } from 'node:path';

const patience = 120_000;
const mostPlaces = 5;
const place = /^ *at .*\((address at )?(.+):(\d+):(\d+)\)$/;
const upToTheLibrary = /^.*\/node_modules\/|^\//;
const loader = /\/metro-require\//;

const own = (name) => join(import.meta.dirname, name);

function placesIn(lines, { map, bundle }) {
  const places = lines.flatMap((line) => {
    const [, isAddress, file, row, column] = place.exec(line) ?? [];
    if (!file?.endsWith(bundle)) return [];
    const { originalSource, originalLine } = map.findEntry(
      Number(row) - 1,
      Number(column) - (isAddress ? 0 : 1),
    );
    if (!originalSource || loader.test(originalSource)) return [];
    return [`${originalSource.replace(upToTheLibrary, '')}:${originalLine + 1}`];
  });
  return [...new Set(places)].slice(0, mostPlaces);
}

function describe({ text, openedBy }, known) {
  const [message, ...lines] = text.split('\n');
  const [thrown, ...loadedFrom] = placesIn(lines, known);
  return [
    `${openedBy.join(', ')}: ${message}`,
    ...(thrown ? [`  thrown in ${thrown}`] : []),
    ...loadedFrom.map((file) => `  loaded from ${file}`),
  ].join('\n');
}

export async function loadPages({ engine, bundle, map, name = 'index.android.bundle' }) {
  const files = [own('surroundings.js'), own('note-modules.js'), bundle, own('load-pages.js')];
  const { status, stdout, stderr, error } = spawnSync(engine, files, {
    encoding: 'utf8',
    maxBuffer: Infinity,
    timeout: patience,
  });
  if (error) throw new Error(`Hermes did not come to its end: ${error.message}`);
  const { pages, modules, failures } =
    status === 0
      ? JSON.parse(stdout)
      : { failures: [{ text: stderr.trim(), openedBy: ['the start of the app'] }] };
  if (failures.length === 0) return { pages, modules, problems: [] };
  const known = { map: new SourceMap(JSON.parse(await readFile(map, 'utf8'))), bundle: name };
  return { pages, modules, problems: failures.map((failure) => describe(failure, known)) };
}
