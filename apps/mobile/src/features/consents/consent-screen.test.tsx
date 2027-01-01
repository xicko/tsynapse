import type { Approvers, Consent } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { at, idOf } from '@/testing/every-answer/basics';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
const doubleTap = 1_000;
const items = [{ deviceId: 'phone', name: 'Pixel' }];
const asked: Consent = {
  id: idOf(1),
  deviceId: 'desk',
  deviceName: 'desk',
  says: 'Start Claude Code on server, and it changes files and runs commands without asking',
  detail: 'remove the old logs',
  state: 'waiting',
  createdAt: at(-1),
  expiresAt: at(9),
};

async function show(
  consent: Partial<Consent> = {},
  approvers: Approvers = { mayApprove: true, because: 'phone', items },
) {
  hub.answer('get', '/approvers', approvers);
  let current: Consent = { ...asked, ...consent };
  hub.answer('get', '/consents/{consentId}', () => current);
  hub.answer('post', '/consents/{consentId}/decision', ({ body }) => {
    const { decision } = body as { readonly decision: 'allow' | 'deny' };
    current = {
      ...current,
      state: decision === 'allow' ? 'allowed' : 'denied',
      decidedBy: 'Pixel',
    };
    return current;
  });
  await openApp(hub, `/consents/${asked.id}`);
  const page = await screen.findByTestId('consent');
  const layout = (y: number, height: number) => ({
    nativeEvent: { layout: { x: 0, y, width: 390, height } },
  });
  fireEvent(page, 'layout', layout(0, 500));
  fireEvent(screen.getByTestId('request-end'), 'layout', layout(300, 0));
  await act(() => jest.advanceTimersByTimeAsync(doubleTap));
}

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('the phone shows the whole request and allows it', async () => {
  await show();
  for (const text of [asked.says, 'remove the old logs', 'desk']) {
    expect(screen.getByText(text)).toBeOnTheScreen();
  }
  fireEvent.press(screen.getByRole('button', { name: 'Allow' }));
  expect(await screen.findByText('Allowed on Pixel')).toBeOnTheScreen();
  const [sent] = hub.requests.filter(({ method }) => method === 'POST');
  await waitFor(() => expect(sent?.body).toEqual({ decision: 'allow' }));
});

test('a computer can only say no', async () => {
  await show({}, { mayApprove: false, because: 'phone', items });
  expect(screen.queryByRole('button', { name: 'Allow' })).toBeNull();
  expect(screen.getByText('Your phone has to approve this: Pixel.')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Deny' }));
  expect(await screen.findByText('Denied on Pixel')).toBeOnTheScreen();
});

test('a computer that may approve still leaves a camera to a phone', async () => {
  hub.answer('get', '/devices', {
    items: [createDevice({ id: 'desk', os: 'linux', current: true })],
  });
  await show({ onlyPhone: true }, { mayApprove: true, because: 'setting', items });
  expect(screen.queryByRole('button', { name: 'Allow' })).toBeNull();
  expect(screen.getByText(/^Only a phone or tablet can allow this/)).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Deny' })).toBeOnTheScreen();
});

test('a phone allows what only a phone can allow', async () => {
  hub.answer('get', '/devices', {
    items: [createDevice({ id: 'phone', os: 'android', current: true })],
  });
  await show({ onlyPhone: true });
  expect(screen.getByRole('button', { name: 'Allow' })).toBeEnabled();
});

test('a request that is over has no buttons', async () => {
  await show({ state: 'expired' });
  expect(
    screen.getByText('Nobody answered in time. The computer can ask again.'),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Allow' })).toBeNull();
});

test('an approval that lasts can be ended', async () => {
  const lasting = { lastsSeconds: 3_600, detail: '', decidedBy: 'Pixel', expiresAt: at(42) };
  await show({ ...lasting, state: 'allowed' });
  expect(screen.getByText(/^It counts until /)).toBeOnTheScreen();
  hub.answer('delete', '/consents/{consentId}', () => {
    hub.answer('get', '/consents/{consentId}', { ...asked, ...lasting, state: 'over' });
    return undefined;
  });
  fireEvent.press(screen.getByRole('button', { name: 'End it now' }));
  expect(await screen.findByText('This approval has ended.')).toBeOnTheScreen();
});
