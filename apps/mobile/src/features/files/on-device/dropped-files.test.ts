import { carriesFiles, readDrop } from './dropped-files';

type Tree = { readonly [name: string]: Tree | 'file' };

const partSize = 100;
const fileNamed = (name: string) => ({ name }) as File;

function entryOf(name: string, tree: Tree | 'file', parent = ''): FileSystemEntry {
  const fullPath = `${parent}/${name}`;
  if (tree === 'file') {
    const file = (found: (file: File) => void) => found(fileNamed(name));
    return { name, fullPath, isFile: true, isDirectory: false, file } as never;
  }
  const createReader = () => {
    const inside = Object.entries(tree).map(([child, below]) => entryOf(child, below, fullPath));
    return {
      readEntries: (some: (entries: FileSystemEntry[]) => void) => some(inside.splice(0, partSize)),
    };
  };
  return { name, fullPath, isFile: false, isDirectory: true, createReader } as never;
}

const dropped = (name: string, tree: Tree | 'file' = 'file') => ({
  kind: 'file',
  getAsFile: () => fileNamed(name),
  webkitGetAsEntry: () => entryOf(name, tree),
});
const text = { kind: 'string', getAsFile: () => null, webkitGetAsEntry: () => null };
const namesIn = (files: readonly { readonly name: string }[]) => files.map(({ name }) => name);
const many = (count: number): Tree =>
  Object.fromEntries(Array.from({ length: count }, (_, place) => [`${place}.jpg`, 'file']));

test('only a drag with files is one', () => {
  expect(carriesFiles({ types: ['Files'] })).toBe(true);
  expect(carriesFiles({ types: ['text/plain', 'text/uri-list'] })).toBe(false);
  expect(carriesFiles(null)).toBe(false);
});

test('takes the files, those in folders too, and leaves out dragged text', async () => {
  const folder = dropped('trip', {
    'a.jpg': 'file',
    '.DS_Store': 'file',
    day: { 'b.jpg': 'file' },
  });
  const { files, problem } = await readDrop({ items: [dropped('photo.jpg'), folder, text] });
  expect(namesIn(files)).toEqual(['photo.jpg', 'a.jpg', 'b.jpg']);
  expect(problem).toBeUndefined();
});

test('names files after their folders when two have the same name', async () => {
  const folder = dropped('app', { one: { 'index.ts': 'file' }, two: { 'index.ts': 'file' } });
  const { files } = await readDrop({ items: [folder, dropped('readme.md')] });
  expect(namesIn(files)).toEqual(['readme.md', 'app - one - index.ts', 'app - two - index.ts']);
});

test('reads a folder that comes in parts, and refuses one that is too large', async () => {
  const some = await readDrop({ items: [dropped('trip', many(250))] });
  expect(some.files).toHaveLength(250);
  const { files, problem } = await readDrop({ items: [dropped('a'), dropped('trip', many(500))] });
  expect(namesIn(files)).toEqual(['a']);
  expect(problem).toMatch(/^Up to 500 files/);
});

test('says when there is nothing to send', async () => {
  const { files, problem } = await readDrop({ items: [dropped('empty', {})] });
  expect(files).toEqual([]);
  expect(problem).toBe('There is no file in this folder.');
});
