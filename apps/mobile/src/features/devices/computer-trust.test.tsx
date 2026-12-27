import type { Node } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { ComputerSection } from './computer-section';

const mockAuthenticate = jest.fn(() => Promise.resolve({ success: true }));

jest.mock('expo-local-authentication', () => ({
  ...jest.requireActual<object>('expo-local-authentication'),
  getEnrolledLevelAsync: () => Promise.resolve(3),
  authenticateAsync: () => mockAuthenticate(),
}));

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const sure = jest.mocked(confirm);
const hub = installFakeHub();
const path = '/nodes/{nodeId}/trust/{capability}';
const allowShell = 'Allow desk to open a terminal';

const withheld: Node = {
  id: 'node-1',
  name: 'desk.example.ts.net',
  displayName: 'desk',
  os: 'linux',
  arch: 'amd64',
  version: '0.1.0',
  capabilities: ['battery'],
  withheldCapabilities: [{ capability: 'terminal', reason: 'the setting does not name it' }],
  trust: { mayAllow: true, given: [] },
  connected: true,
  connectedAt: '2026-01-02T03:04:05Z',
};

const allowed: Node = {
  ...withheld,
  capabilities: ['battery', 'terminal'],
  withheldCapabilities: [],
  trust: {
    mayAllow: true,
    given: [
      { capability: 'adb', source: 'setting' },
      { capability: 'terminal', source: 'app', by: 'phone', at: new Date().toISOString() },
    ],
  },
};

const show = (node: Node) => {
  hub.answer('get', '/nodes', { items: [node] });
  renderWithHub(hub, <ComputerSection device={{ id: 'node-1', os: 'linux' }} now={Date.now()} />);
};

const pressLater = async (name: string) =>
  fireEvent.press(await screen.findByRole('button', { name }));

beforeEach(() => {
  mockAuthenticate.mockClear();
  sure.mockReset().mockResolvedValue(true);
});

test('a computer is allowed after a question and the lock of the phone', async () => {
  show(withheld);
  hub.answer('put', path, () => {
    hub.answer('get', '/nodes', { items: [allowed] });
    return undefined;
  });
  await pressLater(allowShell);
  expect(await screen.findByText(/^Allowed by phone/)).toBeOnTheScreen();
  const asked = sure.mock.calls[0]?.[0];
  expect(asked?.title).toBe('Allow desk to open a terminal?');
  expect(asked?.message).toMatch(/run any command there/);
  expect(mockAuthenticate).toHaveBeenCalledTimes(1);
  expect(hub.countOf('put', path)).toBe(1);
});

test('without the fingerprint nothing is allowed', async () => {
  mockAuthenticate.mockResolvedValueOnce({ success: false });
  show(withheld);
  await pressLater(allowShell);
  await waitFor(() => expect(mockAuthenticate).toHaveBeenCalledTimes(1));
  expect(hub.countOf('put', path)).toBe(0);
});

test('a no to the question asks for nothing else', async () => {
  sure.mockResolvedValue(false);
  show(withheld);
  await pressLater(allowShell);
  await waitFor(() => expect(sure).toHaveBeenCalledTimes(1));
  expect(mockAuthenticate).not.toHaveBeenCalled();
  expect(hub.countOf('put', path)).toBe(0);
});

test('a device that may not allow it says who can', async () => {
  const refusal = 'only a phone or tablet can allow this';
  show({ ...withheld, trust: { mayAllow: false, refusal, given: [] } });
  expect(
    await screen.findByText(
      /^Only a phone or tablet can allow this\. Run .* trust terminal:node-1 on the computer/,
    ),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: allowShell })).toBeNull();
});

test('only what was allowed in the app can be taken back here', async () => {
  show(allowed);
  hub.answer('delete', path, () => {
    hub.answer('get', '/nodes', { items: [withheld] });
    return undefined;
  });
  expect(await screen.findByText('Set on the hub, with hub.sh trust')).toBeOnTheScreen();
  expect(screen.getAllByText('Take back')).toHaveLength(1);
  await pressLater('Stop allowing desk to open a terminal');
  expect(await screen.findByText('Not allowed to open a terminal yet')).toBeOnTheScreen();
  expect(sure).toHaveBeenCalledWith(
    expect.objectContaining({
      title: 'Stop allowing desk to open a terminal?',
      message: 'Every terminal on this computer ends immediately, with what runs in it.',
      because: 'lost',
    }),
  );
});

test('running work goes on after a no', async () => {
  sure.mockResolvedValue(false);
  show(allowed);
  await pressLater('Stop allowing desk to open a terminal');
  await waitFor(() => expect(sure).toHaveBeenCalledTimes(1));
  expect(hub.countOf('delete', path)).toBe(0);
});

test('a refusal of the hub is shown', async () => {
  show(withheld);
  hub.fail('put', path, 403, { detail: 'this device cannot allow it' });
  await pressLater(allowShell);
  expect(await screen.findByText('Not allowed')).toBeOnTheScreen();
  expect(screen.getByText(/this device cannot allow it/i)).toBeOnTheScreen();
});
