import type * as Speak from '@/language/speak';
import { storage, storageKeys } from '@/storage/storage';
import type * as FakePhone from '@/testing/fake-phone';

import type * as HubStore from './hub-store';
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

test('a phone with background services keeps the address for the app and for them', () => {
  jest.isolateModules(() => {
    jest.requireActual<typeof Speak>('@/language/speak').speak('en');
    jest.doMock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));
    const { createHubStore: createPhoneHubStore } =
      jest.requireActual<typeof HubStore>('./hub-store');
    const { phone } = jest.requireActual<typeof FakePhone>('@/testing/fake-phone');
    createPhoneHubStore().getState().saveHubUrl('http://hub:7420');
    expect(phone.hubUrl).toBe('http://hub:7420');
    expect(createPhoneHubStore().getState().hubUrl).toBe('http://hub:7420');
    phone.hubUrl = 'not an address';
    expect(createPhoneHubStore().getState().hubUrl).toBeNull();
  });
  expect(storage.getString(storageKeys.hubUrl)).toBeUndefined();
});
