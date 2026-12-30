import type { AdbConnection, Node } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import {
  adbNode,
  answerAsConnected,
  leaveShell,
  openShellAgain,
  openShellTab,
  phone,
  tablet,
} from '@/testing/open-shell-tab';

import { noAdbNode, noComputer } from './missing-node';
import { resting } from './phone-connection';

const hub = installFakeHub();
const connectPath = '/devices/{deviceId}/adb/connect';
const connections = '/adb/connections';
const refusal = 'the device refused the connection';
const connected: AdbConnection = {
  deviceId: phone.id,
  nodeId: adbNode.id,
  serial: '192.0.2.10:5555',
  state: 'device',
};

const connects = () => hub.countOf('post', connectPath);
const reads = () => hub.countOf('get', connections);
const readsIn = async (milliseconds: number) => {
  const before = reads();
  await act(() => jest.advanceTimersByTimeAsync(milliseconds));
  return reads() - before;
};
const tryAgain = () => screen.findByRole('button', { name: 'Try again' });

function connectOnRequest() {
  hub.answer('get', connections, { items: [] });
  hub.answer('post', connectPath, () => {
    hub.answer('get', connections, { items: [connected] });
    return connected;
  });
}

beforeEach(() => answerAsConnected(hub));

describe('the connection', () => {
  test('that is there names the computer and asks for nothing', async () => {
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    await act(() => jest.advanceTimersByTimeAsync(1_000));
    expect(connects()).toBe(0);
    expect(screen.queryByRole('alert')).toBeNull();
  });

  test('is made by itself, which may take a while', async () => {
    connectOnRequest();
    const connecting = createGate();
    hub.answer('post', connectPath, async () => {
      await connecting.pass();
      hub.answer('get', connections, { items: [connected] });
      return connected;
    });
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText('Connecting…')).toBeOnTheScreen();
    await act(() => jest.advanceTimersByTimeAsync(25_000));
    expect(screen.getByText('Connecting…')).toBeOnTheScreen();
    connecting.open();
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    expect(connects()).toBe(1);
  });

  test('that was refused is not tried again by itself in the same visit', async () => {
    hub.answer('get', connections, { items: [] });
    hub.fail('post', connectPath, 502, { detail: refusal });
    const app = await openShellTab(hub, 'Actions');
    expect(await screen.findByText(refusal)).toBeOnTheScreen();
    await act(() => jest.advanceTimersByTimeAsync(60_000));
    expect(connects()).toBe(1);

    connectOnRequest();
    fireEvent.press(await tryAgain());
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    expect(screen.queryByText(refusal)).toBeNull();
    expect(connects()).toBe(2);

    hub.answer('get', connections, { items: [] });
    await leaveShell(app);
    connectOnRequest();
    await openShellAgain();
    await waitFor(() => expect(connects()).toBe(3));
  });

  test('waits for the prompt on the phone and goes on once it is accepted', async () => {
    hub.answer('get', connections, { items: [] });
    hub.answer('post', connectPath, {
      ...connected,
      state: 'unauthorized',
      fingerprint: 'BB:74:7B',
    });
    await openShellTab(hub, 'Actions');
    const always =
      /^Allow desk on the screen of phone\. Tick “Always allow from this computer”, .*7 days/;
    expect(await screen.findByText(always)).toBeOnTheScreen();
    expect(screen.getByText('The fingerprint there has to be BB:74:7B.')).toBeOnTheScreen();
    expect(await tryAgain()).toBeEnabled();
    hub.answer('get', connections, { items: [connected] });
    await act(() => jest.advanceTimersByTimeAsync(6_000));
    expect(screen.getByText('Connected through desk')).toBeOnTheScreen();
    expect(screen.queryByText(always)).toBeNull();
    expect(connects()).toBe(1);
  });

  test('is made again after the port became another one', async () => {
    hub.answer('get', connections, { items: [] });
    hub.fail('post', connectPath, 502, { detail: refusal });
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText(refusal)).toBeOnTheScreen();
    await hub.connect();
    connectOnRequest();
    hub.answer('get', '/devices', {
      items: [{ ...phone, config: { ...phone.config, adbPort: 40_001 } }, tablet],
    });
    hub.publish({ type: 'device.updated', data: { deviceId: phone.id } });
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    expect(connects()).toBe(2);
  });

  test('that the hub makes by itself shows up without an event', async () => {
    hub.answer('get', connections, { items: [] });
    hub.fail('post', connectPath, 502, { detail: refusal });
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText(refusal)).toBeOnTheScreen();
    hub.answer('get', connections, { items: [connected] });
    await act(() => jest.advanceTimersByTimeAsync(6_000));
    expect(screen.getByText('Connected through desk')).toBeOnTheScreen();
  });

  test('is watched while the page is open, less often once it is there', async () => {
    hub.answer('get', connections, { items: [] });
    hub.fail('post', connectPath, 502, { detail: refusal });
    const app = await openShellTab(hub, 'Actions');
    expect(await screen.findByText(refusal)).toBeOnTheScreen();
    expect(await readsIn(20_000)).toBeGreaterThan(2);
    await leaveShell(app);
    expect(await readsIn(60_000)).toBe(0);
    answerAsConnected(hub);
    await openShellAgain();
    await act(() => jest.advanceTimersByTimeAsync(6_000));
    expect(screen.getByText('Connected through desk')).toBeOnTheScreen();
    const often = await readsIn(60_000);
    expect(often).toBeGreaterThanOrEqual(3);
    expect(often).toBeLessThanOrEqual(5);
  });

  test('that could not be read says why', async () => {
    const detail = 'the node did not answer in time';
    hub.fail('get', connections, 504, { detail });
    await openShellTab(hub, 'Actions');
    await act(() => jest.advanceTimersByTimeAsync(10_000));
    expect(screen.getByText(detail)).toBeOnTheScreen();
    expect(screen.getByText('Not known now')).toBeOnTheScreen();
    expect(screen.queryByText('Not connected')).toBeNull();
    expect(await tryAgain()).toBeEnabled();
  });

  test('of another phone does not count', async () => {
    hub.answer('get', connections, { items: [{ ...connected, deviceId: tablet.id }] });
    hub.answer('post', connectPath, () => new Promise<never>(() => undefined));
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText('Connecting…')).toBeOnTheScreen();
  });
});

