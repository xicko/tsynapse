import { storage, storageKeys } from '@/storage/storage';

import { createHubStore } from './hub-store';

test('a new install has no hub', () => {
  expect(createHubStore().getState().hubUrl).toBeNull();
});

test('the hub survives a restart', () => {
  createHubStore().getState().saveHubUrl('http://hub:7420');
  expect(createHubStore().getState().hubUrl).toBe('http://hub:7420');
});

test.each(['', 'not an address', 'ftp://hub', 'http://user:secret@hub'])(
  'a damaged saved address %j asks again',
  (saved) => {
    storage.set(storageKeys.hubUrl, saved);
    expect(createHubStore().getState().hubUrl).toBeNull();
  },
);
