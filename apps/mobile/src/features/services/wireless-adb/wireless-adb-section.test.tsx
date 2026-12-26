import type { Device, FoundAdbPort, UpdateDeviceConfigInputBody } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';
import type { RootResult, WirelessAdbState } from 'tsynapse-native';

import { useThemeStore } from '@/theme/theme-store';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { phone, resetPhone, rooted, rootIs } from '@/testing/fake-phone';
import { createGate } from '@/testing/gate';
import { paintedText } from '@/testing/painted-text';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';

import { ServicesScreen } from '../services-screen';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const openSwitch = { name: 'Open port 5555 to your tailnet' };
const foundAdbPort: FoundAdbPort = {
  port: 5555,
  source: 'device',
  wirelessDebugging: false,
  foundAt: '2026-01-02T03:04:05Z',
};
let thisPhone: Device;

function store({ body }: FakeRequest) {
  const change = body as UpdateDeviceConfigInputBody;
  const config = { ...thisPhone.config, ...change, adbPort: change.adbPort || undefined };
  thisPhone = { ...thisPhone, config };
  return config;
}

beforeEach(() => {
  resetPhone();
  phone.state = { ...phone.state, root: rootIs('on') };
  thisPhone = createDevice({ id: 'this-phone', current: true });
  const other = createDevice({ id: 'other', config: { adbPort: 5555 } });
  hub.answer('get', '/devices', () => ({ items: [other, thisPhone] }));
  hub.answer('patch', '/devices/{deviceId}/config', store);
});

const changes = () =>
  hub.requests.filter(({ method }) => method === 'PATCH').map(({ path, body }) => ({ path, body }));

async function openScreen(state: Partial<WirelessAdbState> = {}) {
  phone.wirelessAdb = { ...rooted, ...state };
  renderWithHub(hub, <ServicesScreen />);
  await screen.findByText('Wireless ADB');
  await waitFor(() => expect(hub.countOf('get', '/devices')).toBe(1));
}

async function answer(label: string, title: string) {
  fireEvent.press(await screen.findByRole('button', { name: label }));
  await sheetToClose(title);
}

test('a phone without root shows nothing about it', async () => {
  phone.state = { ...phone.state, root: null };
  renderWithHub(hub, <ServicesScreen />);
  expect(await screen.findByText('Connection service')).toBeOnTheScreen();
  await act(() => new Promise((done) => setTimeout(done, 50)));
  expect(screen.queryByText(/ADB|root/i)).toBeNull();
  const askedByOtherSections = ['/nodes', '/devices', '/devices/this-phone/adb/pair'];
  const others = hub.requests.filter(({ path }) => !askedByOtherSections.includes(path));
  expect(others).toEqual([]);
});

test('the port opens only after a yes to what it opens and for whom', async () => {
  await openScreen();
  expect(screen.getByRole('switch', openSwitch)).not.toBeChecked();
  fireEvent.press(screen.getByRole('switch', openSwitch));
  const question = await screen.findByText(/opens port 5555/);
  expect(question).toHaveTextContent(/every device on your tailnet/i);
  expect(question).toHaveTextContent(/full control of the phone without another question/);
  expect(question).toHaveTextContent(/Wi-Fi this phone is on can see that ADB runs/);
  expect(question).toHaveTextContent(/until you close it here, also after a restart/);
  expect(question).toHaveTextContent(/small module of this app/);
  expect(phone.rootCalls).toEqual([]);
  await answer('Cancel', 'Open ADB to your tailnet?');
  expect(phone.rootCalls).toEqual([]);

  fireEvent.press(screen.getByRole('switch', openSwitch));
  await answer('Open the port', 'Open ADB to your tailnet?');
  await waitFor(() => expect(screen.getByRole('switch', openSwitch)).toBeChecked());
  expect(phone.rootCalls).toEqual(['open 5555']);
  expect(await screen.findByText('Port 5555 is open to your tailnet')).toBeOnTheScreen();
});

