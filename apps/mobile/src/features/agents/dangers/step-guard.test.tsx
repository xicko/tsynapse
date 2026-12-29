import type { AgentStepGuard } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer } from '@/features/agents/testing/fake-agents';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const guardPath = '/agent-step-guards/{nodeId}/question';
const notKnown = /^Did not load: .*protection of dangerous steps/;
const row = (detail: string) => screen.findByRole('button', { name: `Dangerous steps, ${detail}` });

const guardIs = (guard: Partial<AgentStepGuard> = {}) =>
  hub.answer('post', guardPath, {
    isOn: false,
    knowsKey: false,
    program: '/bin/tsyn',
    ...guard,
  });

async function open(node = computer('desk'), os = 'linux') {
  const desk = createDevice({ id: 'desk', os });
  hub.answer('get', '/devices', { items: [desk] });
  hub.answer('get', '/devices/{deviceId}', desk);
  hub.answer('get', '/nodes', { items: [node] });
  await openApp(hub, '/devices/desk?tab=settings');
  await screen.findByRole('button', { name: 'Rename' });
}

beforeEach(() => {
  resetPhone();
  phone.ownerKey = { state: 'there', publicKey: 'a2V5', code: 'e404 bcda b955 e94e aff3' };
});

test('a computer is protected with a command, and says how to end it', async () => {
  guardIs();
  await open();
  fireEvent.press(await row('Need no fingerprint'));
  expect(await screen.findByText(/^This guards against mistakes/)).toBeOnTheScreen();
  expect(screen.getByText("sudo '/bin/tsyn' owner-key --allow a2V5 --for steps")).toBeOnTheScreen();
  guardIs({ isOn: true, knowsKey: true });
  fireEvent.press(screen.getByRole('button', { name: 'I ran it' }));
  expect(
    await screen.findByText("sudo '/bin/tsyn' owner-key --forget --for steps"),
  ).toBeOnTheScreen();
  expect(
    await screen.findByText('Need your fingerprint', { includeHiddenElements: true }),
  ).toBeOnTheScreen();
});

test('a phone without a key says what the key is for', async () => {
  phone.ownerKey = { state: 'missing', publicKey: null, code: null };
  guardIs();
  await open();
  fireEvent.press(await row('Need no fingerprint'));
  expect(await screen.findByRole('button', { name: 'Create the key' })).toBeOnTheScreen();
  expect(screen.getByText(/^With this, agents on desk need your fingerprint/)).toBeOnTheScreen();
});

test('a computer that cannot do it has no such row', async () => {
  hub.fail('post', guardPath, 409, {
    type: 'urn:tsynapse:agents:older-node',
    detail: 'too old',
  });
  await open();
  await waitFor(() => expect(hub.countOf('post', guardPath)).toBe(1));
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  expect(screen.queryByText('Dangerous steps')).toBeNull();
  expect(screen.queryByText(notKnown)).toBeNull();
});

test('a page that does not know the protection says so, and asks again', async () => {
  hub.fail('post', guardPath, 500);
  await open();
  expect(await screen.findByText(notKnown)).toBeOnTheScreen();
  guardIs({ isOn: true });
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  expect(await row('Need your fingerprint')).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByText(notKnown)).not.toBeOnTheScreen());
});

test.each([
  ['with Windows', computer('desk', { os: 'windows' })],
  ['without agents', computer('desk', { capabilities: ['battery'] })],
  ['that is away', computer('desk', { connected: false })],
])('a computer %s is not asked', async (_, node) => {
  guardIs();
  await open(node);
  expect(hub.countOf('post', guardPath)).toBe(0);
});