describe('a connection that the computer closed because nobody used it', () => {
  test('stays closed until the next action, so that the phone can sleep', async () => {
    connectOnRequest();
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    await act(() => jest.advanceTimersByTimeAsync(10 * 60_000));
    hub.answer('get', connections, { items: [] });
    await act(() => jest.advanceTimersByTimeAsync(16_000));
    expect(screen.getByText(resting)).toBeOnTheScreen();
    expect(screen.queryByRole('alert')).toBeNull();
    await act(() => jest.advanceTimersByTimeAsync(60_000));
    expect(connects()).toBe(1);
  });
});

describe('a phone that is gone', () => {
  const lastSeenAt = new Date(2026, 0, 14, 22, 14).toISOString();
  const away = { ...phone, online: false, lastSeenAt };
  const publishGone = () => {
    hub.answer('get', '/devices', { items: [away, tablet] });
    hub.publish({ type: 'device.updated', data: { deviceId: phone.id } });
  };

  beforeEach(() => jest.setSystemTime(new Date(2026, 0, 15, 9, 0)));

  test('is not called by itself and says since when it is away', async () => {
    hub.answer('get', '/devices', { items: [away, tablet] });
    hub.answer('get', connections, { items: [] });
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText('Offline since yesterday 22:14.')).toBeOnTheScreen();
    await act(() => jest.advanceTimersByTimeAsync(1_000));
    expect(connects()).toBe(0);
  });

  test('is noticed at once, and connected again when it is back', async () => {
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    await hub.connect();
    const before = reads();
    publishGone();
    expect(await screen.findByText('Offline since yesterday 22:14.')).toBeOnTheScreen();
    expect(screen.queryByText('Connected through desk')).toBeNull();
    await waitFor(() => expect(reads()).toBeGreaterThan(before));

    connectOnRequest();
    hub.answer('get', connections, { items: [] });
    await act(() => jest.advanceTimersByTimeAsync(6_000));
    expect(connects()).toBe(0);
    hub.answer('get', '/devices', { items: [phone, tablet] });
    hub.publish({ type: 'device.updated', data: { deviceId: phone.id } });
    await waitFor(() => expect(connects()).toBe(1));
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
  });

  test('can be tried although Tailscale calls it offline', async () => {
    hub.answer('get', '/devices', { items: [away, tablet] });
    connectOnRequest();
    await openShellTab(hub, 'Actions');
    fireEvent.press(await tryAgain());
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
  });

  test('is noticed without an event when its connection ends', async () => {
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    hub.answer('get', connections, { items: [] });
    hub.fail('post', connectPath, 502, { detail: refusal });
    await act(() => jest.advanceTimersByTimeAsync(16_000));
    expect(await screen.findByText(refusal)).toBeOnTheScreen();
  });
});

