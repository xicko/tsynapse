import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import {
  adbNode,
  answerAsConnected,
  closeSheet,
  headerOf,
  openShellTab,
  phone,
  pressTab,
  rememberPhone,
  selectDevice,
  tablet,
} from '@/testing/open-shell-tab';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { useRemoteStore } from './remote-store';

jest.mock('./screen/player/player-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakePlayerView: unknown }>('./screen/testing/fake-player')
    .FakePlayerView,
}));

const hub = installFakeHub();
beforeEach(() => {
  answerAsConnected(hub);
});

test('the open part is in the address, and an unknown one is the first', async () => {
  hub.answer('get', '/devices', { items: [phone] });
  const app = await openApp(hub, '/shell?section=tools');
  const tab = (name: string) => screen.findByRole('tab', { name });
  expect(await tab('Tools')).toHaveProp('aria-selected', true);
  fireEvent.press(await tab('Terminal'));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/shell?section=terminal'));
  fireEvent.press(await tab('Actions'));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/shell'));
  app.unmount();

  await openApp(hub, '/shell?section=kitchen');
  expect(await tab('Actions')).toHaveProp('aria-selected', true);
});

describe('the next start', () => {
  const tab = (name: string) => screen.findByRole('tab', { name });

  test('opens on the phone and the part that were used last', async () => {
    const app = await openApp(hub, '/shell');
    fireEvent.press(await screen.findByRole('button', { name: 'Select device' }));
    fireEvent.press(await screen.findByRole('button', { name: /^tablet, / }));
    fireEvent.press(await tab('Tools'));
    app.unmount();

    await openApp(hub, '/shell');
    expect(await screen.findByRole('button', { name: headerOf(tablet) })).toBeOnTheScreen();
    expect(await tab('Tools')).toHaveProp('aria-selected', true);
  });

  test('follows an address that names another part', async () => {
    rememberPhone(hub, phone.id);
    act(() => useRemoteStore.getState().showSection('tools'));
    await openApp(hub, '/shell?section=terminal');
    expect(await tab('Terminal')).toHaveProp('aria-selected', true);
  });

  test('on a new install shows the field for text first', async () => {
    rememberPhone(hub, phone.id);
    await openApp(hub, '/shell');
    expect(await tab('Actions')).toHaveProp('aria-selected', true);
    expect(screen.getByLabelText('Text to type')).toBeOnTheScreen();
    expect(screen.getByLabelText('PIN or password')).toBeOnTheScreen();
  });

  test('asks again when the phone that was used last is gone', async () => {
    rememberPhone(hub, 'sold');
    await openApp(hub, '/shell');
    expect(await screen.findByText('No device selected')).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Select device' })).toBeOnTheScreen();
  });
});

