import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { tsynapseNative, type BackgroundServices } from 'tsynapse-native';

import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { renderWithHub } from '@/testing/render-with-hub';

import { ServicesScreen } from './services-screen';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();

beforeEach(resetPhone);

afterEach(() => jest.restoreAllMocks());

const open = () => renderWithHub(hub, <ServicesScreen />);

test('says that everything is set up', async () => {
  open();
  expect(screen.getByText('Reading the services…')).toBeOnTheScreen();
  expect(
    await screen.findByRole('button', { name: 'Notification access: Allowed' }),
  ).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Notifications: Allowed' })).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Battery use: Not restricted' })).toBeOnTheScreen();
  expect(screen.getByRole('switch', { name: 'Keep this phone connected' })).toBeChecked();
  expect(screen.queryByText(/restricted setting/)).toBeNull();
  expect(screen.queryByText(/Firebase/)).toBeNull();
  expect(screen.queryByText(/for the hub\./)).toBeNull();
});

test('leads to the setting that is missing', async () => {
  phone.state = { ...phone.state, mirrorAllowed: false, batteryUnrestricted: false };
  open();
  fireEvent.press(await screen.findByRole('button', { name: 'Notification access: Not allowed' }));
  fireEvent.press(screen.getByRole('button', { name: 'App Info' }));
  fireEvent.press(screen.getByRole('button', { name: 'Battery use: Restricted' }));
  expect(phone.calls).toEqual(['mirror settings', 'app info', 'battery question']);
  expect(screen.getByText(/Allow restricted settings/)).toBeOnTheScreen();
});

test('shows a permission as soon as it is given', async () => {
  phone.state = { ...phone.state, notificationsAllowed: false };
  open();
  fireEvent.press(await screen.findByRole('button', { name: 'Notifications: Not allowed' }));
  expect(await screen.findByRole('button', { name: 'Notifications: Allowed' })).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Notifications: Allowed' }));
  expect(phone.calls).toEqual(['notification settings']);
});

test('leads to the switch that lets approvals through Do Not Disturb', async () => {
  open();
  const label = 'Approvals during Do Not Disturb';
  fireEvent.press(await screen.findByRole('button', { name: `${label}: Silenced` }));
  expect(phone.calls).toEqual(['approval settings']);
});

test('says when a build cannot receive messages and what waits', async () => {
  phone.state = { ...phone.state, pushSetUp: false, waitingNotifications: 3 };
  open();
  expect(await screen.findByText(/no Firebase settings/)).toBeOnTheScreen();
  expect(screen.getByText('3 notifications wait for the hub.')).toBeOnTheScreen();
});

test('says since when notifications wait and what was left out', async () => {
  const friday = new Date(2026, 0, 2, 18, 40).getTime();
  phone.state = {
    ...phone.state,
    waitingNotifications: 312,
    waitingSince: friday,
    leftOut: [
      { appName: 'Chat', count: 38, firstAt: friday, lastAt: friday },
      { appName: 'Mail', count: 2, firstAt: friday - 60_000, lastAt: friday },
    ],
  };
  open();
  expect(
    await screen.findByText(/^312 notifications wait for the hub, the oldest from .+\.$/),
  ).toBeOnTheScreen();
  expect(screen.getByText(/^40 were left out, .+ \(Chat 38, Mail 2\)\./)).toBeOnTheScreen();
});

describe('one-time codes that Android hides', () => {
  const allow = 'Allow one-time codes with root';

  test('are shown again with root, but only after a press', async () => {
    phone.state = { ...phone.state, oneTimeCodesHidden: true, rootCanShowCodes: true };
    open();
    const button = await screen.findByRole('button', { name: allow });
    expect(phone.rootCalls).toEqual([]);
    fireEvent.press(button);
    expect(await screen.findByText('One-time codes reach the hub now')).toBeOnTheScreen();
    await waitFor(() =>
      expect(screen.queryByRole('button', { name: allow })).not.toBeOnTheScreen(),
    );
    expect(phone.rootCalls).toEqual(['show codes']);
  });

  test('stay hidden when root is refused, and the screen says why', async () => {
    phone.state = { ...phone.state, oneTimeCodesHidden: true, rootCanShowCodes: true };
    phone.codes = () => Promise.resolve('refused');
    open();
    fireEvent.press(await screen.findByRole('button', { name: allow }));
    expect(await screen.findByText('Root was not allowed for tsynapse.')).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: allow })).toBeEnabled();
  });

  test('come with a command on a phone without root', async () => {
    phone.state = { ...phone.state, oneTimeCodesHidden: true };
    open();
    expect(
      await screen.findByText(/^adb shell cmd appops set com\.example\.tsynapse RECEIVE_/),
    ).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Copy command' })).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: allow })).toBeNull();
  });
});

