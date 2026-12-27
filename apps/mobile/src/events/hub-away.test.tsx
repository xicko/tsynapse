import { act, fireEvent, screen } from '@testing-library/react-native';

import { ComputerList } from '@/testing/computer-list';
import { ConnectionTitle } from '@/navigation/connection-title';
import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub } from '@/testing/fake-hub';
import { changeTailnet, phone, resetPhone } from '@/testing/fake-phone';
import { FakeSocket } from '@/testing/fake-socket';
import { changeTailscaleCheck } from '@/testing/fake-tailscale-check';
import { regionAround } from '@/testing/region-around';
import { renderWithHub } from '@/testing/render-with-hub';

import { ConnectionWatch } from './connection-watch';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const appState = installFakeAppState();
const wait = (time: number) => act(() => jest.advanceTimersByTimeAsync(time));
const button = (name: string | RegExp) => screen.queryByRole('button', { name });

beforeEach(() => {
  jest.useFakeTimers({ now: new Date(2026, 5, 10, 12) });
  resetPhone();
  hub.answer('get', '/nodes', { items: [] });
});
afterEach(() => jest.useRealTimers());

const open = () =>
  renderWithHub(
    hub,
    <ConnectionWatch>
      <ConnectionTitle>Computers</ConnectionTitle>
      <ComputerList />
    </ConnectionWatch>,
  );

test('Tailscale that is off is named at once, and the page fills once it is on', async () => {
  phone.tailnet = 'off';
  hub.reachable = false;
  open();
  expect(screen.getByText('Tailscale is off')).toBeOnTheScreen();
  expect(phone.calls).toEqual(['connect if off']);
  fireEvent.press(screen.getByRole('button', { name: 'Connect' }));
  fireEvent.press(screen.getByRole('button', { name: 'Open Tailscale' }));
  expect(phone.calls).toEqual(['connect if off', 'connect', 'tailscale']);
  await wait(5_000);
  expect(button(/^Tailscale is off/)).toBeOnTheScreen();

  hub.reachable = true;
  const attempts = FakeSocket.opened.length;
  act(() => changeTailnet('ok'));
  expect(FakeSocket.opened).toHaveLength(attempts + 1);
  await hub.connect();
  await wait(100);
  expect(screen.getByText('No computers yet')).toBeOnTheScreen();
  expect(button(/^Tailscale is off/)).toBeNull();
});

test('without the app of Tailscale there is no button that could not work', () => {
  phone.tailnet = 'off-without-app';
  hub.reachable = false;
  open();
  expect(screen.getByText(/its app is not on this phone/)).toBeOnTheScreen();
  expect(button('Connect')).toBeNull();
});

test('a tailnet that goes off ends the socket, and coming back looks again', async () => {
  open();
  await hub.connect();
  await wait(100);
  act(() => changeTailnet('off'));
  await wait(5_000);
  expect(button(/^Tailscale is off/)).toBeOnTheScreen();
  expect(screen.getByText('No computers yet')).toBeOnTheScreen();

  appState.change('background');
  phone.tailnet = 'ok';
  appState.change('active');
  await hub.connect();
  await wait(100);
  expect(button(/^Tailscale is off/)).toBeNull();
});

test('a rooted phone whose Tailscale has no VPN is connected, whatever the check says', async () => {
  open();
  await hub.connect();
  await wait(100);
  await changeTailscaleCheck('NONE');
  await wait(5_000);
  expect(screen.getByText('No computers yet')).toBeOnTheScreen();
  expect(button(/^Tailscale is off/)).toBeNull();
  hub.reachable = false;
  hub.disconnect();
  await wait(5_000);
  expect(button(/^No connection/)).toBeOnTheScreen();
});

test('a silent hub is named after a few seconds, with its last answer', async () => {
  hub.fail('get', '/nodes', 500);
  const first = open();
  await hub.connect();
  await wait(60_000);
  appState.change('background');
  first.unmount();

  jest.setSystemTime(new Date(2026, 5, 10, 15, 1));
  hub.respond('get', '/nodes', () => new Promise(() => undefined));
  appState.change('active');
  open();
  await wait(3_000);
  expect(screen.queryByText('The hub cannot be reached')).toBeNull();
  await wait(2_000);
  expect(screen.getByText('The hub cannot be reached')).toBeOnTheScreen();
  expect(screen.getByText(/^Its last answer came at 12:01\. /)).toBeOnTheScreen();
});

test('a page that names the missing hub says it for its title, too', async () => {
  hub.reachable = false;
  open();
  await wait(5_000);
  expect(regionAround(screen.getByText('The hub cannot be reached'))).toBe('assertive');
  expect(regionAround(button(/^No connection/))).toBe('none');
});

test('the title says it where the page still shows what it has', async () => {
  open();
  await hub.connect();
  await wait(100);
  hub.reachable = false;
  hub.disconnect();
  await wait(5_000);
  expect(screen.getByText('No computers yet')).toBeOnTheScreen();
  expect(regionAround(button(/^No connection/))).toBe('polite');
});

test('a refusal stays on the page when the live connection is missing', async () => {
  hub.fail('get', '/nodes', 403, { detail: 'this device may not see the computers' });
  open();
  await wait(5_000);
  expect(button(/^No connection/)).toBeOnTheScreen();
  expect(screen.getByText('Not allowed')).toBeOnTheScreen();
  expect(screen.getByText('This device may not see the computers.')).toBeOnTheScreen();
});

test('a slow answer still fills the page', async () => {
  let answer: (response: Response) => void = () => undefined;
  hub.respond('get', '/nodes', () => new Promise((resolve) => (answer = resolve)));
  open();
  await wait(15_000);
  expect(screen.getByText('The hub cannot be reached')).toBeOnTheScreen();
  act(() => answer(Response.json({ items: [] })));
  await wait(100);
  expect(screen.getByText('No computers yet')).toBeOnTheScreen();
});