describe('in a wide window', () => {
  beforeEach(() => resizeWindow(1280));
  afterEach(restoreWindow);

  test('the actions stay beside the terminal', async () => {
    hub.answer('get', '/devices', { items: [phone] });
    await openApp(hub, '/shell');
    const tab = (name: string) => screen.getByRole('tab', { name });
    await screen.findByRole('tab', { name: 'Actions' });
    expect(tab('Actions')).toHaveProp('aria-selected', true);
    expect(tab('Terminal')).toHaveProp('aria-selected', true);
    pressTab('Tools');
    pressTab('Screen');
    expect(tab('Tools')).toHaveProp('aria-selected', true);
    expect(tab('Screen')).toHaveProp('aria-selected', true);
    pressTab('Terminal');
    pressTab('Actions');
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

const offeredPhones = () =>
  within(screen.getByTestId('menu-sheet')).getAllByRole('button', { name: /, / });

describe('which device', () => {
  test('the only one with a port is selected by itself', async () => {
    hub.answer('get', '/devices', {
      items: [phone, createDevice({ id: 'spare' }), createDevice({ id: 'desk', os: 'windows' })],
    });
    await openApp(hub, '/shell');
    expect(await screen.findByRole('button', { name: headerOf(phone) })).toBeOnTheScreen();
  });

  test('has to be chosen when there are more, before anything can be sent', async () => {
    await openApp(hub, '/shell');
    expect(await screen.findByText('No device selected')).toBeOnTheScreen();
    expect(screen.queryByRole('tab', { name: 'Terminal' })).toBeNull();
    fireEvent.press(screen.getByRole('button', { name: 'Select device' }));
    fireEvent.press(await screen.findByRole('button', { name: 'tablet, 192.0.2.20:40123' }));
    expect(await screen.findByRole('button', { name: headerOf(tablet) })).toBeOnTheScreen();
    expect(screen.getByRole('tab', { name: 'Terminal' })).toBeOnTheScreen();
  });

  test('is chosen from a list with those that are online first', async () => {
    const drawer = createDevice({ id: 'drawer', online: false, config: { adbPort: 5555 } });
    hub.answer('get', '/devices', { items: [drawer, phone, tablet] });
    await openApp(hub, '/shell');
    fireEvent.press(await screen.findByRole('button', { name: 'Select device' }));
    await screen.findByRole('button', { name: /^phone, / });
    const names = offeredPhones().map(({ props }): unknown => props['aria-label']);
    expect(names).toEqual([
      'phone, 192.0.2.10:5555',
      'tablet, 192.0.2.20:40123',
      'drawer, 192.0.2.10:5555 (offline)',
    ]);
  });

  describe('without a port', () => {
    const spare = createDevice({ id: 'spare', online: false });
    const askForPort = async () => {
      fireEvent.press(await screen.findByRole('button', { name: headerOf(phone) }));
      expect(await screen.findByRole('button', { name: /^phone, 192/ })).toHaveProp(
        'aria-current',
        true,
      );
      expect(offeredPhones()).toHaveLength(3);
      fireEvent.press(
        screen.getByRole('button', { name: 'spare, Set an ADB port first (offline)' }),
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
      expect(screen.getByRole('button', { name: headerOf(phone) })).toBeOnTheScreen();
      fireEvent.press(screen.getByRole('button', { name: 'Save' }));
      expect(await screen.findByRole('button', { name: /^Device: spare, / })).toBeOnTheScreen();
      await waitFor(() => expect(screen.queryByTestId('adb-port-sheet')).not.toBeOnTheScreen());
    });

    test('and without an answer leaves the device that was controlled', async () => {
      await openShellTab(hub, 'Terminal');
      fireEvent.changeText(screen.getByLabelText('ADB command'), 'shell id');
      await askForPort();
      await closeSheet('adb-port-sheet');
      expect(screen.getByRole('button', { name: headerOf(phone) })).toBeOnTheScreen();
      expect(screen.getByLabelText('ADB command').props.value).toBe('shell id');
    });
  });

  test('one on a cable needs no port and is controlled at once', async () => {
    const spare = createDevice({ id: 'spare', online: false });
    const plugged = {
      deviceId: spare.id,
      nodeId: adbNode.id,
      serial: '0123456789ABCDEF',
      state: 'device',
      cable: true,
    } as const;
    const connected = { name: 'Device: spare, Connected through desk, by cable' };

    beforeEach(() => {
      hub.answer('get', '/adb/connections', { items: [plugged] });
      hub.answer('post', '/adb/cable-checks', { items: [plugged] });
    });

    test('is looked for when the page opens and when the choice opens, and not again and again', async () => {
      hub.answer('get', '/devices', { items: [phone, spare] });
      const looks = () => hub.requests.filter(({ path }) => path === '/adb/cable-checks');
      await openShellTab(hub, 'Actions');
      const header = await screen.findByRole('button', { name: /^Device: phone, / });
      await waitFor(() => expect(looks()).toHaveLength(1));
      await act(() => jest.advanceTimersByTimeAsync(60_000));
      expect(looks()).toHaveLength(1);
      fireEvent.press(header);
      await waitFor(() => expect(looks()).toHaveLength(2));
    });

    test('needs no port and is controlled at once', async () => {
      hub.answer('get', '/devices', { items: [phone, spare] });
      await openShellTab(hub, 'Actions');
      fireEvent.press(await screen.findByRole('button', { name: /^Device: phone, / }));
      fireEvent.press(await screen.findByRole('button', { name: 'spare, By cable' }));
      expect(await screen.findByRole('button', connected)).toBeOnTheScreen();
      expect(screen.queryByLabelText('ADB port')).toBeNull();
    });

    test('is selected by itself only when no other one has a port', async () => {
      hub.answer('get', '/devices', { items: [phone, spare] });
      const app = await openApp(hub, '/shell');
      expect(await screen.findByRole('button', { name: /^Device: phone, / })).toBeOnTheScreen();
      app.unmount();

      act(() => useRemoteStore.setState({ deviceId: null }));
      hub.answer('get', '/devices', { items: [createDevice({ id: 'drawer' }), spare] });
      await openApp(hub, '/shell');
      expect(await screen.findByRole('button', connected)).toBeOnTheScreen();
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
    expect(await screen.findByRole('button', { name: /^tablet, / })).toHaveProp(
      'aria-current',
      false,
    );
  });

  test('a device that was selected by itself is not replaced either', async () => {
    hub.answer('get', '/devices', { items: [phone] });
    await openApp(hub, '/shell?section=terminal');
    fireEvent.changeText(await screen.findByLabelText('ADB command'), 'shell id');
    await hub.connect();
    hub.answer('get', '/devices', { items: [tablet] });
    hub.publish({ type: 'devices.synced', data: undefined });
    expect(await screen.findByText('No device selected')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Send command' })).toBeNull();
  });
});
