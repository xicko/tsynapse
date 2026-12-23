import type { Job } from '@tsynapse/api';
import { act, fireEvent, waitFor, within } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';
import { screen } from 'expo-router/testing-library';
import { Dimensions } from 'react-native';

import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { closeSheet } from '@/testing/open-shell-tab';
import { paintedText } from '@/testing/painted-text';
import { storage, storageKeys } from '@/storage/storage';
import { useThemeStore } from '@/theme/theme-store';

import { tabs } from './tabs';

const agents = installFakeAgents();
const original = { window: Dimensions.get('window'), screen: Dimensions.get('screen') };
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

function resize(width: number, fontScale = 1) {
  const size = { width, height: 800, scale: 2, fontScale };
  act(() => Dimensions.set({ window: size, screen: size }));
}

function measureLabel(title: string, width: number) {
  const ruler = screen.getByTestId(`ruler ${title}`, { includeHiddenElements: true });
  fireEvent(ruler, 'layout', { nativeEvent: { layout: { x: 0, y: 0, width, height: 0 } } });
}

const daily = ['Devices', 'Notifications', 'Agents', 'Notes', 'Files'];
const others = ['Terminals', 'Phone control', 'Schedules'];
const bar = () => screen.getByTestId('tab-list');
const tabsOnBar = () => within(bar()).getAllByRole('tab');
const namesOnBar = () => tabsOnBar().map((tab) => String(tab.props['aria-label']).split(',')[0]);
const moreButton = () => screen.getByRole('button', { name: /^More/ });
const pressTab = (name: string | RegExp) =>
  fireEvent.press(within(bar()).getByRole('tab', { name }));

function expectOpen(title: string) {
  if (daily.includes(title)) {
    const selected = within(bar()).getByRole('tab', { selected: true });
    expect(selected).toHaveAccessibleName(new RegExp(`^${title}`));
    expect(moreButton()).toHaveAccessibleName(/^More(?!, .* is open)/);
    return;
  }
  expect(within(bar()).queryByRole('tab', { selected: true })).toBeNull();
  expect(moreButton()).toHaveAccessibleName(new RegExp(`^More, ${title} is open`));
  expect(within(moreButton()).getByText(title)).toBeOnTheScreen();
}

const choice = (name: string | RegExp) =>
  within(screen.getByTestId('more-sheet')).getByRole('button', { name });

async function openMore() {
  fireEvent.press(moreButton());
  return within(await screen.findByTestId('more-sheet'));
}

const sheetClosed = () =>
  waitFor(() => expect(screen.queryByTestId('more-sheet')).not.toBeOnTheScreen());

beforeEach(() => {
  const session = agents.session({ state: 'waiting' });
  agents.approval(session);
  agents.approval(session);
});

afterEach(() => act(() => Dimensions.set(original)));

describe.each([320, 390])('on a phone of %i pixels', (width) => {
  test.each(tabs.map(({ name, title }) => [title, name] as const))(
    '%s is named on the bar, and no other place moves',
    async (title, name) => {
      resize(width);
      await agents.open(`/${name}`);
      const waiting = await within(bar()).findByRole('tab', { name: 'Agents, 2 requests wait' });
      expect(within(waiting).getByText('2')).toBeOnTheScreen();
      expect(namesOnBar()).toEqual(daily);
      expectOpen(title);
    },
  );
});

