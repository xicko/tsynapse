import { act, fireEvent, waitFor, within } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';
import { screen } from 'expo-router/testing-library';
import { Dimensions } from 'react-native';

import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { closeSheet } from '@/testing/open-shell-tab';
import { paintedText } from '@/testing/painted-text';
import { useThemeStore } from '@/theme/theme-store';

import { tabs } from './tabs';

const agents = installFakeAgents();
const original = { window: Dimensions.get('window'), screen: Dimensions.get('screen') };
const readable = 4.5;

function resize(width: number, fontScale = 1) {
  const size = { width, height: 800, scale: 2, fontScale };
  act(() => Dimensions.set({ window: size, screen: size }));
}

function measureLabels(width: number) {
  const ruler = screen.getByTestId('label-ruler', { includeHiddenElements: true });
  fireEvent(ruler, 'layout', { nativeEvent: { layout: { x: 0, y: 0, width, height: 0 } } });
}

const bar = () => screen.getByTestId('tab-list');
const tabsOnBar = () => within(bar()).getAllByRole('tab');
const namesOnBar = () => tabsOnBar().map((tab) => String(tab.props['aria-label']).split(',')[0]);
const moreButton = () => screen.getByRole('button', { name: 'More tabs' });
const pressTab = (name: string | RegExp) =>
  fireEvent.press(within(bar()).getByRole('tab', { name }));

function expectOpen(title: string) {
  const selected = within(bar()).getByRole('tab', { selected: true });
  expect(selected).toHaveAccessibleName(new RegExp(`^${title}`));
  expect(within(selected).getByText(title)).toBeOnTheScreen();
}

const choice = (name: string) =>
  within(screen.getByTestId('more-tabs-sheet')).getByRole('button', { name });

async function openMore() {
  fireEvent.press(moreButton());
  return within(await screen.findByTestId('more-tabs-sheet'));
}

const sheetClosed = () =>
  waitFor(() => expect(screen.queryByTestId('more-tabs-sheet')).not.toBeOnTheScreen());

beforeEach(() => {
  const session = agents.session({ state: 'waiting' });
  agents.approval(session);
  agents.approval(session);
});

afterEach(() => act(() => Dimensions.set(original)));

describe.each([320, 390])('on a phone of %i pixels', (width) => {
  test.each(tabs.map(({ name, title }) => [title, name] as const))(
    '%s shows its own tab and the waiting requests after a reload',
    async (title, name) => {
      resize(width);
      await agents.open(`/${name}`);
      const waiting = await within(bar()).findByRole('tab', { name: 'Agents, 2 requests wait' });
      expect(within(waiting).getByText('2')).toBeOnTheScreen();
      expectOpen(title);
      expect(moreButton()).toBeOnTheScreen();
    },
  );
});

