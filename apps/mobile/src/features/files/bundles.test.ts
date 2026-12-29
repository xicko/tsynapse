import { bundlesInPlace, bundlesOf, keysOf } from './bundles';
import type { ChosenFile } from './on-device/types';

const chosen = (name: string, folder?: string): ChosenFile => ({
  name,
  folder,
  mediaType: undefined,
  sizeBytes: 10,
  keep: () => Promise.resolve(),
  discard: () => undefined,
});

const shape = (files: readonly ChosenFile[]) =>
  bundlesOf(files).map(({ group, files: inside }) => ({
    name: group?.name,
    count: group?.count,
    sizeBytes: group?.sizeBytes,
    places: inside.map(({ file, folder }) => [folder, file.name].filter(Boolean).join('/')),
  }));

test('up to 3 files stay single ones, and 4 are one entry', () => {
  const four = ['a.jpg', 'b.jpg', 'c.jpg', 'd.jpg'].map((name) => chosen(name));
  expect(shape(four.slice(0, 3))).toEqual([{ places: ['a.jpg', 'b.jpg', 'c.jpg'] }]);
  expect(shape(four)).toEqual([
    {
      name: 'a.jpg and 3 more',
      count: 4,
      sizeBytes: 40,
      places: ['a.jpg', 'b.jpg', 'c.jpg', 'd.jpg'],
    },
  ]);
});

test('each folder is an entry of its own, also with one file', () => {
  const files = [
    chosen('a.jpg', 'Trip'),
    chosen('note.txt'),
    chosen('b.jpg', 'Trip/day one/sea'),
    chosen('song.mp3', 'Music'),
  ];
  expect(shape(files)).toEqual([
    { places: ['note.txt'] },
    { name: 'Trip', count: 2, sizeBytes: 20, places: ['a.jpg', 'day one/sea/b.jpg'] },
    { name: 'Music', count: 1, sizeBytes: 10, places: ['song.mp3'] },
  ]);
  const keys = bundlesOf(files).flatMap(({ group }) => group?.key ?? []);
  expect(new Set(keys).size).toBe(2);
  for (const key of keys) expect(key).toMatch(/^[\w-]{8,64}$/);
});

test('the name of a group is never too long for the hub', () => {
  const files = Array.from({ length: 4 }, () => chosen('😀'.repeat(250)));
  const [name = ''] = shape(files).map((bundle) => bundle.name);
  expect(Array.from(name)).toHaveLength(255);
  expect(name).toMatch(/😀 and 3 more$/u);
});

test('files for a folder stay single ones, and each has a key before it is sent', () => {
  const loose = ['a', 'b', 'c', 'd', 'e'].map((name) => chosen(name));
  const [first, trip] = bundlesInPlace([...loose, chosen('f', 'Trip')]);
  expect(first?.group).toBeUndefined();
  expect(first?.files.map(({ file }) => file.name)).toEqual(['a', 'b', 'c', 'd', 'e']);
  const keys = keysOf([first, trip].flatMap((bundle) => bundle ?? []));
  expect(keys).toEqual([...(first?.files.map(({ key }) => key) ?? []), trip?.group?.key]);
  expect(new Set(keys).size).toBe(6);
  for (const key of keys) expect(key).toMatch(/^[\w-]{8,64}$/);
  expect(bundlesInPlace([])).toEqual([]);
});