describe('More', () => {
  beforeEach(() => resize(390));

  test('has the other pages, the computers and the settings, each with its purpose', async () => {
    await agents.open('/devices');
    const sheet = await openMore();
    for (const title of [...others, 'Computers', 'Settings'])
      expect(sheet.getByRole('button', { name: new RegExp(`^${title}, `) })).toBeOnTheScreen();
    for (const title of daily)
      expect(sheet.queryByRole('button', { name: new RegExp(`^${title}`) })).toBeNull();
  });

  test('opens a page and shows its name in its own place', async () => {
    const app = await agents.open('/devices');
    await openMore();
    fireEvent.press(choice(/^Schedules/));
    await waitFor(() => expect(app.getPathname()).toBe('/crons'));
    await sheetClosed();
    expectOpen('Schedules');
    pressTab('Devices');
    await waitFor(() => expect(app.getPathname()).toBe('/devices'));
    expectOpen('Devices');
  });

  test.each([
    ['Computers', '/nodes'],
    ['Settings', '/settings'],
  ])('leads to the %s', async (title, path) => {
    const app = await agents.open('/devices');
    await openMore();
    fireEvent.press(choice(new RegExp(`^${title}`)));
    await waitFor(() => expect(app.getPathname()).toBe(path));
  });

  test('closed without a choice, it changes nothing and opens again', async () => {
    const app = await agents.open('/shell');
    await openMore();
    await closeSheet('more-sheet');
    expect(app.getPathname()).toBe('/shell');
    expectOpen('Phone control');
    expect((await openMore()).getByRole('button', { name: /^Terminals/ })).toBeOnTheScreen();
  });

  test('double presses open one sheet and one page', async () => {
    const app = await agents.open('/devices');
    fireEvent.press(moreButton());
    await openMore();
    fireEvent.press(choice(/^Schedules/));
    fireEvent.press(choice(/^Schedules/));
    await waitFor(() => expect(app.getPathname()).toBe('/crons'));
    await sheetClosed();
    pressTab('Devices');
    await agents.wait(1_000);
    expect(app.getPathname()).toBe('/devices');
  });

  test('a choice still opens after the window became wide enough for every page', async () => {
    const app = await agents.open('/devices');
    await openMore();
    resize(1280);
    fireEvent.press(choice(/^Schedules/));
    await waitFor(() => expect(app.getPathname()).toBe('/crons'));
    await sheetClosed();
    expect(namesOnBar()).toEqual([...daily, ...others]);
  });

  test('is not one of the tabs for a screen reader', async () => {
    await agents.open('/devices');
    expect(within(bar()).queryByRole('button')).not.toBeOnTheScreen();
  });
});

describe('a schedule that fails', () => {
  beforeEach(() => agents.hub.answer('get', '/jobs', { items: [failing] }));

  test('marks More and is named in it', async () => {
    resize(390);
    await agents.open('/devices');
    expect(await screen.findByRole('button', { name: 'More, 1 schedule fails' })).toBeOnTheScreen();
    expect(within(moreButton()).getByTestId('problem-dot')).toBeOnTheScreen();
    await openMore();
    expect(choice(/^Schedules, 1 schedule fails/)).toBeOnTheScreen();
  });

  test('marks its own place in a wide window', async () => {
    resize(1280);
    await agents.open('/devices');
    expect(
      await screen.findByRole('tab', { name: 'Schedules, 1 schedule fails' }),
    ).toBeOnTheScreen();
    expect(within(moreButton()).queryByTestId('problem-dot')).toBeNull();
  });
});

test.each([768, 1280])('a window of %i pixels shows every page', async (width) => {
  resize(width);
  await agents.open('/crons');
  expect(namesOnBar()).toEqual(tabs.map(({ title }) => title));
  expect(within(bar()).getByRole('tab', { selected: true })).toHaveAccessibleName('Schedules');
  await openMore();
  expect(choice(/^Settings/)).toBeOnTheScreen();
});

describe('large text', () => {
  test('leaves fewer pages from the first picture on', async () => {
    resize(320, 2);
    await agents.open('/notifications');
    expect(namesOnBar()).toEqual(['Devices', 'Notifications', 'Agents']);
    expectOpen('Notifications');
  });

  test('that grows while the notes are open moves them behind More', async () => {
    resize(390);
    await agents.open('/message');
    expect(namesOnBar()).toEqual(daily);
    for (const { title } of tabs) measureLabel(title, title.length * 9);
    expect(namesOnBar()).toEqual(['Devices', 'Notifications', 'Agents']);
    expect(moreButton()).toHaveAccessibleName(/^More, Notes is open/);
  });
});

test.each(['light', 'dark'] as const)('the texts are readable on the %s theme', async (theme) => {
  act(() => useThemeStore.setState({ theme }));
  resize(320);
  await agents.open('/devices');
  await waitFor(() => expect(within(bar()).getByText('2')).toBeOnTheScreen());
  const texts = paintedText(tamaguiConfig.themes[theme].background.val, 'tab-list');
  expect(texts.map(({ text }) => text)).toEqual(expect.arrayContaining([...daily, '2']));
  expect(texts.filter(({ contrast }) => contrast < readable)).toEqual([]);
});

test('the bar works while the hub does not say what waits', async () => {
  resize(390);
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
    pressTab('Notes');
    await waitFor(() => expect(app.getPathname()).toBe('/message'));
    app.unmount();
    expect((await agents.open('/')).getPathname()).toBe('/message');
  });

  test('on the devices when that page is unknown', async () => {
    storage.set(storageKeys.lastTab, '../settings');
    expect((await agents.open('/')).getPathname()).toBe('/devices');
  });

  test('on the devices with the address of the page that was App Control', async () => {
    expect((await agents.open('/app-control')).getPathname()).toBe('/devices');
  });
});
