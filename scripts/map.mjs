import { readFileSync } from 'node:fs';
import { join, posix } from 'node:path';

import { trackedFiles } from './files.mjs';
import { decisionsOfNoPart } from './map/decisions.mjs';
import { findParts } from './map/parts.mjs';
import { promisesOfNoPart } from './map/promises.mjs';

const most = 12;
const searched = ['hub', 'routes', 'link', 'node', 'app', 'pages'];
const has = (text, word) => text.toLowerCase().includes(word);

function shorten(lines) {
  if (lines.length <= most) return lines;
  return [...lines.slice(0, most), `and ${lines.length - most} more`];
}

function tellPart(part, word) {
  const isWhole = has(part.name, word);
  const lines = [...searched, 'read', 'keep', 'why'].flatMap((row) => {
    const matching = isWhole ? [] : part[row].filter((line) => has(line, word));
    return shorten(matching.length > 0 ? matching : part[row]).map(
      (line, index) => `  ${(index === 0 ? row : '').padEnd(7)}${line}`,
    );
  });
  return [part.name, ...lines].join('\n');
}

function tellPaths(title, paths) {
  return paths.length > 0 ? [[title, ...shorten(paths).map((path) => `  ${path}`)].join('\n')] : [];
}

function tellAll(parts) {
  const last = (paths) => paths.map((path) => posix.basename(path)).join(', ') || '-';
  const table = [
    ['part', 'server/internal', 'server/internal/node', 'apps/mobile/src/features', 'pages'],
    ...parts.map(({ name, hub, node, app, pages }) => {
      const addresses = pages.slice(0, 3).map((page) => page.split('  ')[0]);
      return [name, last(hub), last(node), last(app.slice(0, 2)), addresses.join(' ')];
    }),
  ];
  const widths = table[0].map((_, column) => Math.max(...table.map((row) => row[column].length)));
  const lines = table.map((row) =>
    row
      .map((text, column) => text.padEnd(widths[column]))
      .join('  ')
      .trimEnd(),
  );
  return [...lines, '', 'pnpm map <word> shows the routes, folders, documents and decisions'].join(
    '\n',
  );
}

export function tellMap(files, root, word = '') {
  const parts = findParts(files, root);
  if (!word) return tellAll(parts);
  const wanted = word.toLowerCase();
  const found = parts.filter((part) =>
    [part.name, ...searched.flatMap((row) => part[row])].some((text) => has(text, wanted)),
  );
  const told = new Set(found.flatMap(({ hub, node, app }) => [...hub, ...node, ...app]));
  const folders = [...new Set(files.map((file) => posix.dirname(file)))].filter(
    (folder) => has(posix.basename(folder), wanted) && !told.has(folder),
  );
  const answer = [
    ...found.map((part) => tellPart(part, wanted)),
    ...tellPaths('other folders', folders.sort()),
  ];
  const named = files.filter((file) => has(posix.basename(file), wanted));
  return (answer.length > 0 ? answer : tellPaths('files', named)).join('\n\n');
}

export function tellTheRest(files, root) {
  const read = (file) => readFileSync(join(root, file), 'utf8');
  const parts = findParts(files, root);
  const places = promisesOfNoPart(parts, read);
  const pages = Map.groupBy(places, (place) => place.split('#')[0]);
  return [
    'promises of no part above, read the ones that your change touches',
    ...[...pages].map(
      ([page, those]) => `  ${page}  ${those.map((place) => place.slice(page.length)).join(' ')}`,
    ),
    '',
    'decisions of no part above, read them before you undo a choice',
    ...decisionsOfNoPart(parts, read).map((line) => `  ${line}`),
  ].join('\n');
}

if (import.meta.main) {
  const [word] = process.argv.slice(2);
  const [files, root] = [trackedFiles(), process.cwd()];
  const answer = tellMap(files, root, word);
  if (answer) console.log(word ? `${answer}\n\n${tellTheRest(files, root)}` : answer);
  else {
    console.error(`Nothing here is named "${word}". pnpm map without a word shows all parts.`);
    process.exitCode = 1;
  }
}
