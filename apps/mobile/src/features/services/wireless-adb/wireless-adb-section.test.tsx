import type { Device, FoundAdbPort, UpdateDeviceConfigInputBody } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';
import type { RootResult, WirelessAdbState } from 'tsynapse-native';

import { useThemeStore } from '@/theme/theme-store';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { phone, resetPhone, rooted } from '@/testing/fake-phone';
import { createGate } from '@/testing/gate';
import { paintedText } from '@/testing/painted-text';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';

import { ServicesScreen } from '../services-screen';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const openSwitch = { name: 'Open port 5555 to your tailnet' };
const restartSwitch = { name: 'Open it again after a restart' };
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
  renderWithHub(hub, <ServicesScreen />);
  expect(await screen.findByText('Connection service')).toBeOnTheScreen();
  await act(() => new Promise((done) => setTimeout(done, 50)));
  expect(screen.queryByText(/ADB|root/i)).toBeNull();
  expect(hub.requests).toEqual([]);
});

test('the port opens only after a yes to what it opens and for whom', async () => {
  await openScreen();
  expect(screen.getByRole('switch', openSwitch)).not.toBeChecked();
  fireEvent.press(screen.getByRole('switch', openSwitch));
  const question = await screen.findByText(/opens port 5555/);
  expect(question).toHaveTextContent(/every device on your tailnet/i);
  expect(question).toHaveTextContent(/full control of the phone without another question/);
  expect(question).toHaveTextContent(/Wi-Fi this phone is on can see that ADB runs/);
  expect(question).toHaveTextContent(/until you close it here or restart the phone/);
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
    expect(question).toHaveTextContent(/limit ends when the phone restarts/);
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

  test('keeps its module, and tsynapse offers none of its own', async () => {
    phone.rootFinds = { afterRestart: 'off', otherModule: true };
    await openScreen({ ...found, port: 5555 });
    fireEvent.press(screen.getByRole('button', { name: 'Limit it to your tailnet' }));
    await answer('Limit the port', 'Limit ADB to your tailnet?');
    expect(await screen.findByRole('switch', openSwitch)).toBeChecked();
    expect(screen.queryByRole('switch', restartSwitch)).toBeNull();
    expect(screen.getByText(/Another module on this phone opens ADB/)).toBeOnTheScreen();
    expect(screen.queryByText(/port closes when the phone restarts/)).toBeNull();
  });
});

describe('what only root knows', () => {
  test('is not shown as a fact', async () => {
    await openScreen({ access: 'tailnet' });
    expect(screen.getByText(/Only root knows whether something opens ADB/)).toBeOnTheScreen();
    expect(screen.queryByText(/port closes when the phone restarts/)).toBeNull();
    expect(screen.queryByRole('switch', restartSwitch)).toBeNull();
  });

  test('is found by a press that changes nothing', async () => {
    phone.rootFinds = { port: 5556, access: 'everywhere', afterRestart: 'on' };
    await openScreen();
    fireEvent.press(screen.getByRole('button', { name: 'Check with root' }));
    expect(await screen.findByText('Port 5556 is open to every network')).toBeOnTheScreen();
    expect(screen.getByRole('switch', restartSwitch)).toBeChecked();
    expect(screen.queryByText(/Only root knows/)).toBeNull();
    expect(phone.rootCalls).toEqual(['look']);
    expect(changes()).toEqual([]);
  });

  test('is told when it is known', async () => {
    await openScreen({ access: 'tailnet', afterRestart: 'unavailable' });
    expect(screen.getByText(/port closes when the phone restarts/)).toBeOnTheScreen();
  });
});

describe('after a restart', () => {
  test('the module is installed only after a yes', async () => {
    await openScreen({ access: 'tailnet', afterRestart: 'off' });
    fireEvent.press(screen.getByRole('switch', restartSwitch));
    const question = await screen.findByText(/installs a Magisk module/);
    expect(question).toHaveTextContent(/before you unlock it/);
    expect(question).toHaveTextContent(/every device on your tailnet/);
    await answer('Cancel', 'Open it after every restart?');
    expect(phone.rootCalls).toEqual([]);
    fireEvent.press(screen.getByRole('switch', restartSwitch));
    await answer('Install the module', 'Open it after every restart?');
    await waitFor(() => expect(screen.getByRole('switch', restartSwitch)).toBeChecked());
    fireEvent.press(screen.getByRole('switch', restartSwitch));
    await waitFor(() => expect(screen.getByRole('switch', restartSwitch)).not.toBeChecked());
    expect(phone.rootCalls).toEqual(['keep 5555', 'forget']);
    expect(changes()).toEqual([]);
  });

  test('says that the module sets a lost limit again', async () => {
    await openScreen({ access: 'everywhere', afterRestart: 'on' });
    fireEvent.press(screen.getByRole('button', { name: 'Limit it to your tailnet' }));
    const question = await screen.findByText(/limits port 5555/);
    expect(question).toHaveTextContent(/sets the limit again after a restart/);
    await answer('Cancel', 'Limit ADB to your tailnet?');
  });

  test('says when another module already does it', async () => {
    phone.root = () => Promise.resolve('other-module');
    await openScreen({ access: 'tailnet', afterRestart: 'off' });
    fireEvent.press(screen.getByRole('switch', restartSwitch));
    await answer('Install the module', 'Open it after every restart?');
    expect(await screen.findByText(/did not install its own/)).toBeOnTheScreen();
  });

  test.each<[string, Partial<WirelessAdbState>]>([
    ['while the port is closed', { afterRestart: 'off' }],
    ['next to another module', { access: 'tailnet', afterRestart: 'off', otherModule: true }],
    ['without Magisk', { access: 'tailnet', afterRestart: 'unavailable' }],
  ])('is not offered %s', async (_, state) => {
    await openScreen(state);
    expect(screen.queryByRole('switch', restartSwitch)).toBeNull();
  });

  test('can be turned off while the port is closed', async () => {
    await openScreen({ afterRestart: 'on' });
    fireEvent.press(screen.getByRole('switch', restartSwitch));
    await waitFor(() => expect(phone.rootCalls).toEqual(['forget']));
  });

  test('closing the port also stops the module', async () => {
    await openScreen({ access: 'tailnet', afterRestart: 'on' });
    fireEvent.press(screen.getByRole('switch', openSwitch));
    await waitFor(() => expect(screen.getByRole('switch', openSwitch)).not.toBeChecked());
    expect(screen.queryByRole('switch', restartSwitch)).toBeNull();
  });

  test('says that the installed module is old', async () => {
    await openScreen({ access: 'tailnet', afterRestart: 'outdated' });
    expect(screen.getByRole('switch', restartSwitch)).toBeChecked();
    expect(screen.getByText(/comes from another version/)).toBeOnTheScreen();
  });
});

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
    await openScreen({ access, afterRestart: 'outdated', otherModule: true });
    const texts = paintedText(tamaguiConfig.themes[theme].background.val);
    expect(texts.map(({ text }) => text)).toContain('Wireless ADB');
    expect(texts.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
  });
});
