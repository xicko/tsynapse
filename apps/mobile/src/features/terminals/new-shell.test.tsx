import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { colorsOf, usualColor } from '@tsynapse/ui';

import { installFakeHub, json, problem } from '@/testing/fake-hub';
import { useThemeStore } from '@/theme/theme-store';

import { emulatorTheme } from './emulator/emulator-theme';
import { useTerminalStore } from './terminal-store';
import {
  answerTerminals,
  connectTo,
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
const one = createTerminal('one');
const size = { columns: 47, rows: 30 };

const pressLater = async (name: string) =>
  fireEvent.press(await screen.findByRole('button', { name }));
const asked = () => hub.requests.filter(({ method }) => method === 'POST').map(({ body }) => body);

beforeEach(() => {
  jest.mocked(usesTouch).mockReturnValue(true);
  useTerminalStore.setState({ ...useTerminalStore.getInitialState(), lastSize: size }, true);
  answerTerminals(hub);
  hub.answer('post', '/terminals', one);
});

test.each(['dark', 'light'] as const)('a program hears of the %s theme', async (choice) => {
  const { foreground, background } = emulatorTheme(choice, colorsOf(choice, usualColor));
  act(() => useThemeStore.getState().choose(choice));
  await openTerminalTab(hub);
  await pressLater('Open a terminal on desk');
  await waitFor(() => expect(asked()).toHaveLength(1));
  expect(asked()).toEqual([{ nodeId: 'desk', ...size, foreground, background }]);
  for (const colour of [foreground, background]) expect(colour).toMatch(/^#[\da-f]{6}$/i);
});

test('a hub that does not know the colours is asked without them', async () => {
  hub.respond('post', '/terminals', ({ body }) =>
    typeof body === 'object' && body !== null && 'foreground' in body
      ? problem(422, { errors: [{ location: 'body.foreground', message: 'unexpected property' }] })
      : json(200, one),
  );
  await openTerminalTab(hub);
  await pressLater('Open a terminal on desk');
  await waitFor(() => expect(streamOf('one')).toBeDefined());
  expect(asked()).toHaveLength(2);
  expect(asked()[1]).toEqual({ nodeId: 'desk', ...size });
});

test('each press asks with a key of its own', async () => {
  const keys: (string | null)[] = [];
  hub.respond('post', '/terminals', ({ headers }) => {
    keys.push(headers.get('Idempotency-Key'));
    return keys.length > 1 ? json(201, one) : problem(409, { detail: 'close a terminal first' });
  });
  await openTerminalTab(hub);
  await pressLater('Open a terminal on desk');
  await screen.findByText(/close a terminal first/i);
  await pressLater('Open a terminal on desk');
  await waitFor(() => expect(streamOf('one')).toBeDefined());
  expect(new Set(keys).size).toBe(2);
  for (const key of keys) expect(key).toMatch(/^[\w-]{8,64}$/);
});

test('the switch keeps new terminals out of tmux', async () => {
  await openTerminalTab(hub);
  await pressLater('Open a terminal on desk');
  await screen.findByLabelText(/^Terminal on /);
  connectTo('one');
  await pressLater('Terminal options');
  const option = await screen.findByRole('switch', { name: 'Continue after a restart' });
  expect(option).toBeChecked();
  fireEvent.press(option);
  expect(option).not.toBeChecked();
  expect(useTerminalStore.getState().outlivesNode).toBe(false);
});

test('without the switch the hub is asked for a terminal without tmux', async () => {
  useTerminalStore.setState({ outlivesNode: false });
  await openTerminalTab(hub);
  await pressLater('Open a terminal on desk');
  await waitFor(() => expect(asked()).toHaveLength(1));
  expect(asked()[0]).toMatchObject({ withoutTmux: true });
});