describe('without a computer that runs ADB', () => {
  test.each<[string, Node[], string]>([
    ['no computer at all', [], noComputer],
    ['one that is not connected', [{ ...adbNode, connected: false }], noComputer],
    ['one that does something else', [{ ...adbNode, capabilities: ['wake'] }], noAdbNode],
  ])('%s is explained', async (_, items, text) => {
    hub.answer('get', '/nodes', { items });
    hub.answer('get', connections, { items: [] });
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText(text)).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Devices' })).toBeOnTheScreen();
    expect(connects()).toBe(0);
  });

  test('one that the hub does not trust shows the setting that changes it', async () => {
    const reason = 'TSYN_TRUSTED_NODES does not have adb:desk';
    const untrusted: Node = {
      ...adbNode,
      capabilities: ['battery'],
      withheldCapabilities: [
        { capability: 'terminal', reason: 'another reason' },
        { capability: 'adb', reason },
      ],
    };
    hub.answer('get', '/nodes', { items: [{ ...adbNode, connected: false }, untrusted] });
    hub.answer('get', connections, { items: [] });
    await openShellTab(hub, 'Actions');
    expect(
      await screen.findByText(`The hub does not use ADB on desk: ${reason}.`),
    ).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Show desk' })).toBeOnTheScreen();
    expect(connects()).toBe(0);
  });

  test('a computer without adb says so', async () => {
    const lacking: Node = {
      ...adbNode,
      capabilities: [],
      unavailableCapabilities: [{ capability: 'adb', reason: 'adb was not found' }],
    };
    hub.answer('get', '/nodes', { items: [lacking] });
    hub.answer('get', connections, { items: [] });
    await openShellTab(hub, 'Actions');
    expect(
      await screen.findByText('ADB is not available on desk. Adb was not found.'),
    ).toBeOnTheScreen();
  });

  test('the notice comes and goes with the computer', async () => {
    await openShellTab(hub, 'Actions');
    await hub.connect();
    hub.answer('get', '/nodes', { items: [{ ...adbNode, connected: false }] });
    hub.answer('get', connections, { items: [] });
    hub.publish({ type: 'node.updated', data: { nodeId: adbNode.id } });
    expect(await screen.findByText(noComputer)).toBeOnTheScreen();

    answerAsConnected(hub);
    hub.publish({ type: 'node.updated', data: { nodeId: adbNode.id } });
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    expect(screen.queryByText(noComputer)).toBeNull();
  });

  const loseNode = () => {
    hub.answer('get', '/nodes', { items: [{ ...adbNode, connected: false }] });
    hub.answer('get', connections, { items: [] });
    hub.publish({ type: 'node.updated', data: { nodeId: adbNode.id } });
  };

  test('a connection made before does not hide that the computer went away', async () => {
    connectOnRequest();
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    await hub.connect();
    loseNode();
    expect(await screen.findByText(noComputer)).toBeOnTheScreen();
    expect(screen.queryByText('Connected through desk')).toBeNull();
  });

  test('a refusal from before does not hide it either and does not come back', async () => {
    hub.answer('get', connections, { items: [] });
    hub.fail('post', connectPath, 502, { detail: refusal });
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText(refusal)).toBeOnTheScreen();
    await hub.connect();
    loseNode();
    expect(await screen.findByText(noComputer)).toBeOnTheScreen();
    expect(screen.queryByText(refusal)).toBeNull();

    connectOnRequest();
    hub.answer('get', '/nodes', { items: [adbNode] });
    hub.publish({ type: 'node.updated', data: { nodeId: adbNode.id } });
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    expect(screen.queryByText(refusal)).toBeNull();
    expect(connects()).toBe(2);
  });
});
