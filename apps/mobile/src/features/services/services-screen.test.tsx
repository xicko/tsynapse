import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { tsynapseNative, type BackgroundServices } from 'tsynapse-native';

import { installFakeHub } from '@/testing/fake-hub';
import { changeTailnet, phone, resetPhone } from '@/testing/fake-phone';
import { rootIs } from '@/testing/phone-states';
import { changeTailscaleCheck } from '@/testing/fake-tailscale-check';
import { renderWithHub } from '@/testing/render-with-hub';
import { clockTime } from '@/time/format-time';

import { ServicesScreen } from './services-screen';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();

beforeEach(resetPhone);

afterEach(() => jest.restoreAllMocks());

const open = () => renderWithHub(hub, <ServicesScreen />);

test('says that everything is set up', async () => {
  open();
  expect(screen.getByText('Reading the services…')).toBeOnTheScreen();
  expect(await screen.findByRole('button', { name: 'Send to the hub: Allowed' })).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Show them here: Allowed' })).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Battery use: Not restricted' })).toBeOnTheScreen();
  expect(screen.getByRole('switch', { name: 'Stay connected' })).toBeChecked();
  expect(screen.queryByText(/restricted setting/i)).toBeNull();
  expect(screen.queryByText(/Firebase/)).toBeNull();
  expect(screen.queryByText(/for the hub\./)).toBeNull();
});

test('leads to the setting that is missing', async () => {
  phone.state = { ...phone.state, mirrorAllowed: false, batteryUnrestricted: false };
  open();
  const access = { name: 'Send to the hub: Not allowed' };
  await screen.findByRole('button', access);
  expect(screen.queryByText(/Allow restricted/)).toBeNull();
  fireEvent.press(screen.getByRole('button', access));
  expect(screen.getByText(/Allow restricted settings/)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'App info' }));
  fireEvent.press(screen.getByRole('button', { name: 'Battery use: Restricted' }));
  expect(phone.calls).toEqual(['mirror settings', 'app info', 'battery question']);
});

test('shows a permission as soon as it is given', async () => {
  phone.state = { ...phone.state, notificationsAllowed: false };
  open();
  fireEvent.press(await screen.findByRole('button', { name: 'Show them here: Not allowed' }));
  expect(await screen.findByRole('button', { name: 'Show them here: Allowed' })).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Show them here: Allowed' }));
  expect(phone.calls).toEqual(['notification settings']);
});

test('leads to the switch that lets approvals through Do Not Disturb', async () => {
  open();
  const label = 'Requests during Do Not Disturb';
  fireEvent.press(await screen.findByRole('button', { name: `${label}: Silenced` }));
  expect(phone.calls).toEqual(['approval settings']);
});

test('leads to the switch that lets one-time codes through Do Not Disturb', async () => {
  open();
  const label = 'One-time codes during Do Not Disturb';
  fireEvent.press(await screen.findByRole('button', { name: `${label}: Silenced` }));
  expect(phone.calls).toEqual(['code settings']);
});

test('leads to the switch of the lasting notification for agents', async () => {
  phone.state = { ...phone.state, showsAgentsAtWork: false };
  open();
  fireEvent.press(await screen.findByRole('button', { name: 'Agents at work: Off' }));
  expect(phone.calls).toEqual(['at work settings']);
});

