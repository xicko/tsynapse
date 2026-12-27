import { carriesFiles, readDrop, readFolder, type NamedFile } from './dropped-files';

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
const placesIn = (files: readonly NamedFile[]) =>
  files.map(({ name, folder }) => [folder, name].filter(Boolean).join('/'));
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

test('keeps the folder of each file, also when two have the same name', async () => {
  const folder = dropped('app', { one: { 'index.ts': 'file' }, two: { 'index.ts': 'file' } });
  const { files } = await readDrop({ items: [folder, dropped('readme.md')] });
  expect(placesIn(files)).toEqual(['readme.md', 'app/one/index.ts', 'app/two/index.ts']);
});

test('reads a folder that comes in parts, and refuses one that is too large', async () => {
  const some = await readDrop({ items: [dropped('trip', many(250))] });
  expect(some.files).toHaveLength(250);
  const { files, problem } = await readDrop({ items: [dropped('a'), dropped('trip', many(500))] });
  expect(namesIn(files)).toEqual(['a']);
  expect(problem).toMatch(/^Up to 500 files can be sent together, and these are 501\./);
});

test('counts what is too much, up to a point', async () => {
  const large = await readDrop({
    items: [dropped('a'), dropped('trip', { day: many(700), night: many(600) })],
  });
  expect(large.problem).toMatch(/these are 1,301\./);
  const larger = await readDrop({ items: [dropped('trip', many(10_001))] });
  expect(larger.problem).toMatch(/these are more than 10,000\./);
  const single = await readDrop({ items: Array.from({ length: 502 }, () => dropped('a')) });
  expect(single.files).toEqual([]);
  expect(single.problem).toMatch(/these are 502\./);
});

test('says when there is nothing to send', async () => {
  const { files, problem } = await readDrop({ items: [dropped('empty', {})] });
  expect(files).toEqual([]);
  expect(problem).toBe('There is no file in this folder.');
});

test('reads a folder that was chosen', () => {
  const at = (path: string) => ({ name: path.split('/').at(-1), webkitRelativePath: path }) as File;
  const { files } = readFolder([at('trip/a.jpg'), at('trip/.DS_Store'), at('trip/day/b.jpg')]);
  expect(placesIn(files)).toEqual(['trip/a.jpg', 'trip/day/b.jpg']);
  expect(readFolder([at('trip/.DS_Store')]).problem).toBe('There is no file in this folder.');
  const tooMany = readFolder(Array.from({ length: 501 }, (_, place) => at(`trip/${place}`)));
  expect(tooMany.files).toEqual([]);
  expect(tooMany.problem).toMatch(/these are 501\./);
});