test('the phone tells the hub its port, and the app types nothing', async () => {
  await openScreen();
  fireEvent.press(screen.getByRole('switch', openSwitch));
  await answer('Open the port', 'Open ADB to your tailnet?');
  await waitFor(() => expect(screen.getByRole('switch', openSwitch)).toBeChecked());
  await hub.connect();
  thisPhone = createDevice({ id: 'this-phone', current: true, foundAdbPort });
  hub.publish({ type: 'device.updated', data: { deviceId: 'this-phone' } });
  await waitFor(() => expect(screen.queryByText(/The hub/)).not.toBeOnTheScreen());

  fireEvent.press(screen.getByRole('switch', openSwitch));
  await waitFor(() => expect(screen.getByRole('switch', openSwitch)).not.toBeChecked());
  expect(changes()).toEqual([]);
  expect(phone.rootCalls).toEqual(['open 5555', 'close']);
  expect(screen.queryByText(/The hub/)).not.toBeOnTheScreen();
});

test('closing the port leaves another port that the hub was told alone', async () => {
  thisPhone = createDevice({ id: 'this-phone', current: true, config: { adbPort: 40_123 } });
  await openScreen({ access: 'everywhere' });
  await screen.findByRole('button', { name: 'Close the port' });
  fireEvent.press(screen.getByRole('button', { name: 'Close the port' }));
  await waitFor(() => expect(screen.getByRole('switch', openSwitch)).not.toBeChecked());
  expect(changes()).toEqual([]);
});

test('a port that an old hub did not hear about can be typed for it', async () => {
  await openScreen();
  fireEvent.press(screen.getByRole('switch', openSwitch));
  await answer('Open the port', 'Open ADB to your tailnet?');
  const again = await screen.findByRole('button', { name: 'Tell the hub' });
  expect(screen.getByText('The hub does not know port 5555 yet.')).toBeOnTheScreen();
  fireEvent.press(again);
  await waitFor(() => expect(again).not.toBeOnTheScreen());
  expect(thisPhone.config.adbPort).toBe(5555);
  expect(phone.rootCalls).toEqual(['open 5555']);
});

test('says when another port was typed for this phone', async () => {
  thisPhone = createDevice({
    id: 'this-phone',
    current: true,
    config: { adbPort: 40_123 },
    foundAdbPort,
  });
  await openScreen({ access: 'tailnet' });
  expect(
    await screen.findByText('The hub uses port 40123, because it was typed there.'),
  ).toBeOnTheScreen();
});

test('after a restart the port of the hub can be removed', async () => {
  thisPhone = createDevice({ id: 'this-phone', current: true, config: { adbPort: 5555 } });
  await openScreen();
  const remove = await screen.findByRole('button', { name: 'Remove the port from the hub' });
  fireEvent.press(remove);
  await waitFor(() => expect(remove).not.toBeOnTheScreen());
  expect(changes()).toEqual([{ path: '/devices/this-phone/config', body: { adbPort: 0 } }]);
  expect(phone.rootCalls).toEqual([]);
});

test('works on the phone while the hub is away', async () => {
  hub.reachable = false;
  await openScreen({ access: 'tailnet' });
  fireEvent.press(screen.getByRole('switch', openSwitch));
  await waitFor(() => expect(screen.getByRole('switch', openSwitch)).not.toBeChecked());
  expect(phone.rootCalls).toEqual(['close']);
});

test('asks root once, however often the switch is pressed', async () => {
  const root = createGate();
  phone.root = async () => {
    await root.pass();
    return 'done';
  };
  await openScreen({ access: 'tailnet' });
  fireEvent.press(screen.getByRole('switch', openSwitch));
  fireEvent.press(screen.getByRole('switch', openSwitch));
  expect(await screen.findByText(/Waiting for root/)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('switch', openSwitch));
  expect(phone.rootCalls).toEqual(['close']);
  root.open();
  await waitFor(() => expect(screen.getByRole('switch', openSwitch)).not.toBeChecked());
  expect(screen.queryByText(/Waiting for root/)).toBeNull();
  expect(phone.rootCalls).toEqual(['close']);
});

