import type { Job, Problem } from '@tsynapse/api';
import { act, fireEvent, waitFor, within } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';
import { screen } from 'expo-router/testing-library';

import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { paintedText } from '@/testing/painted-text';
import { storage, storageKeys } from '@/storage/storage';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';
import { useThemeStore } from '@/theme/theme-store';

import { savedOrder, savedUse, useTabOrderStore } from './tab-order-store';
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

const wrong: Omit<Problem, 'subject'> = {
  kind: 'disk',
  title: 'Only 1.2 GB free on the hub',
  detail: 'Its disk has 40 GB.',
  action: 'Delete files in the app.',
  since: '2026-01-02T03:04:05Z',
  urgent: true,
  muted: false,
};

const usual = tabs.map(({ title }) => title);
const bar = () => screen.getByTestId('tab-list');
const tabsOnBar = () => within(bar()).getAllByRole('tab');
const namesOnBar = () => tabsOnBar().map((tab) => String(tab.props['aria-label']).split(',')[0]);
const pressTab = (name: string | RegExp) =>
  fireEvent.press(within(bar()).getByRole('tab', { name }));
const scroller = () => screen.UNSAFE_getByProps({ horizontal: true, scrollEventThrottle: 32 });

function expectOpen(title: string) {
  const selected = within(bar()).getAllByRole('tab', { selected: true });
  expect(selected).toHaveLength(1);
  expect(selected[0]).toHaveAccessibleName(new RegExp(`^${title}`));
}

beforeEach(() => {
  act(() => useTabOrderStore.setState(useTabOrderStore.getInitialState(), true));
  const session = agents.session({ state: 'waiting' });
  agents.approval(session);
  agents.approval(session);
});

afterEach(restoreWindow);

describe.each([320, 390])('on a phone of %i pixels', (width) => {
  test.each(tabs.map(({ name, title }) => [title, name] as const))(
    '%s is marked on the bar, and no other place moves',
    async (title, name) => {
      resizeWindow(width);
      await agents.open(`/${name}`);
      const waiting = await within(bar()).findByRole('tab', { name: 'Agents, 2 requests wait' });
      expect(within(waiting).getByText('2')).toBeOnTheScreen();
      expect(namesOnBar()).toEqual(usual);
      expectOpen(title);
    },
  );
});

describe('the bar', () => {
  beforeEach(() => resizeWindow(390));

  test.each(tabs.map(({ name }) => name).filter((name) => name !== 'agents'))(
    'has no settings, because the gear at the top of %s leads there',
    async (name) => {
      const app = await agents.open(`/${name}`);
      fireEvent.press(await screen.findByRole('button', { name: 'Settings' }));
      await waitFor(() => expect(app.getPathname()).toBe('/settings'));
      fireEvent.press(screen.getByRole('button', { name: 'Back' }));
      await waitFor(() => expect(app.getPathname()).toBe(`/${name}`));
    },
  );

  test('has no settings, because the menu at the top of agents leads there', async () => {
    const app = await agents.open('/agents');
    fireEvent.press(await screen.findByRole('button', { name: /, other parts of agents$/ }));
    fireEvent.press(await screen.findByRole('button', { name: 'Settings' }));
    await waitFor(() => expect(app.getPathname()).toBe('/settings'));
  });

  test('leaves it to the gear to say that the hub needs attention', async () => {
    const items = [
      { ...wrong, subject: 'hub' },
      { ...wrong, subject: 'desk' },
    ];
    agents.hub.answer('get', '/problems', { items, kinds: [] });
    await agents.open('/message');
    expect(
      await screen.findByRole('button', { name: 'Settings, 2 things need attention' }),
    ).toBeOnTheScreen();
    expect(screen.getByTestId('problem-dot')).toBeOnTheScreen();
  });

  test('scrolls to the open page when that is out of view, and not otherwise', async () => {
    const app = await agents.open('/devices');
    const scrollTo = jest.fn();
    const drawn = scroller().instance as { scrollTo: unknown };
    drawn.scrollTo = scrollTo;
    fireEvent(scroller(), 'contentSizeChange', 709, 56);
    expect(scrollTo).not.toHaveBeenCalled();
    pressTab('Agents');
    await waitFor(() => expect(app.getPathname()).toBe('/agents'));
    expect(scrollTo).not.toHaveBeenCalled();
    pressTab('Schedules');
    await waitFor(() => expect(scrollTo).toHaveBeenCalledTimes(1));
    expect(scrollTo).toHaveBeenCalledWith({ x: expect.any(Number) as number, animated: true });
  });
});

describe('a schedule that fails', () => {
  beforeEach(() => agents.hub.answer('get', '/jobs', { items: [failing] }));

  test('is said at its place, and the edge says so while that is out of view', async () => {
    resizeWindow(390);
    await agents.open('/devices');
    expect(await screen.findByRole('tab', { name: 'Schedules, 1 job fails' })).toBeOnTheScreen();
    expect(screen.getByTestId('notice-beside', { includeHiddenElements: true })).toBeTruthy();
    fireEvent.scroll(scroller(), { nativeEvent: { contentOffset: { x: 150, y: 0 } } });
    expect(screen.queryAllByTestId('notice-beside', { includeHiddenElements: true })).toEqual([]);
  });
});

