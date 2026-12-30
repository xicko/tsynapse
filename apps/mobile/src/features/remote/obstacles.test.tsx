import type { AdbConnection } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { phone as nativePhone, resetPhone } from '@/testing/fake-phone';
import { adbNode, answerAsConnected, openShellTab, phone, tablet } from '@/testing/open-shell-tab';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const connectPath = '/devices/{deviceId}/adb/connect';
const connections = '/adb/connections';
const connected: AdbConnection = {
  deviceId: phone.id,
  nodeId: adbNode.id,
  serial: '192.0.2.10:5555',
  state: 'device',
};

const refuse = (kind: string, detail: string, status = 503) =>
  hub.fail('post', connectPath, status, { type: `urn:tsynapse:adb:${kind}`, detail });
const button = (name: string) => screen.findByRole('button', { name });
const help = async () => within(await screen.findByTestId('adb-help-sheet'));

beforeEach(() => {
  resetPhone();
  answerAsConnected(hub);
  hub.answer('get', '/devices/{deviceId}', phone);
  hub.answer('get', connections, { items: [] });
});

test('a closed port says how to open it, and goes on after that', async () => {
  const text = 'ADB is closed on this phone. Android closes it when it restarts.';
  refuse('refused', text);
  await openShellTab(hub, 'Actions');
  expect(await screen.findByText(text)).toBeOnTheScreen();
  fireEvent.press(await button('How to open it'));
  const sheet = await help();
  expect(sheet.getByText('Turn on "Open to your tailnet" for port 5555.')).toBeOnTheScreen();
  expect(sheet.getByText('adb tcpip 5555')).toBeOnTheScreen();
  hub.answer('post', connectPath, () => {
    hub.answer('get', connections, { items: [connected] });
    return connected;
  });
  fireEvent.press(sheet.getByRole('button', { name: 'Done, try again' }));
  expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
  expect(screen.queryByText(text)).toBeNull();
});

test('on the phone itself the way leads to its own settings', async () => {
  hub.answer('get', '/devices', { items: [{ ...phone, current: true }, tablet] });
  refuse('refused', 'ADB is closed on this phone.');
  const app = await openShellTab(hub, 'Actions');
  fireEvent.press(await button('How to open it'));
  await waitFor(() => expect(app.getPathname()).toBe('/services'));
});

test('the phone itself pairs in its own settings, where the window with the code can stay open', async () => {
  hub.answer('get', '/devices', { items: [{ ...phone, current: true }, tablet] });
  refuse('unpaired', 'Pair this phone first.', 409);
  const app = await openShellTab(hub, 'Actions');
  fireEvent.press(await button('Pair it'));
  await waitFor(() => expect(app.getPathname()).toBe('/services'));
  expect(screen.queryByTestId('adb-pair-sheet')).toBeNull();
});

describe('Wireless debugging that went off', () => {
  const text = 'Wireless debugging is off on this phone.';
  const askPath = '/devices/{deviceId}/wireless-debugging';
  const { foundAdbPort: _port, ...withoutPort } = phone;
  const off = {
    ...withoutPort,
    config: { ...phone.config, adbPort: undefined },
    wirelessDebuggingIsOff: true,
  };

  beforeEach(() => refuse('wireless-debugging-off', text, 409));

  test('is opened by a message to the phone, and the page goes on with the new port', async () => {
    hub.answer('get', '/devices', { items: [off] });
    hub.answer('post', askPath, undefined);
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText(text)).toBeOnTheScreen();
    fireEvent.press(await button('Open it on the phone'));
    expect(await screen.findByText('Message sent to phone')).toBeOnTheScreen();
    expect(hub.countOf('post', askPath)).toBe(1);

    await hub.connect();
    hub.answer('post', connectPath, () => {
      hub.answer('get', connections, { items: [connected] });
      return connected;
    });
    hub.answer('get', '/devices', {
      items: [
        { ...off, wirelessDebuggingIsOff: false, config: { ...phone.config, adbPort: 41_237 } },
      ],
    });
    hub.publish({ type: 'device.updated', data: { deviceId: phone.id } });
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
    expect(screen.queryByText(text)).toBeNull();
  });

  test('says when the phone gets no messages', async () => {
    const detail = 'This phone gets no messages of tsynapse.';
    hub.fail('post', askPath, 409, { detail });
    await openShellTab(hub, 'Actions');
    fireEvent.press(await button('Open it on the phone'));
    expect(await screen.findByText('Could not send a message to phone')).toBeOnTheScreen();
    expect(screen.getByText(detail)).toBeOnTheScreen();
  });

  test('is opened at once on the phone itself', async () => {
    hub.answer('get', '/devices', { items: [{ ...off, current: true }, tablet] });
    await openShellTab(hub, 'Actions');
    fireEvent.press(await button('Open Wireless debugging'));
    expect(nativePhone.calls).toContain('wireless debugging');
    expect(hub.countOf('post', askPath)).toBe(0);
  });
});

