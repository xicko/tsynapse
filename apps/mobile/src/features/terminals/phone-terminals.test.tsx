import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { phone } from '@/testing/open-shell-tab';

import { useLiveArgumentsStore } from './live-arguments';
import { useTerminalStore } from './terminal-store';
import {
  answerTerminals,
  createTerminal,
  openTerminalTab,
  streamOf,
} from './testing/open-terminals';
import { usesTouch } from './uses-touch';

jest.mock('./emulator/emulator-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakeEmulatorView: unknown }>('./testing/fake-emulator')
    .FakeEmulatorView,
}));
jest.mock('./uses-touch');

const hub = installFakeHub();
const log = createTerminal('log', { deviceId: phone.id, running: 'logcat' });
const end = () => act(() => streamOf('log').receive('{"exitCode":255}'));

beforeEach(() => {
  jest.mocked(usesTouch).mockReturnValue(true);
  useTerminalStore.setState(useTerminalStore.getInitialState(), true);
  useLiveArgumentsStore.setState(useLiveArgumentsStore.getInitialState(), true);
  answerTerminals(hub, [log]);
  hub.answer('get', '/devices', { items: [phone] });
});

test('a live view is listed under the name of its phone', async () => {
  await openTerminalTab(hub);
  expect(
    await screen.findByRole('button', { name: /^phone, live over ADB · logcat runs · since/ }),
  ).toBeOnTheScreen();
});

test('a live view names the phone and what it shows', async () => {
  await openTerminalTab(hub, 'log');
  await waitFor(() =>
    expect(screen.getByRole('button', { name: 'Terminal: phone · logcat' })).toBeVisible(),
  );
  expect(screen.getByLabelText('Terminal on phone')).toBeOnTheScreen();
});

describe('a live view that ended', () => {
  test('starts again with the same command', async () => {
    act(() => useLiveArgumentsStore.getState().remember('log', ['logcat', '-v', 'time']));
    hub.answer('post', '/terminals', { ...log, id: 'next' });
    const app = await openTerminalTab(hub, 'log');
    end();
    expect(await screen.findByText('The live view ended with code 255')).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name: 'Start again' }));
    await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=next'));
    expect(hub.requests.find(({ method }) => method === 'POST')?.body).toMatchObject({
      deviceId: phone.id,
      arguments: ['logcat', '-v', 'time'],
    });
  });

  test('that another device opened can only be left, because its command is not known', async () => {
    await openTerminalTab(hub, 'log');
    end();
    expect(await screen.findByText('The live view ended with code 255')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Start again' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Leave' })).toBeOnTheScreen();
  });
});
