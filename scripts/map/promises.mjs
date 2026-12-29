import { posix } from 'node:path';

const pages = ['docs/security.md', 'docs/security-of-agents.md'];
const heading = /^#{2,3} (.+)$/;
const testName = /`(Test\w+)`/g;

const anchorOf = (title) =>
  title
    .toLowerCase()
    .replace(/[^\w\s-]/g, '')
    .replace(/\s/g, '-');

function readSections(read) {
  return pages.flatMap((page) => {
    const sections = [];
    for (const line of read(page).split('\n')) {
      const [, title] = heading.exec(line) ?? [];
      if (title) sections.push({ place: `${page}#${anchorOf(title)}`, tests: [] });
      else sections.at(-1)?.tests.push(...[...line.matchAll(testName)].map(([, name]) => name));
    }
    return sections.filter(({ tests }) => tests.length > 0);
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
  return (folders) =>
    sections
      .map(({ place, tests }) => ({
        place,
        held: tests.filter((test) => folders.includes(folderOf.get(test))).length,
      }))
      .filter(({ held }) => held > 0)
      .sort((one, other) => other.held - one.held)
      .map(({ place }) => place);
}
