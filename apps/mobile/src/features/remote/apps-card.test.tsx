import type { DeviceApp } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { answerAsConnected, openShellTab, phone } from '@/testing/open-shell-tab';

const hub = installFakeHub();
const appsPath = '/devices/{deviceId}/apps';
const actionPath = '/devices/{deviceId}/apps/{package}/actions';

const music: DeviceApp = { package: 'com.example.music', name: 'Music' };
const nameless: DeviceApp = { package: 'org.example.tool' };
const settings: DeviceApp = { package: 'com.android.settings', name: 'Settings', system: true };

const row = (name: string) => screen.findByRole('button', { name });
const rows = () =>
  screen.getAllByRole('button', { name: /example|Settings, / }).map((found): unknown => {
    const { 'aria-label': label } = found.props as Record<string, unknown>;
    return label;
  });
const press = (name: string) => fireEvent.press(screen.getByRole('button', { name }));
const actions = () =>
  hub.requests
    .filter(({ path }) => path.endsWith('/actions'))
    .map(({ path, body }) => [path, (body as { action: string }).action]);

beforeEach(() => {
  answerAsConnected(hub);
  hub.answer('get', appsPath, { items: [music, nameless, settings] });
  hub.respond('post', actionPath, () => new Response(null, { status: 204 }));
});

test('the apps are listed as the phone used them, with a package where a name is missing', async () => {
  await openShellTab(hub, 'Tools');
  expect(await row('Music, com.example.music')).toBeOnTheScreen();
  expect(rows()).toEqual([
    'Music, com.example.music',
    'org.example.tool',
    'Settings, com.android.settings',
  ]);
});

test('an app is found by its name and by its package', async () => {
  await openShellTab(hub, 'Tools');
  await row('Music, com.example.music');
  const search = screen.getByLabelText('Search apps');
  fireEvent.changeText(search, 'mus');
  expect(rows()).toEqual(['Music, com.example.music']);
  fireEvent.changeText(search, 'TOOL');
  expect(rows()).toEqual(['org.example.tool']);
  fireEvent.changeText(search, 'nothing');
  expect(screen.getByText('No app has this name.')).toBeOnTheScreen();
});

test('a tap shows what can be done, and one more does it', async () => {
  await openShellTab(hub, 'Tools');
  expect(screen.queryByRole('button', { name: 'Stop: Music' })).toBeNull();
  fireEvent.press(await row('Music, com.example.music'));
  press('Stop: Music');
  expect(await screen.findByText('Music was stopped')).toBeOnTheScreen();
  press('Open: Music');
  expect(await screen.findByText('Music is open on phone')).toBeOnTheScreen();
  press('App info: Music');
  expect(await screen.findByText('phone shows the page of Music')).toBeOnTheScreen();
  const path = `/devices/${phone.id}/apps/com.example.music/actions`;
  expect(actions()).toEqual([
    [path, 'stop'],
    [path, 'open'],
    [path, 'info'],
  ]);
});

test('an app is only uninstalled after a yes to a question that names the phone', async () => {
  await openShellTab(hub, 'Tools');
  fireEvent.press(await row('Music, com.example.music'));
  press('Uninstall: Music');
  expect(await screen.findByText(/Music and its data are removed from phone/)).toBeOnTheScreen();
  press('Cancel');
  await waitFor(() => expect(screen.queryByTestId('confirm-sheet')).not.toBeOnTheScreen());
  expect(actions()).toEqual([]);

  press('Uninstall: Music');
  await screen.findByText(/are removed from phone/);
  const question = within(screen.getByTestId('confirm-sheet'));
  fireEvent.press(question.getByRole('button', { name: 'Uninstall' }));
  expect(await screen.findByText('Music was removed from phone')).toBeOnTheScreen();
  expect(actions()).toHaveLength(1);
  await waitFor(() =>
    expect(rows()).toEqual(['org.example.tool', 'Settings, com.android.settings']),
  );
});

test('an app that came with the phone cannot be uninstalled', async () => {
  await openShellTab(hub, 'Tools');
  fireEvent.press(await row('Settings, com.android.settings'));
  expect(screen.getByRole('button', { name: 'Stop: Settings' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Uninstall: Settings' })).toBeNull();
  expect(screen.getByText(/came with the phone/)).toBeOnTheScreen();
});

test('a long list is shown in parts', async () => {
  const items = Array.from({ length: 70 }, (_, index) => ({ package: `com.example.app${index}` }));
  hub.answer('get', appsPath, { items });
  await openShellTab(hub, 'Tools');
  await row('com.example.app0');
  expect(rows()).toHaveLength(20);
  press('Show more (50 left)');
  expect(rows()).toHaveLength(60);
  press('Show more (10 left)');
  expect(rows()).toHaveLength(70);
  expect(screen.queryByRole('button', { name: /^Show more/ })).toBeNull();
});

test('it says that the phone is asked, and that it has nothing to show', async () => {
  const asking = createGate();
  hub.answer('get', appsPath, async () => {
    await asking.pass();
    return { items: [] };
  });
  await openShellTab(hub, 'Tools');
  expect(await screen.findByText('Asking the phone for its apps…')).toBeOnTheScreen();
  act(asking.open);
  expect(await screen.findByText('The phone has no apps to show.')).toBeOnTheScreen();
});

test('a phone that cannot be reached says why, and is asked again', async () => {
  const type = 'urn:tsynapse:adb:not-ready';
  hub.fail('get', appsPath, 503, { type, detail: 'the device is not ready for ADB yet' });
  await openShellTab(hub, 'Tools');
  expect(await screen.findByText('The device is not ready for ADB yet.')).toBeOnTheScreen();
  hub.answer('get', appsPath, { items: [music] });
  press('Try again');
  expect(await row('Music, com.example.music')).toBeOnTheScreen();
});

test('an action that failed names the app and keeps the list', async () => {
  hub.fail('post', actionPath, 409, { detail: 'the app has nothing to open' });
  await openShellTab(hub, 'Tools');
  fireEvent.press(await row('org.example.tool'));
  press('Open: org.example.tool');
  expect(await screen.findByText('Nothing was done with org.example.tool')).toBeOnTheScreen();
  expect(screen.getByText('the app has nothing to open')).toBeOnTheScreen();
  expect(rows()).toContain('org.example.tool');
});
