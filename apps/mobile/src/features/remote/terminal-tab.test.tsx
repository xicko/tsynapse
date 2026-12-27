import type { AdbResult } from '@tsynapse/api';
import {
  act,
  fireEvent,
  screen,
  waitFor,
  waitForElementToBeRemoved,
} from '@testing-library/react-native';
import { Keyboard, Platform } from 'react-native';

import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import {
  answerAsConnected,
  leaveShell,
  openShellAgain,
  openShellTab,
  phone,
  pressTab,
  selectDevice,
  tablet,
} from '@/testing/open-shell-tab';

const hub = installFakeHub();
const commandsPath = '/devices/{deviceId}/adb/commands';
const result: AdbResult = { nodeId: 'desk', exitCode: 0, output: 'Test Phone\n', truncated: false };

const commandKeyboard = Platform.OS === 'android' ? 'visible-password' : 'ascii-capable';
const field = () => screen.getByLabelText('ADB command');
const cardOf = (text: string) => screen.queryByRole('button', { name: `Use again: ${text}` });
const sent = () => hub.requests.filter(({ path }) => path.endsWith('/adb/commands'));

function run(text: string) {
  fireEvent.changeText(field(), text);
  fireEvent.press(screen.getByRole('button', { name: 'Send command' }));
}

const echo = ({ body }: FakeRequest): AdbResult => ({
  ...result,
  output: (body as { arguments: string[] }).arguments.join('|'),
});

beforeEach(() => {
  answerAsConnected(hub);
  hub.answer('post', commandsPath, result);
  hub.answer('get', '/devices/{deviceId}/apps', { items: [] });
});

test('the keyboard corrects nothing in a command and closes with the terminal', async () => {
  const dismiss = jest.spyOn(Keyboard, 'dismiss');
  await openShellTab(hub, 'Terminal');
  expect(field()).toHaveProp('autoCorrect', false);
  expect(field()).toHaveProp('keyboardType', commandKeyboard);
  dismiss.mockClear();
  pressTab('Tools');
  await waitFor(() => expect(screen.queryByLabelText('ADB command')).not.toBeOnTheScreen());
  expect(dismiss).toHaveBeenCalledTimes(1);
});

test('a command is sent as separate words and its output stays on the screen', async () => {
  await openShellTab(hub, 'Terminal');
  expect(screen.getByText('Useful commands')).toBeOnTheScreen();
  run('adb shell "echo a b"');
  expect(await screen.findByText('Test Phone')).toBeOnTheScreen();
  expect(cardOf('adb shell "echo a b"')).toBeOnTheScreen();
  expect(field().props.value).toBe('');
  expect(sent()).toEqual([
    expect.objectContaining({
      path: '/devices/phone/adb/commands',
      body: { arguments: ['shell', 'echo a b'] },
    }),
  ]);
});

test('a command that cannot be read is not sent and stays in the field', async () => {
  await openShellTab(hub, 'Terminal');
  run('shell "echo hi');
  expect(screen.getByText('A quote is not closed.')).toBeOnTheScreen();
  expect(field().props.value).toBe('shell "echo hi');
  expect(sent()).toHaveLength(0);
  fireEvent.changeText(field(), 'shell "echo hi"');
  expect(screen.queryByText('A quote is not closed.')).toBeNull();
});

test.each([
  [503, 'no node that can run ADB is connected'],
  [409, 'the device has not allowed desk yet, accept the prompt on its screen'],
  [422, 'the adb command "kill-server" is not allowed'],
  [504, 'the node did not answer in time'],
])('a refusal with %s shows under the command, which can be used again', async (status, detail) => {
  hub.fail('post', commandsPath, status, { detail });
  await openShellTab(hub, 'Terminal');
  run('shell id');
  expect(await screen.findByText(detail)).toBeOnTheScreen();
  expect(sent()).toHaveLength(1);
  fireEvent.press(screen.getByRole('button', { name: 'Use again: shell id' }));
  expect(field().props.value).toBe('shell id');
});

