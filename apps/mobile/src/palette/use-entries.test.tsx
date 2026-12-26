import { act, renderHook, waitFor } from '@testing-library/react-native';
import type { ReactNode } from 'react';
import { SheetManager } from 'react-native-actions-sheet';

import { savedDrafts } from '@/drafts/draft-store';
import { useAskBoxStore } from '@/features/agents/questions/ask-box-store';
import { computer, installFakeAgents } from '@/features/agents/testing/fake-agents';
import { HubSessionProvider } from '@/hub/hub-session';
import { openPage } from '@/navigation/places';
import { createDevice } from '@/testing/device-fixture';
import { problem } from '@/testing/fake-hub';
import { createJob } from '@/testing/job-fixture';

import { usePaletteStore } from './palette-store';
import { useEntryGroups } from './use-entries';

jest.mock('@/navigation/places', () => ({
  ...jest.requireActual<object>('@/navigation/places'),
  openPage: jest.fn(),
}));

const agents = installFakeAgents();
const { hub } = agents;
const sleeping = createDevice({
  id: 'pc',
  displayName: 'office-pc',
  os: 'windows',
  online: false,
  config: { batterySyncEnabled: true, alertsEnabled: true, macAddress: '02:00:00:00:00:01' },
});

function Session({ children }: { readonly children: ReactNode }) {
  return <HubSessionProvider hubUrl={hub.url}>{children}</HubSessionProvider>;
}

async function entriesFor(typed: string) {
  const { result } = renderHook(() => useEntryGroups(typed), { wrapper: Session });
  await waitFor(() => expect(result.current.isPending).toBe(false));
  return result.current;
}

async function labelsFor(typed: string) {
  const { groups } = await entriesFor(typed);
  return groups.flatMap(({ entries }) => entries).map(({ label }) => label);
}

beforeEach(() => {
  act(() => usePaletteStore.setState({ recent: [] }));
  agents.known.nodes = [computer('office-pc', { connected: false }), computer('server')];
  agents.project(agents.session({ title: 'Fix the checkout', nodeId: 'server' }), [], {
    name: 'The shop',
  });
  hub.answer('get', '/devices', () => ({ items: [sleeping] }));
  hub.answer('get', '/jobs', () => ({ items: [createJob({ name: 'Water the plants' })] }));
  hub.answer('get', '/file-entries', () => ({ items: [] }));
  hub.answer('get', '/terminals', () => ({
    items: [{ id: 'one', nodeId: 'server', createdAt: '2026-01-02T03:04:05Z' }],
  }));
});

test('starts with what was used last, then actions and pages', async () => {
  act(() => usePaletteStore.setState({ recent: ['page crons', 'device gone', 'wake pc'] }));
  const { groups } = await entriesFor('');
  expect(groups.map(({ title }) => title)).toEqual(['Used last', 'Actions', 'Pages']);
  expect(groups[0]?.entries.map(({ label }) => label)).toEqual(['Schedules', 'Wake office-pc']);
  expect(groups[2]?.entries.map(({ label }) => label)).not.toContain('Schedules');
});

test.each([
  ['office', ['office-pc', 'Wake office-pc', 'Rename office-pc', 'New terminal on office-pc']],
  ['checkout', ['Fix the checkout']],
  ['shop server', ['The shop']],
  ['plants', ['Water the plants', 'Run Water the plants now', 'Edit Water the plants']],
  ['terminal on server', ['Terminal on server', 'New terminal on server']],
])('"%s" finds %j', async (typed, labels) => {
  expect(await labelsFor(typed)).toEqual(expect.arrayContaining(labels));
});

test('a computer that is on can be put to sleep from anywhere, after a question', async () => {
  const power = {
    actions: ['sleep', 'lock'],
    missing: [],
    forces: false,
    wakeUp: 'likely',
  } as const;
  hub.answer('get', '/devices', () => ({ items: [{ ...sleeping, online: true, power }] }));
  hub.respond('post', '/devices/{deviceId}/power', () => new Response(null, { status: 202 }));
  const { groups } = await entriesFor('office');
  const entries = groups.flatMap((group) => group.entries);
  expect(entries.map(({ label }) => label)).toEqual(
    expect.arrayContaining(['Sleep office-pc', 'Lock office-pc']),
  );
  const sleep = entries.find(({ label }) => label === 'Sleep office-pc');
  expect(sleep?.staysHere).toBe(true);
  const ask = jest.spyOn(SheetManager, 'show').mockResolvedValue(undefined);
  act(() => sleep?.run());
  await waitFor(() =>
    expect(ask).toHaveBeenCalledWith('confirm-sheet', {
      payload: expect.objectContaining({ title: 'Sleep: office-pc?' }) as unknown,
    }),
  );
  expect(hub.countOf('post', '/devices/{deviceId}/power')).toBe(0);
});

test('wakes and runs from anywhere, and says why a terminal cannot open', async () => {
  hub.answer('post', '/devices/{deviceId}/wake', () => undefined as never);
  hub.answer('post', '/jobs/{jobId}/runs', () => undefined as never);
  const { groups } = await entriesFor('office');
  const named = (label: string) =>
    groups.flatMap(({ entries }) => entries).find((entry) => entry.label === label);
  act(() => named('Wake office-pc')?.run());
  await waitFor(() => expect(hub.countOf('post', '/devices/{deviceId}/wake')).toBe(1));
  expect(named('New terminal on office-pc')?.blocked).toBe('Not connected');
  const plants = await entriesFor('run water');
  act(() => plants.groups[0]?.entries[0]?.run());
  await waitFor(() => expect(hub.countOf('post', '/jobs/{jobId}/runs')).toBe(1));
});

test('shows the rest when a part of the hub does not answer', async () => {
  hub.respond('get', '/jobs', () => problem(500));
  const { groups, isMissing } = await entriesFor('office');
  expect(isMissing).toBe(true);
  expect(groups[0]?.entries.length).toBeGreaterThan(0);
});

test('asking comes below what was found, and sends nothing by itself', async () => {
  const { groups } = await entriesFor('office');
  const entries = groups.flatMap((group) => group.entries);
  const ask = entries.at(-2);
  expect(ask?.label).toBe('Ask “office”');
  expect(entries.length).toBeGreaterThan(2);
  act(() => ask?.run());
  expect(savedDrafts()).toEqual({ [`${hub.url}/question`]: 'office' });
  expect(useAskBoxStore.getState().open).toBe(true);
  expect(openPage).toHaveBeenCalledWith('/agents');
  expect(hub.countOf('post', '/agent-sessions')).toBe(0);
  expect((await labelsFor('')).filter((label) => label === 'Ask anything')).toHaveLength(1);
});

test('looks on all computers only after it was chosen, and always comes last', async () => {
  const { groups } = await entriesFor('office');
  const entries = groups.flatMap((group) => group.entries);
  expect(entries.at(-1)?.label).toBe('Search “office” on all computers');
  expect((await labelsFor('zebra')).at(-1)).toBe('Search “zebra” on all computers');
  expect(await labelsFor('z')).toEqual([]);
  expect(await labelsFor('')).toContain('Search files on all computers');
  expect(hub.countOf('get', '/file-search')).toBe(0);
});