test('a silent phone is opened and closed once in the app', async () => {
  refuse('silent', 'This phone is online, but its ADB port does not answer.');
  await openShellTab(hub, 'Actions');
  fireEvent.press(await button('Open and close the port once in the app'));
  const sheet = await help();
  expect(sheet.getByText(/off and on again/)).toBeOnTheScreen();
  fireEvent.press(sheet.getByRole('button', { name: 'Not now' }));
  await waitFor(() => expect(screen.queryByTestId('adb-help-sheet')).not.toBeOnTheScreen());
  expect(hub.countOf('post', connectPath)).toBe(1);
});

describe('a port of Wireless debugging that knows no computer', () => {
  const pairPath = '/devices/{deviceId}/adb/pair';
  const laptop = { nodeId: 'laptop', displayName: 'laptop' };
  const offerComputers = (...others: readonly (typeof laptop)[]) =>
    hub.answer('get', pairPath, {
      items: [{ nodeId: adbNode.id, displayName: adbNode.displayName }, ...others],
    });
  const openSheet = async () => {
    refuse('unpaired', 'Pair this phone first.', 409);
    await openShellTab(hub, 'Actions');
    fireEvent.press(await button('Pair it'));
    return within(await screen.findByTestId('adb-pair-sheet'));
  };
  const asked = () =>
    hub.requests.filter(({ method, path }) => method === 'POST' && path.endsWith('/adb/pair'));
  const typeDialog = (sheet: Awaited<ReturnType<typeof openSheet>>) => {
    fireEvent.changeText(sheet.getByLabelText('Code'), '012 345');
    fireEvent.changeText(sheet.getByLabelText('Port'), 'Android_1A2B3C4D.local:37123');
    fireEvent.press(sheet.getByRole('button', { name: 'Pair' }));
  };

  beforeEach(() => offerComputers());

  test('is paired with the code and the port of the dialog, and then connects', async () => {
    const sheet = await openSheet();
    expect(await sheet.findByText(/^Pairs desk with this phone/)).toBeOnTheScreen();
    expect(sheet.queryByRole('radio')).toBeNull();
    fireEvent.press(sheet.getByRole('button', { name: 'Pair' }));
    expect(sheet.getByText('Enter the 6 digits.')).toBeOnTheScreen();
    expect(sheet.getByText('Enter the number after the colon.')).toBeOnTheScreen();
    expect(asked()).toHaveLength(0);

    hub.answer('post', pairPath, { nodeId: adbNode.id, inItsNetwork: true });
    hub.answer('post', connectPath, () => {
      hub.answer('get', connections, { items: [connected] });
      return connected;
    });
    typeDialog(sheet);
    expect(await screen.findByText('desk is paired')).toBeOnTheScreen();
    expect(screen.getByText('With phone, in its own network')).toBeOnTheScreen();
    expect(asked()[0]?.body).toEqual({ nodeId: adbNode.id, code: '012345', port: 37_123 });
    expect(await screen.findByText('Connected through desk')).toBeOnTheScreen();
  });

  test('is paired with the computer that was chosen', async () => {
    offerComputers(laptop);
    hub.answer('post', pairPath, { nodeId: laptop.nodeId });
    const sheet = await openSheet();
    expect(await sheet.findByRole('radio', { name: 'desk' })).toBeChecked();
    fireEvent.press(sheet.getByRole('radio', { name: 'laptop' }));
    expect(sheet.getByText(/^Pairs laptop with this phone/)).toBeOnTheScreen();
    typeDialog(sheet);
    expect(await screen.findByText('laptop is paired')).toBeOnTheScreen();
    expect(asked()[0]?.body).toHaveProperty('nodeId', laptop.nodeId);
  });

  test('is not paired before a computer is named', async () => {
    const detail = 'No computer that can run ADB is connected.';
    hub.fail('get', pairPath, 503, { type: 'urn:tsynapse:adb:no-computer', detail });
    const sheet = await openSheet();
    expect(await sheet.findByText(detail)).toBeOnTheScreen();
    expect(sheet.getByRole('button', { name: 'Pair' })).toBeDisabled();
    offerComputers();
    fireEvent.press(sheet.getByRole('button', { name: 'Try again' }));
    expect(await sheet.findByText(/^Pairs desk with this phone/)).toBeOnTheScreen();
    expect(sheet.getByRole('button', { name: 'Pair' })).toBeEnabled();
  });

  test('waits for a choice when the named computer has left', async () => {
    offerComputers(laptop);
    const sheet = await openSheet();
    await sheet.findByText(/^Pairs desk with this phone/);
    hub.answer('get', pairPath, { items: [laptop] });
    const detail = 'This computer is not connected any more. Choose another one.';
    hub.fail('post', pairPath, 409, { type: 'urn:tsynapse:adb:no-computer', detail });
    typeDialog(sheet);
    expect(await sheet.findByText(detail)).toBeOnTheScreen();
    expect(await sheet.findByText(/^desk is no longer connected/)).toBeOnTheScreen();
    expect(sheet.getByRole('button', { name: 'Pair' })).toBeDisabled();
    fireEvent.press(sheet.getByRole('radio', { name: 'laptop' }));
    expect(sheet.getByText(/^Pairs laptop with this phone/)).toBeOnTheScreen();
    expect(sheet.getByRole('button', { name: 'Pair' })).toBeEnabled();
    expect(asked()).toHaveLength(1);
  });

  test('says why it was not paired, and keeps what was typed', async () => {
    const sheet = await openSheet();
    await sheet.findByText(/^Pairs desk with this phone/);
    const detail = 'The phone did not take this code.';
    hub.fail('post', pairPath, 409, { type: 'urn:tsynapse:adb:wrong-code', detail });
    fireEvent.changeText(sheet.getByLabelText('Code'), '111111');
    fireEvent.changeText(sheet.getByLabelText('Port'), '37123');
    fireEvent.press(sheet.getByRole('button', { name: 'Pair' }));
    expect(await sheet.findByText(detail)).toBeOnTheScreen();
    expect(sheet.getByLabelText('Port')).toHaveDisplayValue('37123');
    expect(hub.countOf('post', connectPath)).toBe(1);
  });
});

