import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';

import { installFakeAgents } from '../testing/fake-agents';

import { earlierSize, openingSize } from './timeline';
import type { TimelineRow } from './timeline-rows';
import { keptWithoutReader } from './use-forget-earlier';

const agents = installFakeAgents();
const content = 5_000;
const viewport = 600;
const end = content - viewport;

const timeline = () => screen.getByTestId('timeline', { includeHiddenElements: true });
const loadedEvents = () => (timeline().props as { data: readonly TimelineRow[] }).data.length;

function scrollTo(offset: number) {
  const contentOffset = { x: 0, y: offset };
  const layoutMeasurement = { width: 390, height: viewport };
  const contentSize = { width: 390, height: content };
  fireEvent.scroll(timeline(), { nativeEvent: { contentOffset, layoutMeasurement, contentSize } });
}

async function readEarlierEvents() {
  const session = agents.session({ state: 'idle' });
  agents.writeMany(session, 1_000);
  await agents.open('/agents');
  act(() => router.push(`/agents/${session.id}`));
  await screen.findByText('event 1000');
  await agents.hub.connect();
  scrollTo(end);
  scrollTo(300);
  await waitFor(() => expect(loadedEvents()).toBe(openingSize + earlierSize));
  return session;
}

test('earlier events stay as long as somebody reads them', async () => {
  await readEarlierEvents();
  await agents.wait(keptWithoutReader + 1_000);
  expect(loadedEvents()).toBe(openingSize + earlierSize);
});

test('they go some minutes after the reader is back at the end, and load again', async () => {
  await readEarlierEvents();
  scrollTo(end);
  await agents.wait(keptWithoutReader - 1_000);
  expect(loadedEvents()).toBe(openingSize + earlierSize);
  await agents.wait(1_000);
  await waitFor(() => expect(loadedEvents()).toBe(openingSize));
  fireEvent.press(screen.getByRole('button', { name: 'Show earlier' }));
  await waitFor(() => expect(loadedEvents()).toBe(openingSize + earlierSize));
});

test('they go some minutes after the page was left, which then shows its end', async () => {
  await readEarlierEvents();
  act(() => router.push('/settings'));
  await agents.wait(keptWithoutReader - 1_000);
  expect(loadedEvents()).toBe(openingSize + earlierSize);
  await agents.wait(1_000);
  await waitFor(() => expect(loadedEvents()).toBe(openingSize));
  act(() => router.back());
  expect(await screen.findByRole('button', { name: 'Show earlier' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /new|Latest/ })).toBeNull();
});

test('a session that was left opens small and at its end', async () => {
  const session = await readEarlierEvents();
  act(() => router.back());
  await agents.wait(1_000);
  act(() => router.push(`/agents/${session.id}`));
  await screen.findByText('event 1000');
  expect(loadedEvents()).toBe(openingSize);
  expect(screen.queryByRole('button', { name: /new|Latest/ })).toBeNull();
});