test.each<[RootResult, RegExp]>([
  ['refused', /Root was not allowed, so nothing changed/],
  ['no-answer', /no answer in time/],
  ['no-tailnet', /Connect Tailscale first/],
  ['unprotected', /lets every computer in without asking/],
  ['not-limited', /could not limit the port/],
  ['not-listening', /does not answer on this port/],
  ['still-open', /could not be closed/],
  ['other-port', /already uses another port/],
  ['port-taken', /Another app on this phone uses this port/],
  ['wrong-module', /build of the app is damaged/],
  ['failed', /did not work/],
])('says what "%s" means and tells the hub nothing', async (result, meaning) => {
  phone.root = () => Promise.resolve(result);
  await openScreen();
  fireEvent.press(screen.getByRole('switch', openSwitch));
  await answer('Open the port', 'Open ADB to your tailnet?');
  expect(await screen.findByText(meaning)).toBeOnTheScreen();
  expect(screen.getByRole('switch', openSwitch)).not.toBeChecked();
  expect(screen.queryByRole('button', { name: 'Developer options' })).toBeNull();
  expect(changes()).toEqual([]);
});

test('an error of the phone is not a success', async () => {
  phone.root = () => Promise.reject(new Error('the module is gone'));
  await openScreen();
  fireEvent.press(screen.getByRole('switch', openSwitch));
  await answer('Open the port', 'Open ADB to your tailnet?');
  expect(await screen.findByText(/did not work/)).toBeOnTheScreen();
  expect(changes()).toEqual([]);
});

test('leads to the developer options while USB debugging is off', async () => {
  phone.root = () => Promise.resolve('debugging-off');
  await openScreen();
  fireEvent.press(screen.getByRole('switch', openSwitch));
  await answer('Open the port', 'Open ADB to your tailnet?');
  fireEvent.press(await screen.findByRole('button', { name: 'Developer options' }));
  expect(phone.calls).toEqual(['developer options']);
});

describe('a port that something else opened to every network', () => {
  const found = { port: 5556, access: 'everywhere' } as const;

  test('can be used as it is once root has seen that it is ADB', async () => {
    await openScreen(found);
    expect(screen.getByText('Port 5556 is open to every network')).toBeOnTheScreen();
    const use = await screen.findByRole('button', { name: 'Use it as it is' });
    fireEvent.press(use);
    await waitFor(() => expect(use).not.toBeOnTheScreen());
    expect(changes()).toEqual([{ path: '/devices/this-phone/config', body: { adbPort: 5556 } }]);
    expect(screen.getByText('The hub uses this port.')).toBeOnTheScreen();
    expect(phone.rootCalls).toEqual(['verify 5556']);
  });

  test('is not given to the hub when another app answers there', async () => {
    phone.root = () => Promise.resolve('port-taken');
    await openScreen(found);
    fireEvent.press(await screen.findByRole('button', { name: 'Use it as it is' }));
    expect(await screen.findByText(/Another app on this phone uses this port/)).toBeOnTheScreen();
    expect(changes()).toEqual([]);
  });

  test('can be limited after a yes, on the same port', async () => {
    await openScreen(found);
    expect(screen.queryByRole('switch', { name: /to your tailnet/ })).toBeNull();
    fireEvent.press(screen.getByRole('button', { name: 'Limit it to your tailnet' }));
    const question = await screen.findByText(/limits port 5556/);
    expect(question).toHaveTextContent(/every device on your tailnet can still reach it/i);
    expect(question).toHaveTextContent(/open it to every network again when the phone restarts/);
    expect(question).toHaveTextContent(/tsynapse then limits it again/);
    expect(phone.rootCalls).toEqual([]);
    await answer('Limit the port', 'Limit ADB to your tailnet?');
    const limited = await screen.findByRole('switch', { name: 'Open port 5556 to your tailnet' });
    expect(limited).toBeChecked();
    expect(phone.rootCalls).toEqual(['open 5556']);
    expect(changes()).toEqual([]);
  });

  test('is not offered to a hub that is away', async () => {
    hub.reachable = false;
    await openScreen(found);
    expect(screen.queryByRole('button', { name: 'Use it as it is' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Close the port' })).toBeEnabled();
  });

  test('keeps its module, and tsynapse adds none of its own', async () => {
    phone.rootFinds = { afterRestart: 'off', otherModule: true };
    await openScreen({ ...found, port: 5555, otherModule: true });
    expect(screen.getByText(/Another module on this phone opens ADB/)).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name: 'Limit it to your tailnet' }));
    await answer('Limit the port', 'Limit ADB to your tailnet?');
    expect(await screen.findByRole('switch', openSwitch)).toBeChecked();
    fireEvent.press(screen.getByRole('switch', openSwitch));
    await waitFor(() => expect(screen.getByRole('switch', openSwitch)).not.toBeChecked());
    fireEvent.press(screen.getByRole('switch', openSwitch));
    expect(await screen.findByText(/module that already opens ADB/)).toBeOnTheScreen();
    await answer('Cancel', 'Open ADB to your tailnet?');
  });
});

