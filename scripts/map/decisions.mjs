import { posix } from 'node:path';

import { anchorOf } from './anchors.mjs';

const index = 'docs/decisions.md';
const row = /^\| \[[^\]]+\]\(([^)]+)\) \|/gm;
const heading = /^## (.+)$/gm;
const link = /\]\((?:\.\.\/)?(decisions\/[\w-]+\.md)(#[\w-]+)?\)/g;

const tell = (page, sections) => [page, [...sections].join(' ')].join('  ').trimEnd();

const sectionsOf = (read, page) =>
  Array.from(read(page).matchAll(heading), ([, title]) => `#${anchorOf(title)}`);

export function findDecisions(documents, read) {
  const chosen = new Map();
  for (const document of documents) {
    for (const [, path, section] of read(document).matchAll(link)) {
      const page = posix.join('docs', path);
      const sections = section ? [section] : sectionsOf(read, page);
      chosen.set(page, new Set([...(chosen.get(page) ?? []), ...sections]));
    }
  }
  return Array.from(chosen, ([page, sections]) => tell(page, sections));
}

export function decisionsOfNoPart(parts, read) {
  const named = new Set(parts.flatMap(({ why }) => why.map((line) => line.split('  ')[0])));
  return Array.from(read(index).matchAll(row), ([, path]) => posix.join('docs', path))
    .filter((page) => !named.has(page))
    .map((page) => tell(page, sectionsOf(read, page)));
}
