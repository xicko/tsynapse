import { confirm, type ConfirmRequest } from '@tsynapse/ui';

import { useDraftStore } from '@/drafts/draft-store';
import { storage, storageKeys } from '@/storage/storage';

import { changeHub } from './change-hub';
import { createHubRoute } from './hub-route';
import { useHubStore } from './hub-store';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const home = 'http://hub.test:7420';
const number = 'http://100.64.0.1:7420';
const elsewhere = 'http://100.99.0.9:7420';
const other = 'http://other.test:7420';

const ask = jest.mocked(confirm);
const typed = () => Object.keys(useDraftStore.getState().texts);
const hubUrl = () => useHubStore.getState().hubUrl;

function answer(how: 'yes' | 'no' | 'another') {
  ask.mockImplementation(({ instead }: ConfirmRequest) => {
    if (how === 'another') instead?.onPress();
    return Promise.resolve(how === 'yes');
  });
}

beforeEach(() => {
  ask.mockReset();
  storage.clearAll();
  useDraftStore.setState({ texts: {} });
  useHubStore.getState().saveHubUrl(home);
  createHubRoute(home).learn({ hubId: 'hub-1', hubAddresses: [number] });
  useDraftStore.getState().write(`${home}/note`, 'half a thought');
});

test('an address that the hub named itself needs no question', async () => {
  const beforehand = jest.fn(() => Promise.resolve(expect(hubUrl()).toBe(home)));
  expect(await changeHub({ hubUrl: number, hubId: 'hub-1' }, beforehand)).toBe(true);
  expect(beforehand).toHaveBeenCalledTimes(1);
  expect(ask).not.toHaveBeenCalled();
  expect(hubUrl()).toBe(number);
  expect(typed()).toEqual([`${number}/note`]);
});

test.each([
  ['yes', elsewhere, `${elsewhere}/note`],
  ['another', elsewhere, `${home}/note`],
  ['no', home, `${home}/note`],
] as const)(
  'the same id at any other address asks, and "%s" ends at %s',
  async (how, at, draft) => {
    answer(how);
    expect(await changeHub({ hubUrl: elsewhere, hubId: 'hub-1' })).toBe(at === elsewhere);
    expect(ask).toHaveBeenCalledTimes(1);
    expect(ask.mock.calls[0]?.[0].message).toContain(elsewhere);
    expect(hubUrl()).toBe(at);
    expect(typed()).toEqual([draft]);
  },
);

test('an address that only another hub named asks too', async () => {
  await changeHub({ hubUrl: other, hubId: 'hub-2' });
  createHubRoute(other).learn({ hubId: 'hub-2', hubAddresses: [elsewhere] });
  expect(ask).not.toHaveBeenCalled();
  answer('no');
  expect(await changeHub({ hubUrl: elsewhere, hubId: 'hub-1' })).toBe(false);
  expect(ask).toHaveBeenCalledTimes(1);
});

test('the way back to a hub asks nothing and finds everything there', async () => {
  await changeHub({ hubUrl: other, hubId: 'hub-2' });
  createHubRoute(other).learn({ hubId: 'hub-2' });
  expect(await changeHub({ hubUrl: home, hubId: 'hub-1' })).toBe(true);
  expect(ask).not.toHaveBeenCalled();
  expect(typed()).toEqual([`${home}/note`]);
});

test('a hub that does not say which one it is gets nothing', async () => {
  expect(await changeHub({ hubUrl: elsewhere, hubId: undefined })).toBe(true);
  expect(ask).not.toHaveBeenCalled();
  expect(typed()).toEqual([`${home}/note`]);
});

test('a version that kept only the way to the hub knows it too', async () => {
  storage.delete(storageKeys.hubPlaces);
  answer('yes');
  await changeHub({ hubUrl: elsewhere, hubId: 'hub-1' });
  expect(typed()).toEqual([`${elsewhere}/note`]);
});