describe('the order', () => {
  const openSheet = async () => {
    fireEvent.press(await screen.findByRole('button', { name: 'Bottom bar' }));
    return within(await screen.findByTestId('tab-order-sheet'));
  };

  test('is ranked by use after the app was away, never while it is looked at', async () => {
    resizeWindow(390);
    const app = await agents.open('/devices');
    for (let round = 0; round < 4; round += 1) {
      for (const [title, path] of [
        ['Schedules', '/crons'],
        ['Devices', '/devices'],
      ] as const) {
        pressTab(title);
        await waitFor(() => expect(app.getPathname()).toBe(path));
      }
    }
    expect(namesOnBar()).toEqual(usual);
    act(() => useTabOrderStore.getState().rankAgain(Date.now()));
    expect(namesOnBar().slice(0, 3)).toEqual(['Devices', 'Schedules', 'Notifications']);
  });

  test('can be set by hand and is kept', async () => {
    resizeWindow(390);
    await agents.open('/settings/this-device');
    const sheet = await openSheet();
    expect(sheet.getByRole('radio', { name: 'By use' })).toBeChecked();
    expect(sheet.getByRole('button', { name: 'Move Notifications forward' })).toBeDisabled();
    expect(sheet.queryByRole('button', { name: /Move Devices/ })).toBeNull();
    fireEvent.press(sheet.getByRole('button', { name: 'Move Files forward' }));
    fireEvent.press(sheet.getByRole('button', { name: 'Move Files forward' }));
    expect(sheet.getByRole('radio', { name: 'My own order' })).toBeChecked();
    const wanted = ['devices', 'notifications', 'storage', 'agents'];
    expect(useTabOrderStore.getState().order.slice(0, 4)).toEqual(wanted);
    expect(savedOrder()).toEqual({ order: useTabOrderStore.getState().order, byUse: false });
    act(() => useTabOrderStore.getState().rankAgain(Date.now()));
    expect(useTabOrderStore.getState().order.slice(0, 4)).toEqual(wanted);
  });

  test('that is damaged falls back to the usual one', () => {
    storage.set(storageKeys.tabOrder, '{"order":["crons","nowhere",7]');
    expect(savedOrder().byUse).toBe(true);
    storage.set(storageKeys.tabOrder, '{"order":["crons","nowhere",7]}');
    expect(savedOrder().order.slice(0, 3)).toEqual(['devices', 'crons', 'notifications']);
    storage.set(storageKeys.tabUse, '{"crons":{"score":"many"},"x":{"score":1,"at":1}}');
    expect(savedUse()).toEqual({});
  });

  test('that names a place which left the bar keeps the others in their order', () => {
    const order = ['devices', 'shell', 'storage', 'crons', 'agents'];
    storage.set(storageKeys.tabOrder, JSON.stringify({ order, byUse: false }));
    expect(savedOrder().byUse).toBe(false);
    expect(savedOrder().order.slice(0, 4)).toEqual(['devices', 'storage', 'crons', 'agents']);
    expect([...savedOrder().order].sort()).toEqual(tabs.map(({ name }) => name).sort());
  });
});

test.each(['light', 'dark'] as const)('the texts are readable on the %s theme', async (theme) => {
  act(() => useThemeStore.setState({ theme }));
  resizeWindow(320);
  await agents.open('/devices');
  await waitFor(() => expect(within(bar()).getByText('2')).toBeOnTheScreen());
  const texts = paintedText(tamaguiConfig.themes[theme].background.val, 'tab-list');
  expect(texts.map(({ text }) => text)).toEqual(expect.arrayContaining([...usual, '2']));
  expect(texts.filter(({ contrast }) => contrast < readable)).toEqual([]);
});

test('the bar works while the hub does not say what waits', async () => {
  resizeWindow(390);
  agents.hub.fail('get', '/agent-approvals', 500);
  agents.hub.fail('get', '/jobs', 500);
  const app = await agents.open('/crons');
  expect(within(bar()).getByRole('tab', { name: 'Agents' })).toBeOnTheScreen();
  pressTab('Agents');
  await waitFor(() => expect(app.getPathname()).toBe('/agents'));
  expectOpen('Agents');
});

describe('the app starts', () => {
  test('on the page that was open last', async () => {
    const app = await agents.open('/devices');
    pressTab('Chat');
    await waitFor(() => expect(app.getPathname()).toBe('/message'));
    app.unmount();
    expect((await agents.open('/')).getPathname()).toBe('/message');
  });

  test.each(['../settings', 'shell'])('on the devices when that page is %s', async (name) => {
    storage.set(storageKeys.lastTab, name);
    expect((await agents.open('/')).getPathname()).toBe('/devices');
  });

  test('on the devices with the address of the page that was App Control', async () => {
    expect((await agents.open('/app-control')).getPathname()).toBe('/devices');
  });
});