describe('More', () => {
  beforeEach(() => resize(390));

  test('opens a tab that has no place, which then takes the last one', async () => {
    const app = await agents.open('/devices');
    expect(namesOnBar()).toEqual(['Devices', 'Notifications', 'App Control', 'Agents', 'Shell']);
    const sheet = await openMore();
    for (const title of ['Message', 'Storage', 'Crons'])
      expect(sheet.getByRole('button', { name: title })).toBeOnTheScreen();
    expect(sheet.queryByRole('button', { name: 'Shell' })).not.toBeOnTheScreen();

    fireEvent.press(sheet.getByRole('button', { name: 'Crons' }));
    await waitFor(() => expect(app.getPathname()).toBe('/crons'));
    await sheetClosed();
    expectOpen('Crons');
    expect(namesOnBar()).toEqual(['Devices', 'Notifications', 'App Control', 'Agents', 'Crons']);

    pressTab('Devices');
    await waitFor(() => expect(app.getPathname()).toBe('/devices'));
    expect(namesOnBar()).toEqual(['Devices', 'Notifications', 'App Control', 'Agents', 'Shell']);
  });

  test('offers the tab that lost its place', async () => {
    const app = await agents.open('/storage');
    const sheet = await openMore();
    fireEvent.press(sheet.getByRole('button', { name: 'Shell' }));
    await waitFor(() => expect(app.getPathname()).toBe('/shell'));
    expectOpen('Shell');
  });

  test('closed without a choice, it changes nothing and opens again', async () => {
    const app = await agents.open('/message');
    await openMore();
    await closeSheet('more-tabs-sheet');
    expect(app.getPathname()).toBe('/message');
    expectOpen('Message');
    expect((await openMore()).getByRole('button', { name: 'Storage' })).toBeOnTheScreen();
  });

  test('double presses open one sheet and one page', async () => {
    const app = await agents.open('/devices');
    fireEvent.press(moreButton());
    await openMore();
    fireEvent.press(choice('Storage'));
    fireEvent.press(choice('Storage'));
    await waitFor(() => expect(app.getPathname()).toBe('/storage'));
    await sheetClosed();
    pressTab('Devices');
    await agents.wait(1_000);
    expect(app.getPathname()).toBe('/devices');
  });

  test('a choice still opens after the window became wide enough for every tab', async () => {
    const app = await agents.open('/devices');
    await openMore();
    resize(1280);
    expect(screen.queryByRole('button', { name: 'More tabs' })).not.toBeOnTheScreen();
    fireEvent.press(choice('Crons'));
    await waitFor(() => expect(app.getPathname()).toBe('/crons'));
    await sheetClosed();
    expect(tabsOnBar()).toHaveLength(tabs.length);
  });

  test('is not one of the tabs for a screen reader', async () => {
    await agents.open('/devices');
    expect(within(bar()).queryByRole('button')).not.toBeOnTheScreen();
  });
});

test.each([768, 1280])('a window of %i pixels shows every tab without More', async (width) => {
  resize(width);
  await agents.open('/crons');
  expect(namesOnBar()).toEqual(tabs.map(({ title }) => title));
  expect(screen.queryByRole('button', { name: 'More tabs' })).not.toBeOnTheScreen();
  expectOpen('Crons');
});

describe('large text', () => {
  test('leaves fewer tabs from the first picture on', async () => {
    resize(320, 2);
    await agents.open('/notifications');
    expect(namesOnBar()).toEqual(['Devices', 'Notifications', 'Agents']);
    expectOpen('Notifications');
  });

  test('that grows while a page is open keeps its tab and the agents', async () => {
    resize(390);
    await agents.open('/crons');
    measureLabels(64);
    expect(tabsOnBar()).toHaveLength(5);
    measureLabels(129);
    expect(namesOnBar()).toEqual(['Devices', 'Notifications', 'Crons', 'Agents']);
    measureLabels(240);
    expect(namesOnBar()).toEqual(['Crons', 'Agents']);
    expectOpen('Crons');
    measureLabels(64);
    expect(tabsOnBar()).toHaveLength(5);
  });
});

test.each(['light', 'dark'] as const)('the texts are readable on the %s theme', async (theme) => {
  act(() => useThemeStore.setState({ theme }));
  resize(320);
  await agents.open('/crons');
  await waitFor(() => expect(within(bar()).getByText('2')).toBeOnTheScreen());
  const texts = paintedText(tamaguiConfig.themes[theme].background.val, 'tab-list');
  expect(texts.map(({ text }) => text)).toEqual(expect.arrayContaining(['Crons', '2']));
  expect(texts.filter(({ contrast }) => contrast < readable)).toEqual([]);
});

test('the bar works while the hub does not say what waits', async () => {
  resize(390);
  agents.hub.fail('get', '/agent-approvals', 500);
  const app = await agents.open('/crons');
  expect(within(bar()).getByRole('tab', { name: 'Agents' })).toBeOnTheScreen();
  pressTab('Agents');
  await waitFor(() => expect(app.getPathname()).toBe('/agents'));
  expectOpen('Agents');
});