test.each([
  ['no-port', 'the device has no ADB port, set one first'],
  ['unconfirmed-port', 'nobody confirmed the ADB port that was found'],
])('%s asks for the port', async (kind, detail) => {
  refuse(kind, detail, 409);
  await openShellTab(hub, 'Actions');
  fireEvent.press(await button('Set the ADB port'));
  expect(await screen.findByLabelText('ADB port')).toBeOnTheScreen();
});

test('a phone that turned out to be offline says since when', async () => {
  jest.setSystemTime(new Date(2026, 0, 15, 9, 0));
  const lastSeenAt = new Date(2026, 0, 14, 22, 14).toISOString();
  hub.answer('get', '/devices', { items: [{ ...phone, online: false, lastSeenAt }, tablet] });
  refuse('offline', 'This phone is offline.');
  await openShellTab(hub, 'Actions');
  fireEvent.press(await button('Try again'));
  await waitFor(() => expect(hub.countOf('post', connectPath)).toBe(1));
  expect(await screen.findByText('Offline since yesterday 22:14.')).toBeOnTheScreen();
  expect(await button('Try again')).toBeEnabled();
});

describe('an action that could not reach the phone', () => {
  const type = 'urn:tsynapse:adb:refused';
  const detail = 'ADB is closed on this phone.';

  beforeEach(() => hub.answer('get', connections, { items: [connected] }));

  test('leads to the same help from its message', async () => {
    hub.fail('post', '/devices/{deviceId}/adb/input', 503, { type, detail });
    await openShellTab(hub, 'Actions');
    fireEvent.press(screen.getByRole('button', { name: 'Home' }));
    expect(await screen.findByText('Not sent')).toBeOnTheScreen();
    fireEvent.press(await button('How to open it'));
    expect((await help()).getByText('adb tcpip 5555')).toBeOnTheScreen();
  });

  test('is a command that can be sent again, because it never ran', async () => {
    const commandsPath = '/devices/{deviceId}/adb/commands';
    hub.fail('post', commandsPath, 503, { type: 'urn:tsynapse:adb:not-ready', detail: 'not yet' });
    await openShellTab(hub, 'Terminal');
    fireEvent.changeText(screen.getByLabelText('ADB command'), 'shell id');
    fireEvent.press(screen.getByRole('button', { name: 'Send command' }));
    expect(await screen.findByText('Not yet.')).toBeOnTheScreen();
    hub.answer('post', commandsPath, {
      nodeId: 'desk',
      exitCode: 0,
      output: 'uid=2000',
      truncated: false,
    });
    fireEvent.press(await button('Try again'));
    expect(await screen.findByText('uid=2000')).toBeOnTheScreen();
  });

  test('is not offered again when nobody knows whether it ran', async () => {
    hub.fail('post', '/devices/{deviceId}/adb/commands', 504, { detail: 'no answer in time' });
    await openShellTab(hub, 'Terminal');
    fireEvent.changeText(screen.getByLabelText('ADB command'), 'shell id');
    fireEvent.press(screen.getByRole('button', { name: 'Send command' }));
    expect(await screen.findByText('no answer in time')).toBeOnTheScreen();
    await act(() => jest.advanceTimersByTimeAsync(500));
    expect(screen.queryByRole('button', { name: 'Try again' })).toBeNull();
  });
});
