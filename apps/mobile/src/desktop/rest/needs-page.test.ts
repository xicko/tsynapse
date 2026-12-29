import type { AgentSession } from '@tsynapse/api';
import { QueryClient, QueryObserver } from '@tanstack/react-query';
import { getSheetStack } from '@tsynapse/ui/sheets';

import { agentKeys } from '@/features/agents/keys';
import { useRecordingStore } from '@/features/agents/voice/recording-store';
import { remoteKeys } from '@/features/remote/keys';

import { hasUnfinishedWork } from '../unfinished-work';

import { needsPage } from './needs-page';

jest.mock('../unfinished-work', () => ({ hasUnfinishedWork: jest.fn(() => false) }));
jest.mock('@tsynapse/ui/sheets', () => ({ getSheetStack: jest.fn(() => []) }));

let queryClient: QueryClient;

beforeEach(() => {
  queryClient = new QueryClient();
});

afterEach(() => {
  queryClient.clear();
  jest.clearAllMocks();
});

test('a page that only shows something may rest', () => {
  expect(needsPage(queryClient)).toBe(false);
});

test('typed text, a terminal, a file on its way and an open sheet keep it', () => {
  jest.mocked(hasUnfinishedWork).mockReturnValueOnce(true);
  expect(needsPage(queryClient)).toBe(true);
  jest.mocked(getSheetStack).mockReturnValueOnce([{} as ReturnType<typeof getSheetStack>[number]]);
  expect(needsPage(queryClient)).toBe(true);
});

test('an agent that writes keeps it only while the page shows that session', () => {
  const show = (state: AgentSession['state']) => {
    const queryKey = agentKeys.session('one');
    const session = { id: 'one', state };
    queryClient.setQueryData(queryKey, session);
    const options = { queryKey, queryFn: () => session, staleTime: Infinity };
    return new QueryObserver(queryClient, options).subscribe(() => undefined);
  };
  for (const state of ['starting', 'working'] as const) {
    const leave = show(state);
    expect(needsPage(queryClient)).toBe(true);
    leave();
    expect(needsPage(queryClient)).toBe(false);
  }
  for (const state of ['idle', 'waiting', 'failed'] as const) {
    const leave = show(state);
    expect(needsPage(queryClient)).toBe(false);
    leave();
  }
});

test('what is sent, the answers in the Shell tab and a recording keep it', async () => {
  let finish: () => void = () => undefined;
  const sending = queryClient
    .getMutationCache()
    .build(queryClient, { mutationFn: () => new Promise<void>((done) => (finish = done)) });
  const sent = sending.execute(undefined);
  expect(needsPage(queryClient)).toBe(true);
  await Promise.resolve();
  finish();
  await sent;
  expect(needsPage(queryClient)).toBe(false);

  const command = { mutationKey: remoteKeys.deviceCommands('phone'), mutationFn: () => sent };
  await queryClient.getMutationCache().build(queryClient, command).execute(undefined);
  expect(needsPage(queryClient)).toBe(true);
  queryClient.getMutationCache().clear();

  useRecordingStore.getState().tell('draft', { name: 'recording', isDeaf: false });
  expect(needsPage(queryClient)).toBe(true);
  useRecordingStore.getState().settle('draft');
  expect(needsPage(queryClient)).toBe(false);
});
