import type { Job } from '@tsynapse/api';
import { act, fireEvent, waitFor, within } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';
import { screen } from 'expo-router/testing-library';

import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { paintedText } from '@/testing/painted-text';
import { storage, storageKeys } from '@/storage/storage';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';
import { useThemeStore } from '@/theme/theme-store';

import { railWidth, sidebarWidth, useLayoutStore } from './layout-store';
import { ownPages } from './places';
import { tabs } from './tabs';

const agents = installFakeAgents();
const readable = 4.5;
const failing: Job = {
  id: '0198c1a2-0000-7000-8000-000000000009',
  name: 'Photos',
  kind: 'health_check',
  enabled: true,
  schedule: '*/5 * * * *',
  timeZone: 'UTC',
  parameters: {},
  createdAt: '2026-01-02T03:04:05Z',
  updatedAt: '2026-01-02T03:04:05Z',
  lastRun: {
    id: 'run',
    status: 'failed',
    trigger: 'schedule',
    startedAt: '2026-01-02T03:04:05Z',
  },
};

const sidebar = () => within(screen.getByTestId('sidebar'));
const link = (name: string | RegExp) => sidebar().getByRole('link', { name });
const currentLinks = () =>
  sidebar()
    .getAllByRole('link')
    .filter((row) => row.props['aria-current'] === 'page')
    .map((row) => String(row.props['aria-label']).split(',')[0]);
const frame = () => screen.getByTestId('sidebar');

beforeEach(() => {
  act(() => useLayoutStore.setState(useLayoutStore.getInitialState(), true));
  const session = agents.session({ state: 'waiting' });
  agents.approval(session);
  agents.approval(session);
});

afterEach(restoreWindow);

test.each([
  [699, false],
  [700, true],
  [1280, true],
])('a window of %i pixels has the sidebar: %s', async (windowWidth, has) => {
  resizeWindow(windowWidth);
  await agents.open('/devices');
  expect(screen.queryAllByTestId('sidebar')).toHaveLength(has ? 1 : 0);
  expect(screen.queryAllByTestId('tab-list')).toHaveLength(has ? 0 : 1);
});

describe('in a wide window', () => {
  beforeEach(() => resizeWindow(1280));

  test('every page has a link, and the open one is marked', async () => {
    const app = await agents.open('/devices');
    for (const { name, title } of [...tabs, ...ownPages, ...tabs]) {
      fireEvent.press(link(new RegExp(`^${title}`)));
      await waitFor(() => expect(app.getPathname()).toBe(`/${name}`));
      expect(currentLinks()).toEqual([title]);
    }
  });

  test('it stays on the pages below a page and marks where they belong', async () => {
    agents.hub.answer('get', '/devices', { items: [] });
    const app = await agents.open('/devices/one');
    expect(currentLinks()).toEqual(['Devices']);
    fireEvent.press(link(/^Devices/));
    await waitFor(() => expect(app.getPathname()).toBe('/devices'));
    app.unmount();
    await agents.open('/services');
    expect(currentLinks()).toEqual(['Settings']);
  });

  test('what waits and what fails is said at its place', async () => {
    agents.hub.answer('get', '/jobs', { items: [failing] });
    await agents.open('/devices');
    const waiting = await sidebar().findByRole('link', { name: 'Agents, 2 requests wait' });
    expect(within(waiting).getByText('2')).toBeOnTheScreen();
    const schedules = await sidebar().findByRole('link', { name: 'Schedules, 1 job fails' });
    expect(within(schedules).getByTestId('problem-dot')).toBeOnTheScreen();
  });

  test('it shows its names, collapses, and the next start remembers it', async () => {
    const app = await agents.open('/devices');
    expect(frame()).toHaveStyle({ width: railWidth });
    fireEvent.press(sidebar().getByRole('button', { name: 'Show names' }));
    expect(frame()).toHaveStyle({ width: sidebarWidth });
    fireEvent.press(sidebar().getByRole('button', { name: 'Collapse' }));
    expect(frame()).toHaveStyle({ width: railWidth });
    expect(storage.getBoolean(storageKeys.sidebarCollapsed)).toBe(true);
    app.unmount();
    await agents.open('/devices');
    fireEvent.press(sidebar().getByRole('button', { name: 'Show names' }));
    expect(frame()).toHaveStyle({ width: sidebarWidth });
    expect(storage.getBoolean(storageKeys.sidebarCollapsed)).toBe(false);
  });

  test('the connection is said in words and leads to what to do', async () => {
    await agents.open('/devices');
    fireEvent.press(sidebar().getByRole('button', { name: 'Connecting…' }));
    expect(await screen.findByTestId('connection-sheet')).toBeOnTheScreen();
  });
});

test('between a phone and a wide window there are only the symbols, with their names', async () => {
  resizeWindow(800);
  await agents.open('/notifications');
  expect(frame()).toHaveStyle({ width: railWidth });
  expect(currentLinks()).toEqual(['Notifications']);
  expect(sidebar().queryByRole('button', { name: 'Show names' })).not.toBeOnTheScreen();
});

test('the open page stays while the window changes its form', async () => {
  resizeWindow(1280);
  const app = await agents.open('/devices');
  fireEvent.press(link(/^Schedules/));
  await waitFor(() => expect(app.getPathname()).toBe('/crons'));
  resizeWindow(390);
  expect(app.getPathname()).toBe('/crons');
  expect(screen.getByRole('tab', { name: /^Schedules/ })).toBeSelected();
});

test.each(['light', 'dark'] as const)('the texts are readable on the %s theme', async (theme) => {
  act(() => useThemeStore.setState({ theme }));
  act(() => useLayoutStore.setState({ collapsed: false }));
  resizeWindow(1280);
  await agents.open('/devices');
  const texts = paintedText(tamaguiConfig.themes[theme].background.val, 'sidebar');
  expect(texts.map(({ text }) => text)).toEqual(
    expect.arrayContaining(tabs.map(({ title }) => title)),
  );
  expect(texts.filter(({ contrast }) => contrast < readable)).toEqual([]);
});
