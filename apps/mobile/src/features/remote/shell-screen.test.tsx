import type { AdbConnection, Node } from '@tsynapse/api';
import { act, fireEvent, screen } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { openApp } from '@/testing/open-app';
import { adbNode, answerAsConnected, openShellTab, phone, tablet } from '@/testing/open-shell-tab';

import { noAdbNode } from './connection-status';
import { useRemoteStore } from './remote-store';

const hub = installFakeHub();
const connectPath = '/devices/{deviceId}/adb/connect';
const connected: AdbConnection = {
  deviceId: phone.id,
  nodeId: adbNode.id,
  serial: '192.0.2.10:5555',
  state: 'device',
};

const connectButton = () => screen.findByRole('button', { name: 'Connect' });

beforeEach(() => {
  useRemoteStore.setState({ deviceId: null });
  answerAsConnected(hub);
});

describe('which device', () => {
  test('the only one with a port is selected by itself', async () => {
    hub.answer('get', '/devices', {
      items: [phone, createDevice({ id: 'spare' }), createDevice({ id: 'desk', os: 'windows' })],
    });
    await openApp(hub, '/shell');
    expect(await screen.findByRole('button', { name: 'Device: phone' })).toBeOnTheScreen();
  });

  test('has to be chosen when there are more, before anything can be sent', async () => {
    await openApp(hub, '/shell');
    expect(await screen.findByText('No device selected')).toBeOnTheScreen();
    expect(screen.queryByRole('tab', { name: 'Terminal' })).toBeNull();
    fireEvent.press(screen.getByRole('button', { name: 'Select device' }));
    fireEvent.press(await screen.findByRole('radio', { name: 'tablet, 192.0.2.20:40123' }));
    expect(await screen.findByRole('button', { name: 'Device: tablet' })).toBeOnTheScreen();
    expect(screen.getByRole('tab', { name: 'Terminal' })).toBeOnTheScreen();
  });

  test('without a port asks for it, and only Android devices are listed', async () => {
    const spare = createDevice({ id: 'spare', online: false });
    hub.answer('get', '/devices', {
      items: [phone, tablet, spare, createDevice({ id: 'desk', os: 'windows' })],
    });
    hub.answer('get', '/devices/{deviceId}', spare);
    await openApp(hub, '/shell');
    fireEvent.press(await screen.findByRole('button', { name: 'Select device' }));
    expect(await screen.findAllByRole('radio')).toHaveLength(3);
    fireEvent.press(screen.getByRole('radio', { name: 'spare, Set an ADB port first (offline)' }));
    expect(await screen.findByLabelText('ADB port')).toBeOnTheScreen();
  });

  test('says so when the tailnet has no Android device', async () => {
    hub.answer('get', '/devices', { items: [createDevice({ os: 'linux' })] });
    await openApp(hub, '/shell');
    expect(await screen.findByText('No Android device yet')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Select device' })).toBeNull();
  });

  test('a device that lost its port cannot be controlled any more', async () => {
    await openShellTab(hub, 'Actions');
    await hub.connect();
    hub.answer('get', '/devices', { items: [{ ...phone, config: createDevice().config }] });
    hub.publish({ type: 'device.updated', data: { deviceId: phone.id } });
    expect(await screen.findByText('No device selected')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Lock' })).toBeNull();
  });
});

describe('the connection', () => {
  test('names the computer that is connected', async () => {
    await openShellTab(hub, 'Terminal');
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Connect' })).toBeNull();
  });

  test('is made on request, which may take a while', async () => {
    hub.answer('get', '/adb/connections', { items: [] });
    const connecting = createGate();
    hub.answer('post', connectPath, async () => {
      await connecting.pass();
      hub.answer('get', '/adb/connections', { items: [connected] });
      return connected;
    });
    await openShellTab(hub, 'Terminal');
    fireEvent.press(await connectButton());
    expect(await screen.findByText('Connecting ADB…')).toBeOnTheScreen();
    await act(() => jest.advanceTimersByTimeAsync(45_000));
    expect(screen.getByText('Connecting ADB…')).toBeOnTheScreen();
    connecting.open();
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
  });

  test('that was refused says why and can be tried again', async () => {
    hub.answer('get', '/adb/connections', { items: [] });
    const detail = 'the device refused the connection';
    hub.fail('post', connectPath, 502, { detail });
    await openShellTab(hub, 'Terminal');
    fireEvent.press(await connectButton());
    expect(await screen.findByText(detail)).toBeOnTheScreen();
    expect(await connectButton()).toBeEnabled();
  });

  test('waits for the prompt on the device', async () => {
    hub.answer('get', '/adb/connections', { items: [] });
    hub.answer('post', connectPath, { ...connected, state: 'unauthorized' });
    await openShellTab(hub, 'Terminal');
    fireEvent.press(await connectButton());
    expect(await screen.findByText(/Accept the debugging prompt/)).toBeOnTheScreen();
    expect(await connectButton()).toBeEnabled();
  });

  test('of another device does not count', async () => {
    hub.answer('get', '/adb/connections', { items: [{ ...connected, deviceId: tablet.id }] });
    await openShellTab(hub, 'Terminal');
    expect(await screen.findByText('ADB is not connected')).toBeOnTheScreen();
  });
});

describe('without a computer that runs ADB', () => {
  test.each<[string, Node[]]>([
    ['no computer at all', []],
    ['one that is not connected', [{ ...adbNode, connected: false }]],
    ['one that does something else', [{ ...adbNode, capabilities: ['wake'] }]],
  ])('%s is explained', async (_, items) => {
    hub.answer('get', '/nodes', { items });
    hub.answer('get', '/adb/connections', { items: [] });
    await openShellTab(hub, 'Terminal');
    expect(await screen.findByText(noAdbNode)).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Connect' })).toBeNull();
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
    hub.answer('get', '/adb/connections', { items: [] });
    await openShellTab(hub, 'Terminal');
    expect(
      await screen.findByText(`The hub does not use ADB on desk: ${reason}.`),
    ).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Connect' })).toBeNull();
  });

  test('the notice comes and goes with the computer', async () => {
    await openShellTab(hub, 'Terminal');
    await hub.connect();
    hub.answer('get', '/nodes', { items: [{ ...adbNode, connected: false }] });
    hub.answer('get', '/adb/connections', { items: [] });
    hub.publish({ type: 'node.updated', data: { nodeId: adbNode.id } });
    expect(await screen.findByText(noAdbNode)).toBeOnTheScreen();

    answerAsConnected(hub);
    hub.publish({ type: 'node.updated', data: { nodeId: adbNode.id } });
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    expect(screen.queryByText(noAdbNode)).toBeNull();
  });
});