test('root finds the port by a press that changes nothing', async () => {
  phone.rootFinds = { port: 5556, access: 'everywhere' };
  await openScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Check with root' }));
  expect(await screen.findByText('Port 5556 is open to every network')).toBeOnTheScreen();
  expect(phone.rootCalls).toEqual(['look']);
  expect(changes()).toEqual([]);
});

describe('a port that stays open', () => {
  test.each<[string, Partial<WirelessAdbState>, RegExp]>([
    ['with the module', { afterRestart: 'on' }, /opens before you unlock the phone/],
    ['without Magisk', { afterRestart: 'unavailable' }, /opens once the phone is unlocked/],
  ])('says when it opens after a restart: %s', async (_, state, meaning) => {
    await openScreen({ access: 'tailnet', keptOpen: true, ...state });
    expect(screen.getByText(meaning)).toBeOnTheScreen();
  });

  test('stays switched on while it waits to be opened again, and can be given up', async () => {
    await openScreen({ keptOpen: true });
    expect(screen.getByRole('switch', openSwitch)).toBeChecked();
    expect(screen.getByText(/tsynapse opens it again by itself/)).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('switch', openSwitch));
    await waitFor(() => expect(screen.getByRole('switch', openSwitch)).not.toBeChecked());
    expect(phone.rootCalls).toEqual(['close']);
  });
});

test.each([rootIs('off'), rootIs('refused'), rootIs('gone')])(
  'nothing can be changed while root is not used: $use',
  async (root) => {
    phone.state = { ...phone.state, root };
    await openScreen({ access: 'tailnet' });
    expect(screen.getByRole('switch', openSwitch)).toBeDisabled();
    expect(screen.getByText('Turn on Use root above to change this.')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Check with root' })).toBeNull();
    expect(phone.rootCalls).toEqual([]);
  },
);

test('no event of the hub touches root', async () => {
  await openScreen();
  await hub.connect();
  thisPhone = createDevice({ id: 'this-phone', current: true, config: { adbPort: 5555 } });
  hub.publish({ type: 'device.updated', data: { deviceId: 'this-phone' } });
  hub.publish({ type: 'settings.updated', data: undefined });
  hub.publish({ type: 'node.updated', data: { nodeId: 'node-1' } });
  hub.publish({ type: 'notification.created', data: { notificationId: '1', deviceId: 'other' } });
  expect(await screen.findByText(/still uses port 5555/)).toBeOnTheScreen();
  expect(phone.rootCalls).toEqual([]);
});

describe.each(['light', 'dark'] as const)('on the %s theme', (theme) => {
  test.each(['tailnet', 'everywhere'] as const)('every text is readable: %s', async (access) => {
    useThemeStore.setState({ theme });
    await openScreen({ access, otherModule: true });
    const texts = paintedText(tamaguiConfig.themes[theme].background.val);
    expect(texts.map(({ text }) => text)).toContain('Wireless ADB');
    expect(texts.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
  });
});