test('the connection service and its notices can be switched off', async () => {
  open();
  const notices = () => screen.queryByRole('switch', { name: 'Tell me when the hub is lost' });
  fireEvent.press(await screen.findByRole('switch', { name: 'Tell me when the hub is lost' }));
  await waitFor(() => expect(notices()).not.toBeChecked());
  fireEvent.press(screen.getByRole('switch', { name: 'Keep this phone connected' }));
  await waitFor(() => expect(notices()).not.toBeOnTheScreen());
  expect(phone.state).toMatchObject({ connectionService: false, connectionNotices: false });
});

test('large files wait for Wi-Fi until the owner lets them use mobile data', async () => {
  open();
  const large = () => screen.getByRole('switch', { name: 'Large files over mobile data' });
  expect(
    await screen.findByText(/more than 100 MB left waits for Wi-Fi\. A metered/),
  ).toBeOnTheScreen();
  expect(large()).not.toBeChecked();
  fireEvent.press(large());
  await waitFor(() => expect(large()).toBeChecked());
  expect(phone.state.largeFilesOverMobileData).toBe(true);
  expect(screen.getByText(/^Files of any size use mobile data\..+100 MB/)).toBeOnTheScreen();
});

test('the phone fetches its files until the owner turns that off', async () => {
  open();
  const fetch = () => screen.getByRole('switch', { name: 'Fetch files sent to this phone' });
  expect(await screen.findByText(/^Your other devices can choose this phone/)).toBeOnTheScreen();
  expect(fetch()).toBeChecked();
  fireEvent.press(fetch());
  await waitFor(() => expect(fetch()).not.toBeChecked());
  expect(phone.state.fetchesFiles).toBe(false);
  expect(screen.getByText(/^Your other devices cannot choose this phone/)).toBeOnTheScreen();
});

test('an old Android that cannot save into the folders does not offer to fetch', async () => {
  phone.state = { ...phone.state, savesIntoFolders: false };
  open();
  await screen.findByText('File transfers');
  expect(screen.queryByText('Fetch files sent to this phone')).toBeNull();
});

test('Tailscale can be opened, connected and disconnected', async () => {
  open();
  fireEvent.press(await screen.findByRole('button', { name: 'Open Tailscale' }));
  fireEvent.press(screen.getByRole('button', { name: 'Connect' }));
  expect(await screen.findByText('Asked Tailscale to connect')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Disconnect' }));
  expect(await screen.findByText('Asked Tailscale to disconnect')).toBeOnTheScreen();
  expect(phone.calls).toEqual(['tailscale', 'connect', 'disconnect']);
});

test('offers and promises nothing for Tailscale without its app', async () => {
  phone.state = { ...phone.state, tailscaleInstalled: false };
  open();
  expect(await screen.findByText(/The Tailscale app is not on this phone/)).toBeOnTheScreen();
  expect(screen.getByText('About every 15 minutes it looks for the hub.')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Connect' })).toBeNull();
});

test('says so when the phone has no such settings screen', async () => {
  phone.hasSettingsScreens = false;
  open();
  fireEvent.press(await screen.findByRole('button', { name: 'Battery use: Not restricted' }));
  expect(await screen.findByText('This screen could not be opened')).toBeOnTheScreen();
});

test('a failure can be tried again', async () => {
  const services = tsynapseNative.services as BackgroundServices;
  const read = jest.spyOn(services, 'readState').mockRejectedValue(new Error('no database'));
  open();
  expect(await screen.findByText('Could not read the services')).toBeOnTheScreen();
  read.mockResolvedValue(phone.state);
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  expect(await screen.findByText('Connection service')).toBeOnTheScreen();
});

test('adds a widget to the home screen, or says how to do it', async () => {
  open();
  fireEvent.press(await screen.findByRole('button', { name: 'Add the devices widget' }));
  phone.takesWidget = false;
  fireEvent.press(screen.getByRole('button', { name: 'Add the widget for agents that wait' }));
  expect(phone.calls).toEqual(['add devices', 'add requests']);
  expect(await screen.findByText('Hold the home screen and choose Widgets.')).toBeOnTheScreen();
});

test('offers no widget when the home screen cannot take one from an app', async () => {
  phone.launcherAddsWidgets = false;
  open();
  expect(await screen.findByText(/choose Widgets to find them/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /widget/ })).not.toBeOnTheScreen();
});

test('says when the last message arrived', async () => {
  const friday = new Date(2026, 0, 2, 18, 40).getTime();
  phone.state = { ...phone.state, lastMessageAt: friday };
  open();
  expect(await screen.findByText(/^Last message of the hub: .*18:40$/)).toBeOnTheScreen();
});
