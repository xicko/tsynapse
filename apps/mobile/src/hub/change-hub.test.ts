import { useDraftStore } from '@/drafts/draft-store';
import { storage, storageKeys } from '@/storage/storage';

import { changeHub, type AskWhetherItMoved, type CheckedHub } from './change-hub';
import { createHubRoute } from './hub-route';
import { useHubStore } from './hub-store';

const home = 'http://hub.test:7420';
const number = 'http://100.64.0.1:7420';
const name = 'http://hub.example.ts.net:7420';
const elsewhere = 'http://100.99.0.9:7420';
const other = 'http://other.test:7420';

const ask = jest.fn<ReturnType<AskWhetherItMoved>, Parameters<AskWhetherItMoved>>();
const change = (hub: CheckedHub, beforehand?: () => Promise<unknown>) =>
  changeHub(hub, ask, beforehand);
const typed = () => Object.keys(useDraftStore.getState().texts);
const hubUrl = () => useHubStore.getState().hubUrl;

beforeEach(() => {
  ask.mockReset();
  storage.clearAll();
  useDraftStore.setState({ texts: {} });
  useHubStore.getState().saveHubUrl(home);
  createHubRoute(home).learn({ hubId: 'hub-1', hubAddresses: [number, name] });
  useDraftStore.getState().write(`${home}/note`, 'half a thought');
});

test.each([number, name])('%s, which the hub named itself, needs no question', async (at) => {
  const before: unknown[] = [];
  const beforehand = () => Promise.resolve(before.push(hubUrl()));
  expect(await change({ hubUrl: at, hubId: 'hub-1' }, beforehand)).toBe(true);
  expect(before).toEqual([home]);
  expect(ask).not.toHaveBeenCalled();
  expect(hubUrl()).toBe(at);
  expect(typed()).toEqual([`${at}/note`]);
});

test.each([
  ['along', elsewhere, `${elsewhere}/note`],
  ['apart', elsewhere, `${home}/note`],
  ['stay', home, `${home}/note`],
] as const)(
  'the same id at any other address asks, and "%s" ends at %s',
  async (answer, at, draft) => {
    ask.mockResolvedValue(answer);
    expect(await change({ hubUrl: elsewhere, hubId: 'hub-1' })).toBe(at === elsewhere);
    expect(ask.mock.calls).toEqual([[home, elsewhere]]);
    expect(hubUrl()).toBe(at);
    expect(typed()).toEqual([draft]);
  },
);

test('an address that only another hub named asks too', async () => {
  await change({ hubUrl: other, hubId: 'hub-2' });
  createHubRoute(other).learn({ hubId: 'hub-2', hubAddresses: [elsewhere] });
  expect(ask).not.toHaveBeenCalled();
  ask.mockResolvedValue('stay');
  expect(await change({ hubUrl: elsewhere, hubId: 'hub-1' })).toBe(false);
  expect(ask).toHaveBeenCalledTimes(1);
});

test('the way back to a hub asks nothing and finds everything there', async () => {
  await change({ hubUrl: other, hubId: 'hub-2' });
  createHubRoute(other).learn({ hubId: 'hub-2' });
  expect(await change({ hubUrl: home, hubId: 'hub-1' })).toBe(true);
  expect(ask).not.toHaveBeenCalled();
  expect(typed()).toEqual([`${home}/note`]);
});

test('a hub that does not say which one it is gets nothing', async () => {
  expect(await change({ hubUrl: elsewhere, hubId: undefined })).toBe(true);
  expect(ask).not.toHaveBeenCalled();
  expect(typed()).toEqual([`${home}/note`]);
});

test('a version that kept only the way to the hub knows it too', async () => {
  storage.delete(storageKeys.hubPlaces);
  ask.mockResolvedValue('along');
  await change({ hubUrl: elsewhere, hubId: 'hub-1' });
  expect(typed()).toEqual([`${elsewhere}/note`]);
});