test('says when a build cannot receive messages and what waits', async () => {
  phone.state = { ...phone.state, pushSetUp: false, waitingNotifications: 3 };
  open();
  expect(await screen.findByText(/^Without Firebase/)).toBeOnTheScreen();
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

test('one-time codes that Android hides come with a command on a phone without root', async () => {
  phone.state = { ...phone.state, oneTimeCodesHidden: true };
  open();
  const row = await screen.findByRole('button', { name: 'One-time codes: Hidden' });
  expect(screen.queryByText(/^adb shell/)).toBeNull();
  expect(row).toBeCollapsed();
  fireEvent.press(row);
  expect(row).toBeExpanded();
  expect(
    await screen.findByText(/^adb shell cmd appops set com\.example\.tsynapse RECEIVE_/),
  ).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Copy command' })).toBeOnTheScreen();
  expect(screen.queryByRole('switch', { name: 'Send one-time codes' })).toBeNull();
});

test('the command is open at once when codes are missed', async () => {
  phone.state = { ...phone.state, oneTimeCodesHidden: true, missesOneTimeCodes: true };
  open();
  expect(await screen.findByRole('button', { name: 'One-time codes: Hidden' })).toBeExpanded();
  expect(screen.getByRole('button', { name: 'Copy command' })).toBeOnTheScreen();
});

test('the connection service and its notices can be switched off', async () => {
  open();
  const notices = () => screen.queryByRole('switch', { name: 'Tell when it is lost' });
  fireEvent.press(await screen.findByRole('switch', { name: 'Tell when it is lost' }));
  await waitFor(() => expect(notices()).not.toBeChecked());
  fireEvent.press(screen.getByRole('switch', { name: 'Stay connected' }));
  await waitFor(() => expect(notices()).not.toBeOnTheScreen());
  expect(phone.state).toMatchObject({ connectionService: false, connectionNotices: false });
});

test('large files wait for Wi-Fi until the owner lets them use mobile data', async () => {
  open();
  const large = () => screen.getByRole('switch', { name: 'Large files anywhere' });
  await waitFor(() => expect(large()).not.toBeChecked());
  fireEvent.press(large());
  await waitFor(() => expect(large()).toBeChecked());
  expect(phone.state.largeFilesOverMobileData).toBe(true);
});

test('other devices may answer messages only after the owner turned it on', async () => {
  open();
  const answers = () => screen.getByRole('switch', { name: 'Answer elsewhere' });
  expect(await screen.findByText(/but not answer\.$/)).toBeOnTheScreen();
  expect(answers()).not.toBeChecked();
  fireEvent.press(answers());
  await waitFor(() => expect(answers()).toBeChecked());
  expect(phone.state.takesAnswersFromElsewhere).toBe(true);
  expect(screen.getByText(/in your name\.$/)).toBeOnTheScreen();
});

test('the phone fetches its files until the owner turns that off', async () => {
  open();
  const fetch = () => screen.getByRole('switch', { name: 'Fetch sent files' });
  await waitFor(() => expect(fetch()).toBeChecked());
  fireEvent.press(fetch());
  await waitFor(() => expect(fetch()).not.toBeChecked());
  expect(phone.state.fetchesFiles).toBe(false);
});

test.each([
  ['Stay connected', /about every 15 minutes/],
  ['Fetch sent files', /^Pictures go to Pictures/],
])('tells more about "%s" and changes nothing', async (label, fact) => {
  open();
  fireEvent.press(await screen.findByRole('button', { name: `About ${label}` }));
  expect(await screen.findByText(fact)).toBeOnTheScreen();
  expect(phone.calls).toEqual([]);
});

test('says when Tailscale was last started again', async () => {
  const at = Date.now() - 60_000;
  const deed = 'tailscale-started';
  const root = rootIs('on', { done: [{ deed, at, detail: null }] });
  phone.state = { ...phone.state, root };
  open();
  expect(
    await screen.findByText(`Tailscale restarted, ${clockTime(at, Date.now())}`),
  ).toBeOnTheScreen();
});

test('an old Android that cannot save into the folders does not offer to fetch', async () => {
  phone.state = { ...phone.state, savesIntoFolders: false };
  open();
  await screen.findByRole('switch', { name: 'Large files anywhere' });
  expect(screen.queryByRole('switch', { name: 'Fetch sent files' })).toBeNull();
});

test('Tailscale can be opened, connected and, after a yes, disconnected', async () => {
  open();
  fireEvent.press(await screen.findByRole('button', { name: 'Open Tailscale' }));
  fireEvent.press(screen.getByRole('button', { name: 'Connect' }));
  expect(await screen.findByText('Asked Tailscale to connect')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Disconnect' }));
  fireEvent.press(
    within(await screen.findByTestId('confirm-sheet')).getByRole('button', { name: 'Cancel' }),
  );
  await waitFor(() => expect(screen.queryByTestId('confirm-sheet')).not.toBeOnTheScreen());
  expect(phone.calls).toEqual(['tailscale', 'connect']);
  fireEvent.press(screen.getByRole('button', { name: 'Disconnect' }));
  fireEvent.press(
    within(await screen.findByTestId('confirm-sheet')).getByRole('button', { name: 'Disconnect' }),
  );
  expect(await screen.findByText('Asked Tailscale to disconnect')).toBeOnTheScreen();
  expect(phone.calls).toEqual(['tailscale', 'connect', 'disconnect']);
});

test('offers and promises nothing for Tailscale without its app', async () => {
  phone.state = { ...phone.state, tailscaleInstalled: false };
  open();
  await screen.findByRole('switch', { name: 'Stay connected' });
  expect(screen.queryByText('Tailscale')).toBeNull();
  expect(screen.queryByRole('button', { name: 'Connect' })).toBeNull();
});

test('says so when the phone has no such settings screen', async () => {
  phone.hasSettingsScreens = false;
  open();
  fireEvent.press(await screen.findByRole('button', { name: 'Battery use: Not restricted' }));
  expect(await screen.findByText('Could not open this screen')).toBeOnTheScreen();
});

test('a failure can be tried again', async () => {
  const services = tsynapseNative.services as BackgroundServices;
  const read = jest.spyOn(services, 'readState').mockRejectedValue(new Error('no database'));
  open();
  expect(await screen.findByText('Could not read the services')).toBeOnTheScreen();
  read.mockResolvedValue(phone.state);
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  expect(await screen.findByText('Battery use')).toBeOnTheScreen();
});

test('adds a widget to the home screen, or says how to do it', async () => {
  open();
  fireEvent.press(await screen.findByRole('button', { name: 'Add the devices widget' }));
  fireEvent.press(screen.getByRole('button', { name: 'Add the widget for agents' }));
  phone.takesWidget = false;
  fireEvent.press(screen.getByRole('button', { name: 'Add the widget for agents that wait' }));
  expect(phone.calls).toEqual(['add devices', 'add agents', 'add requests']);
  expect(await screen.findByText('Hold the home screen and choose Widgets.')).toBeOnTheScreen();
});

test('offers no widget when the home screen cannot take one from an app', async () => {
  phone.launcherAddsWidgets = false;
  open();
  expect(await screen.findByText('Hold the home screen and choose Widgets.')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /widget/ })).not.toBeOnTheScreen();
});

test('says when the last message arrived', async () => {
  const friday = new Date(2026, 0, 2, 18, 40).getTime();
  phone.state = { ...phone.state, lastMessageAt: friday };
  open();
  expect(
    await screen.findByRole('button', { name: /^Send a test, last message .*18:40$/ }),
  ).toBeOnTheScreen();
});

test('tells of an exit node while Tailscale is on', async () => {
  const throughExitNode = /goes through an exit node/;
  open();
  await screen.findByRole('button', { name: 'Disconnect' });
  expect(screen.queryByText(throughExitNode)).toBeNull();
  await changeTailscaleCheck('EXIT_NODE');
  expect(await screen.findByText(throughExitNode)).toBeOnTheScreen();
  act(() => changeTailnet('off'));
  await waitFor(() => expect(screen.queryByText(throughExitNode)).not.toBeOnTheScreen());
});
