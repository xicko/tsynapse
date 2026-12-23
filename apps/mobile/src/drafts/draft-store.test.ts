import { storage } from '@/storage/storage';

import { savedDrafts, useDraftStore } from './draft-store';

const day = 24 * 60 * 60 * 1_000;
const { write, forget } = useDraftStore.getState();

afterEach(() => jest.useRealTimers());

test('a draft is there after a restart until it is forgotten', () => {
  write('note', 'Milk\nand eggs');
  write('agent/1', '');
  expect(savedDrafts()).toEqual({ note: 'Milk\nand eggs', 'agent/1': '' });
  forget('note');
  expect(savedDrafts()).toEqual({ 'agent/1': '' });
});

test('only the 50 newest of the last 30 days are kept', () => {
  jest.useFakeTimers({ now: Date.now() - 31 * day });
  write('old', 'text');
  jest.setSystemTime(Date.now() + 31 * day);
  for (let number = 0; number < 52; number += 1) {
    jest.setSystemTime(Date.now() + 1_000);
    write(`${number}`, 'text');
  }
  const kept = Object.keys(savedDrafts());
  expect(kept).toHaveLength(50);
  expect(kept).not.toEqual(expect.arrayContaining(['old']));
  expect(kept).toEqual(expect.arrayContaining(['2', '51']));
  expect(storage.getAllKeys()).toHaveLength(50);
});

test('a damaged draft is dropped', () => {
  storage.set('draft/note', '{"text":3}');
  storage.set('draft/other', '{');
  expect(savedDrafts()).toEqual({});
  expect(storage.getAllKeys()).toEqual([]);
});
