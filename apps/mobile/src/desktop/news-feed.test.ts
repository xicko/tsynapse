import { createFeed } from './news-feed';

type Item = { readonly id: string };

let stored: { readonly items: readonly Item[]; readonly nextCursor?: string } = { items: [] };
const list = jest.fn(() => Promise.resolve(stored));
const describeAll = jest.fn((items: readonly Item[]) => items.map(({ id }) => id));

function open() {
  return createFeed({ list, idOf: ({ id }: Item) => id, describe: describeAll });
}

const ids = (...names: string[]) => names.map((id) => ({ id }));

test('the first page is not news, and later only what was added is', async () => {
  const readNew = open();
  stored = { items: ids('b', 'a') };
  expect(await readNew()).toEqual([]);
  stored = { items: ids('d', 'c', 'b', 'a') };
  expect(await readNew()).toEqual(['d', 'c']);
  expect(await readNew()).toEqual([]);
});

test('an old item that moves up after a deletion is not news', async () => {
  const readNew = open();
  stored = { items: ids('d', 'c'), nextCursor: 'more' };
  await readNew();
  stored = { items: ids('e', 'b'), nextCursor: 'more' };
  expect(await readNew()).toEqual(['e']);
});

test('an upload that began early and ended late is news', async () => {
  const readNew = open();
  stored = { items: ids('d', 'b') };
  await readNew();
  stored = { items: ids('d', 'c', 'b') };
  expect(await readNew()).toEqual(['c']);
});

test('what could not be read or described stays news', async () => {
  const readNew = open();
  stored = { items: [] };
  await readNew();
  stored = { items: ids('a') };
  list.mockRejectedValueOnce(new Error('away'));
  await expect(readNew()).rejects.toThrow('away');
  describeAll.mockImplementationOnce(() => {
    throw new Error('no names');
  });
  await expect(readNew()).rejects.toThrow('no names');
  expect(await readNew()).toEqual(['a']);
});
