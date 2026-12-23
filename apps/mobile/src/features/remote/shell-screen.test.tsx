import type { AdbConnection, Node } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { storage, storageKeys } from '@/storage/storage';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { openApp } from '@/testing/open-app';
import { openFromMore } from '@/testing/open-from-more';
import {
  adbNode,
  answerAsConnected,
  closeSheet,
  openShellTab,
  phone,
  pressTab,
  selectDevice,
  tablet,
} from '@/testing/open-shell-tab';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { noAdbNode, notConnected } from './connection-status';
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

test('the open part is in the address, and an unknown one is the first', async () => {
  hub.answer('get', '/devices', { items: [phone] });
  const app = await openApp(hub, '/shell?section=tools');
  const tab = (name: string) => screen.findByRole('tab', { name });
  expect(await tab('Tools')).toHaveProp('aria-selected', true);
  fireEvent.press(await tab('Actions'));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/shell?section=actions'));
  fireEvent.press(await tab('Terminal'));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/shell'));
  app.unmount();

  await openApp(hub, '/shell?section=kitchen');
  expect(await tab('Terminal')).toHaveProp('aria-selected', true);
});

describe('in a wide window', () => {
  beforeEach(() => resizeWindow(1280));
  afterEach(restoreWindow);

  test('the actions stay beside the terminal', async () => {
    hub.answer('get', '/devices', { items: [phone] });
    await openApp(hub, '/shell');
    expect(await screen.findByRole('tab', { name: 'Actions' })).toHaveProp('aria-selected', true);
    expect(screen.queryByRole('tab', { name: 'Terminal' })).toBeNull();
    expect(screen.getByLabelText('ADB command')).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Home' })).toBeOnTheScreen();
  });

  test('a typed command stays when the window gets narrow and wide again', async () => {
    hub.answer('get', '/devices', { items: [phone] });
    await openApp(hub, '/shell?section=tools');
    fireEvent.changeText(await screen.findByLabelText('ADB command'), 'adb shell id');
    expect(screen.getByRole('tab', { name: 'Tools' })).toHaveProp('aria-selected', true);
    resizeWindow(500);
    expect(screen.queryByLabelText('ADB command')).toBeNull();
    fireEvent.press(await screen.findByRole('tab', { name: 'Terminal' }));
    expect(await screen.findByLabelText('ADB command')).toHaveProp('value', 'adb shell id');
    resizeWindow(1280);
    expect(await screen.findByLabelText('ADB command')).toHaveProp('value', 'adb shell id');
  });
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

  test('the chosen one is kept for the next start', () => {
    act(() => useRemoteStore.getState().selectDevice('tablet'));
    expect(storage.getString(storageKeys.remoteDevice)).toBe('tablet');
  });

  describe('without a port', () => {
    const spare = createDevice({ id: 'spare', online: false });
    const askForPort = async () => {
      fireEvent.press(await screen.findByRole('button', { name: 'Device: phone' }));
      expect(await screen.findAllByRole('radio')).toHaveLength(3);
      fireEvent.press(
        screen.getByRole('radio', { name: 'spare, Set an ADB port first (offline)' }),
      );
      return screen.findByLabelText('ADB port');
    };

    beforeEach(() => {
      hub.answer('get', '/devices', {
        items: [phone, tablet, spare, createDevice({ id: 'desk', os: 'windows' })],
      });
      hub.answer('get', '/devices/{deviceId}', spare);
    });

    test('is asked for one, and only selected once it has it', async () => {
      const ready = { ...spare, config: { ...spare.config, adbPort: 5555 } };
      hub.answer('patch', '/devices/{deviceId}/config', () => {
        hub.answer('get', '/devices', { items: [phone, tablet, ready] });
        hub.answer('get', '/devices/{deviceId}', ready);
        return ready.config;
      });
      await openShellTab(hub, 'Terminal');
      fireEvent.changeText(await askForPort(), '5555');
      expect(screen.getByRole('radio', { name: /^phone/ })).toBeChecked();
      fireEvent.press(screen.getByRole('button', { name: 'Save' }));
      expect(await screen.findByRole('button', { name: 'Device: spare' })).toBeOnTheScreen();
      await waitFor(() =>
        expect(screen.queryByTestId('remote-device-sheet')).not.toBeOnTheScreen(),
      );
      expect(screen.queryByTestId('adb-port-sheet')).not.toBeOnTheScreen();
    });

    test('and without an answer leaves the device that was controlled', async () => {
      await openShellTab(hub, 'Terminal');
      fireEvent.changeText(screen.getByLabelText('ADB command'), 'shell id');
      await askForPort();
      await closeSheet('adb-port-sheet');
      expect(screen.getByRole('radio', { name: /^phone/ })).toBeChecked();
      await closeSheet('remote-device-sheet');
      expect(screen.getByRole('button', { name: 'Device: phone' })).toBeOnTheScreen();
      expect(screen.getByLabelText('ADB command').props.value).toBe('shell id');
    });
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

  test('a chosen device that lost its port is never replaced by another one', async () => {
    await openShellTab(hub, 'Actions');
    await selectDevice(phone, tablet);
    await hub.connect();
    hub.answer('get', '/devices', {
      items: [phone, { ...tablet, config: createDevice().config }],
    });
    hub.publish({ type: 'device.updated', data: { deviceId: tablet.id } });
    expect(await screen.findByText('No device selected')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Lock' })).toBeNull();
    fireEvent.press(screen.getByRole('button', { name: 'Select device' }));
    expect(await screen.findByRole('radio', { name: /^tablet/ })).not.toBeChecked();
  });

  test('a device that was selected by itself is not replaced either', async () => {
    hub.answer('get', '/devices', { items: [phone] });
    await openApp(hub, '/shell');
    fireEvent.changeText(await screen.findByLabelText('ADB command'), 'shell reboot');
    await hub.connect();
    hub.answer('get', '/devices', { items: [tablet] });
    hub.publish({ type: 'devices.synced', data: undefined });
    expect(await screen.findByText('No device selected')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Send command' })).toBeNull();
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
    expect(await screen.findByText(/^Allow desk on its screen/)).toBeOnTheScreen();
    expect(await connectButton()).toBeEnabled();
  });

  test('that was refused is forgotten once the port is another one', async () => {
    hub.answer('get', '/adb/connections', { items: [] });
    hub.fail('post', connectPath, 502, { detail: 'the device refused the connection' });
    await openShellTab(hub, 'Terminal');
    fireEvent.press(await connectButton());
    expect(await screen.findByText('the device refused the connection')).toBeOnTheScreen();
    await hub.connect();
    hub.answer('get', '/devices', {
      items: [{ ...phone, config: { ...phone.config, adbPort: 40_001 } }, tablet],
    });
    hub.publish({ type: 'device.updated', data: { deviceId: phone.id } });
    expect(await screen.findByText(notConnected)).toBeOnTheScreen();
  });

  test('to the old port does not count after another client changed the port', async () => {
    await openShellTab(hub, 'Terminal');
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    await hub.connect();
    hub.answer('get', '/adb/connections', { items: [{ ...connected, deviceId: undefined }] });
    hub.answer('get', '/devices', {
      items: [{ ...phone, config: { ...phone.config, adbPort: 40_001 } }, tablet],
    });
    hub.publish({ type: 'device.updated', data: { deviceId: phone.id } });
    expect(await screen.findByText(notConnected)).toBeOnTheScreen();
  });

  test('that the hub makes by itself shows up without an event', async () => {
    hub.answer('get', '/nodes', { items: [{ ...adbNode, connected: false }] });
    hub.answer('get', '/adb/connections', { items: [] });
    await openShellTab(hub, 'Terminal');
    expect(await screen.findByText(noAdbNode)).toBeOnTheScreen();
    await hub.connect();
    hub.answer('get', '/nodes', { items: [adbNode] });
    hub.publish({ type: 'node.updated', data: { nodeId: adbNode.id } });
    expect(await screen.findByText(notConnected)).toBeOnTheScreen();
    hub.answer('get', '/adb/connections', { items: [connected] });
    await act(() => jest.advanceTimersByTimeAsync(6_000));
    expect(screen.getByText('Connected through desk')).toBeOnTheScreen();
  });

  test('is only looked for while it is missing and the screen is open', async () => {
    const reads = () => hub.countOf('get', '/adb/connections');
    const readsIn = async (milliseconds: number) => {
      const before = reads();
      await act(() => jest.advanceTimersByTimeAsync(milliseconds));
      return reads() - before;
    };
    hub.answer('get', '/adb/connections', { items: [] });
    const app = await openShellTab(hub, 'Terminal');
    expect(await screen.findByText(notConnected)).toBeOnTheScreen();
    expect(await readsIn(20_000)).toBeGreaterThan(2);
    pressTab('Devices');
    await waitFor(() => expect(app.getPathname()).toBe('/devices'));
    expect(await readsIn(60_000)).toBe(0);
    await openFromMore('Phone control');
    await waitFor(() => expect(app.getPathname()).toBe('/shell'));
    hub.answer('get', '/adb/connections', { items: [connected] });
    await act(() => jest.advanceTimersByTimeAsync(6_000));
    expect(screen.getByText('Connected through desk')).toBeOnTheScreen();
    expect(await readsIn(60_000)).toBe(0);
  });

  test('that could not be read says why', async () => {
    hub.fail('get', '/adb/connections', 504, { detail: 'the node did not answer in time' });
    await openShellTab(hub, 'Terminal');
    await act(() => jest.advanceTimersByTimeAsync(10_000));
    expect(screen.getByText('the node did not answer in time')).toBeOnTheScreen();
    expect(await connectButton()).toBeEnabled();
  });

  test('of another device does not count', async () => {
    hub.answer('get', '/adb/connections', { items: [{ ...connected, deviceId: tablet.id }] });
    await openShellTab(hub, 'Terminal');
    expect(await screen.findByText(notConnected)).toBeOnTheScreen();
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

  test('a computer without adb says so', async () => {
    const lacking: Node = {
      ...adbNode,
      capabilities: [],
      unavailableCapabilities: [{ capability: 'adb', reason: 'adb was not found' }],
    };
    hub.answer('get', '/nodes', { items: [lacking] });
    hub.answer('get', '/adb/connections', { items: [] });
    await openShellTab(hub, 'Terminal');
    expect(
      await screen.findByText('ADB is not available on desk. Adb was not found.'),
    ).toBeOnTheScreen();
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

  const loseNode = () => {
    hub.answer('get', '/nodes', { items: [{ ...adbNode, connected: false }] });
    hub.answer('get', '/adb/connections', { items: [] });
    hub.publish({ type: 'node.updated', data: { nodeId: adbNode.id } });
  };

  test('a connection made before does not hide that the computer went away', async () => {
    hub.answer('get', '/adb/connections', { items: [] });
    hub.answer('post', connectPath, () => {
      hub.answer('get', '/adb/connections', { items: [connected] });
      return connected;
    });
    await openShellTab(hub, 'Terminal');
    fireEvent.press(await connectButton());
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    await hub.connect();
    loseNode();
    expect(await screen.findByText(noAdbNode)).toBeOnTheScreen();
    expect(screen.queryByText('Connected through desk')).toBeNull();
  });

  test('a refusal from before does not hide it either and does not come back', async () => {
    const detail = 'the device refused the connection';
    hub.answer('get', '/adb/connections', { items: [] });
    hub.fail('post', connectPath, 502, { detail });
    await openShellTab(hub, 'Terminal');
    fireEvent.press(await connectButton());
    expect(await screen.findByText(detail)).toBeOnTheScreen();
    await hub.connect();
    loseNode();
    expect(await screen.findByText(noAdbNode)).toBeOnTheScreen();
    expect(screen.queryByText(detail)).toBeNull();

    hub.answer('get', '/nodes', { items: [adbNode] });
    hub.publish({ type: 'node.updated', data: { nodeId: adbNode.id } });
    expect(await screen.findByText(notConnected)).toBeOnTheScreen();
    expect(screen.queryByText(detail)).toBeNull();
  });
});
