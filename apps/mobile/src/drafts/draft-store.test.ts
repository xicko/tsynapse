import { storage } from '@/storage/storage';

import { savedDrafts, useDraftStore } from './draft-store';

const day = 24 * 60 * 60 * 1_000;
const { write, forget, keyFor, keepKey } = useDraftStore.getState();

afterEach(() => jest.useRealTimers());

test('a draft is there after a restart until it is forgotten', () => {
  write('note', 'Milk\nand eggs');
  write('agent/1', '');
  expect(savedDrafts()).toEqual({ note: 'Milk\nand eggs', 'agent/1': '' });
  forget('note');
  expect(savedDrafts()).toEqual({ 'agent/1': '' });
});

test('every draft of the last 30 days is kept', () => {
  jest.useFakeTimers({ now: Date.now() - 31 * day });
  write('old', 'text');
  jest.setSystemTime(Date.now() + 31 * day);
  const names = Array.from({ length: 200 }, (_, number) => `agent/${number}`);
  for (const name of names) write(name, 'text');
  expect(Object.keys(savedDrafts())).toEqual(names);
  expect(storage.getAllKeys()).toHaveLength(names.length);
});

test('a damaged draft is dropped', () => {
  storage.set('draft/note', '{"text":3}');
  storage.set('draft/other', '{');
  expect(savedDrafts()).toEqual({});
  expect(storage.getAllKeys()).toEqual([]);
});

test('a text that comes back keeps the key that it was sent with', () => {
  const sentAs = { key: 'sent-before', to: 'desk' };
  write('agent/1', 'Continue');
  keepKey('agent/1', 'Continue', sentAs);
  expect(keyFor('agent/1', 'Continue', 'desk')).toBe('sent-before');
  write('agent/1', 'Continue\nand test it');
  keepKey('agent/1', 'Continue', sentAs);
  expect(keyFor('agent/1', 'Continue\nand test it', 'desk')).not.toBe('sent-before');
});

test('the same text to the same place keeps its key until it is changed or forgotten', () => {
  write('agent/1', 'Continue');
  const key = keyFor('agent/1', 'Continue', 'desk');
  expect(key).toMatch(/^[0-9A-Za-z_-]{8,64}$/);
  expect(keyFor('agent/1', 'Continue', 'desk')).toBe(key);
  expect(savedDrafts()).toEqual({ 'agent/1': 'Continue' });
  const elsewhere = keyFor('agent/1', 'Continue', 'laptop');
  expect(elsewhere).not.toBe(key);
  write('agent/1', 'Continue!');
  write('agent/1', 'Continue');
  const typedAgain = keyFor('agent/1', 'Continue', 'laptop');
  expect(typedAgain).not.toBe(elsewhere);
  forget('agent/1');
  expect(keyFor('agent/1', 'Continue', 'laptop')).not.toBe(typedAgain);
});