test('an exit code, a cut output and no output are all said', async () => {
  hub.answer('post', commandsPath, { ...result, exitCode: 127, output: '', truncated: true });
  await openShellTab(hub, 'Terminal');
  run('shell nothing');
  expect(await screen.findByText('Exit code 127')).toBeOnTheScreen();
  expect(screen.getByText('No output')).toBeOnTheScreen();
  expect(screen.getByText(/A part of it is left out/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Copy output' })).toBeNull();
});

test('a long output shows its end first and the rest on request', async () => {
  hub.answer('post', commandsPath, { ...result, output: `first${'.'.repeat(5_000)}last` });
  await openShellTab(hub, 'Terminal');
  run('shell dumpsys');
  expect(await screen.findByText(/last$/)).toBeOnTheScreen();
  expect(screen.queryByText(/^first/)).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: /^Show .* characters above/ }));
  expect(screen.getByText(/^first\.+last$/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Show .* above/ })).toBeNull();
});

test('stopping a command ends its request and says so', async () => {
  hub.answer('post', commandsPath, () => new Promise<never>(() => undefined));
  await openShellTab(hub, 'Terminal');
  run('shell sleep 20');
  fireEvent.press(await screen.findByRole('button', { name: 'Stop command' }));
  expect(await screen.findByText('Stopped before it finished.')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Stop command' })).toBeNull();
});

test('a command goes on while the screen is left and its answer is there on return', async () => {
  const running = createGate();
  hub.answer('post', commandsPath, async () => {
    await running.pass();
    return result;
  });
  const app = await openShellTab(hub, 'Terminal');
  run('shell sleep 20');
  expect(await screen.findByText(/You can leave this screen/)).toBeOnTheScreen();
  fireEvent.changeText(screen.getByLabelText('ADB command'), 'shell id');
  await leaveShell(app);
  running.open();
  await act(() => jest.advanceTimersByTimeAsync(10 * 60_000));
  await openShellAgain();
  expect(await screen.findByText('Test Phone')).toBeOnTheScreen();
  expect(sent()).toHaveLength(1);
  expect(screen.getByLabelText('ADB command')).toHaveProp('value', 'shell id');
});

test('a slow command has more time than other requests, but not without end', async () => {
  hub.answer('post', commandsPath, () => new Promise<never>(() => undefined));
  await openShellTab(hub, 'Terminal');
  run('shell sleep 100');
  await act(() => jest.advanceTimersByTimeAsync(80_000));
  expect(screen.getByRole('button', { name: 'Stop command' })).toBeOnTheScreen();
  await act(() => jest.advanceTimersByTimeAsync(11_000));
  expect(screen.getByText(/The hub did not answer/)).toBeOnTheScreen();
});

test('each device keeps its own output', async () => {
  hub.answer('post', commandsPath, echo);
  await openShellTab(hub, 'Terminal');
  run('shell for phone');
  expect(await screen.findByText('shell|for|phone')).toBeOnTheScreen();
  await selectDevice(phone, tablet);
  expect(screen.queryByText('shell|for|phone')).toBeNull();
  run('shell for tablet');
  expect(await screen.findByText('shell|for|tablet')).toBeOnTheScreen();
  expect(sent().map(({ path }) => path)).toEqual([
    '/devices/phone/adb/commands',
    '/devices/tablet/adb/commands',
  ]);
  await selectDevice(tablet, phone);
  expect(screen.getByText('shell|for|phone')).toBeOnTheScreen();
});

test('clearing removes what ended and keeps what still runs', async () => {
  await openShellTab(hub, 'Terminal');
  expect(screen.queryByRole('button', { name: 'Clear output' })).toBeNull();
  run('shell first');
  expect(await screen.findByText('Test Phone')).toBeOnTheScreen();
  hub.answer('post', commandsPath, () => new Promise<never>(() => undefined));
  run('shell second');
  await screen.findByRole('button', { name: 'Stop command' });
  fireEvent.press(screen.getByRole('button', { name: 'Clear output' }));
  await waitForElementToBeRemoved(() => cardOf('shell first'));
  expect(cardOf('shell second')).toBeOnTheScreen();
});
