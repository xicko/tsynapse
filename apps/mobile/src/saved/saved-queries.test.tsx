import { screen, waitFor } from '@testing-library/react-native';
import { QueryClient } from '@tanstack/react-query';

import { agentKeys } from '@/features/agents/keys';
import { DevicesScreen } from '@/features/devices/devices-screen';
import { deviceKeys } from '@/features/devices/keys';
import { noteKeys } from '@/features/notes/keys';
import { createDevice } from '@/testing/device-fixture';
import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { forgetSavedQueries, keepSaving, restoreQueries, savedAnswer } from './saved-queries';

let mockContract: string | undefined = 'one';

jest.mock('./own-contract', () => ({ ownContract: () => mockContract }));

const app = installFakeAppState();
const hub = installFakeHub();
const hubUrl = 'http://hub:7420';
const day = 24 * 60 * 60 * 1_000;

let stop: (() => void) | undefined;

function start(url = hubUrl) {
  stop?.();
  const queryClient = new QueryClient();
  restoreQueries(queryClient, url);
  stop = keepSaving(queryClient);
  return queryClient;
}

afterEach(() => {
  stop?.();
  stop = undefined;
  mockContract = 'one';
});

function keep(
  queryClient: QueryClient,
  key: readonly unknown[],
  data: unknown,
  updatedAt?: number,
) {
  queryClient.setQueryData(key, data, updatedAt === undefined ? {} : { updatedAt });
  app.change('background');
}

test('the next start has the list and knows how old it is', () => {
  const updatedAt = Date.now() - 1_000;
  keep(start(), deviceKeys.list, { items: ['phone'] }, updatedAt);
  const next = start();
  expect(next.getQueryData(deviceKeys.list)).toEqual({ items: ['phone'] });
  expect(next.getQueryState(deviceKeys.list)?.dataUpdatedAt).toBe(updatedAt);
});

test('of a long list only the first page is kept, ready to load the next one', () => {
  const page = (name: string) => ({ items: [name], nextCursor: name });
  const pages = { pages: [page('one'), page('two')], pageParams: [undefined, 'one'] };
  keep(start(), noteKeys.list, pages);
  expect(start().getQueryData(noteKeys.list)).toStrictEqual({
    pages: [page('one')],
    pageParams: [undefined],
  });
});

test('requests for approval and filtered lists are never kept', () => {
  const first = start();
  keep(first, agentKeys.waitingApprovals, ['secret command']);
  keep(first, ['notifications', 'list', { q: 'code' }], ['found']);
  const next = start();
  expect(next.getQueryCache().getAll()).toHaveLength(0);
});

test('the last 20 opened pull requests are kept, without files and without a failed look', () => {
  const first = start();
  const numbers = Array.from({ length: 21 }, (_, index) => index);
  for (const number of numbers) keep(first, agentKeys.pull('shop', number), { number });
  expect(numbers.filter((number) => !savedAnswer(agentKeys.pull('shop', number)))).toEqual([0]);

  keep(first, agentKeys.pull('shop', 20), { obstacle: 'unreachable' });
  expect(savedAnswer(agentKeys.pull('shop', 20))?.data).toEqual({ number: 20 });

  keep(first, agentKeys.pullFiles('shop', 20, 'abc'), ['a file']);
  expect(savedAnswer(agentKeys.pullFiles('shop', 20, 'abc'))).toBeUndefined();
});

test('a list of another contract, or of an app that does not know its own, starts empty', () => {
  mockContract = 'two';
  keep(start(), deviceKeys.list, ['phone']);
  mockContract = 'one';
  expect(start().getQueryData(deviceKeys.list)).toBeUndefined();

  mockContract = undefined;
  keep(start(), deviceKeys.list, ['phone']);
  expect(start().getQueryData(deviceKeys.list)).toBeUndefined();
});

test('another hub, a week and a forgotten list start empty', () => {
  keep(start(), deviceKeys.list, ['phone']);
  expect(start('http://other:7420').getQueryData(deviceKeys.list)).toBeUndefined();
  expect(start().getQueryData(deviceKeys.list)).toBeUndefined();

  keep(start(), deviceKeys.list, ['phone'], Date.now() - 8 * day);
  expect(start().getQueryData(deviceKeys.list)).toBeUndefined();

  keep(start(), deviceKeys.list, ['phone']);
  forgetSavedQueries();
  expect(start().getQueryData(deviceKeys.list)).toBeUndefined();
});

test('a page shows the last list while the hub is away', async () => {
  hub.answer('get', '/devices', () => ({ items: [createDevice({ displayName: 'kitchen' })] }));
  const { unmount } = renderWithHub(hub, <DevicesScreen />);
  await screen.findByText('kitchen');
  app.change('background');
  unmount();
  hub.reachable = false;
  renderWithHub(hub, <DevicesScreen />);
  expect(screen.getByText('kitchen')).toBeOnTheScreen();
  await waitFor(() => expect(hub.countOf('get', '/devices')).toBeGreaterThan(0));
});
