import { posix } from 'node:path';

const pages = ['docs/security.md', 'docs/security-of-agents.md'];
const heading = /^#{2,3} (.+)$/;
const testName = /`(Test\w+)`/g;
const ownWord = (word) => word.toLowerCase().replace(/s$/, '');

const anchorOf = (title) =>
  title
    .toLowerCase()
    .replace(/[^\w\s-]/g, '')
    .replace(/\s/g, '-');

export function readSections(read) {
  return pages.flatMap((page) => {
    const sections = [];
    for (const line of read(page).split('\n')) {
      const [, title] = heading.exec(line) ?? [];
      if (title) {
        const words = title.split(/\W+/).map(ownWord);
        sections.push({ place: `${page}#${anchorOf(title)}`, words, tests: [] });
      } else sections.at(-1)?.tests.push(...[...line.matchAll(testName)].map(([, name]) => name));
    }
    return sections;
  });
}

export function openPromises(files, read) {
  const folderOf = new Map();
  for (const file of files.filter((path) => path.endsWith('_test.go'))) {
    for (const [, name] of read(file).matchAll(/^func (Test\w+)\(/gm)) {
      folderOf.set(name, posix.dirname(file));
    }
  }
  const sections = readSections(read);
  return (part, folders) =>
    sections
      .map(({ place, words, tests }) => ({
        place,
        held:
          tests.filter((test) => folders.includes(folderOf.get(test))).length +
          (words.includes(ownWord(part)) ? 1 : 0),
      }))
      .filter(({ held }) => held > 0)
      .sort((one, other) => other.held - one.held)
      .map(({ place }) => place);
}

export function promisesOfNoPart(parts, read) {
  const named = new Set(parts.flatMap(({ keep }) => keep));
  return readSections(read)
    .map(({ place }) => place)
    .filter((place) => !named.has(place));
}
