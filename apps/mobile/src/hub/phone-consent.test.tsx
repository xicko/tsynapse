import type { Consent } from '@tsynapse/api';
import { ToastHost } from '@tsynapse/ui';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { useEffect } from 'react';

import { installFakeHub, json, problem } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { failureMessage } from './failure';
import { hubFetchWithin } from './hub-fetch';
import { useHub, type HubSession } from './hub-session';

const hub = installFakeHub();
const consentId = '0197f0a0-0000-7000-8000-000000000001';
const waiting: Consent = {
  id: consentId,
  deviceId: 'desk',
  deviceName: 'desk',
  says: 'Open a terminal on server',
  state: 'waiting',
  createdAt: '2026-12-29T08:00:00Z',
  expiresAt: '2026-12-29T08:10:00Z',
};
let session: HubSession;
let state: Consent['state'];

function Session() {
  const own = useHub();
  useEffect(() => {
    session = own;
  }, [own]);
  return <ToastHost />;
}

beforeEach(async () => {
  state = 'waiting';
  hub.answer('get', '/consents/{consentId}', () => ({ ...waiting, state }));
  hub.answer('post', '/consents/{consentId}/decision', { ...waiting, state: 'denied' });
  hub.respond('patch', '/settings', () => {
    if (state === 'allowed') return json(200, { wakeEnabled: true });
    if (state === 'denied') return problem(403, { detail: 'your phone said no to this' });
    return problem(403, {
      type: 'urn:tsynapse:needs-phone',
      instance: `/api/v1/consents/${consentId}`,
      detail: 'only your phone can approve this',
    });
  });
  renderWithHub(hub, <Session />);
  await hub.connect();
});

const save = () =>
  session.api
    .PATCH('/settings', { body: { wakeEnabled: true }, fetch: hubFetchWithin(1_000) })
    .then(({ data }) => data, failureMessage);

function answer(next: Consent['state']) {
  state = next;
  hub.publish({ type: 'consents.updated', data: undefined });
}

test('a computer waits for the phone and then does the same once more', async () => {
  const saved = save();
  await screen.findByText('Approve this on your phone');
  expect(screen.getByText('Open a terminal on server')).toBeOnTheScreen();
  answer('allowed');
  expect(await saved).toEqual({ wakeEnabled: true });
  await waitFor(() =>
    expect(screen.queryByText('Approve this on your phone')).not.toBeOnTheScreen(),
  );
  const bodies = hub.requests.filter(({ path }) => path === '/settings').map(({ body }) => body);
  expect(bodies).toEqual([{ wakeEnabled: true }, { wakeEnabled: true }]);
});

test('a request that opens two computers is asked for each of them', async () => {
  const second = '0197f0a0-0000-7000-8000-000000000002';
  const states: Record<string, string> = { [consentId]: 'waiting', [second]: 'waiting' };
  hub.answer('get', '/consents/{consentId}', ({ path }) => {
    const id = path.endsWith(second) ? second : consentId;
    const says = `Change files on ${id === second ? 'laptop' : 'server'}`;
    return { ...waiting, id, says, state: states[id] === 'allowed' ? 'allowed' : 'waiting' };
  });
  hub.respond('patch', '/settings', () => {
    const open = [consentId, second].find((id) => states[id] === 'waiting');
    if (open === undefined) return json(200, { wakeEnabled: true });
    const type = 'urn:tsynapse:needs-phone';
    return problem(403, { type, instance: `/api/v1/consents/${open}` });
  });
  const saved = save();
  await screen.findByText('Change files on server');
  states[consentId] = 'allowed';
  hub.publish({ type: 'consents.updated', data: undefined });
  await screen.findByText('Change files on laptop');
  states[second] = 'allowed';
  hub.publish({ type: 'consents.updated', data: undefined });
  expect(await saved).toEqual({ wakeEnabled: true });
});

test('a no of the phone is told', async () => {
  const saved = save();
  await screen.findByText('Approve this on your phone');
  answer('denied');
  expect(await saved).toBe('your phone said no to this');
});

test('the request can be cancelled, and the phone does not ask any more', async () => {
  const saved = save();
  await screen.findByText('Approve this on your phone');
  fireEvent.press(screen.getByRole('button', { name: 'Cancel' }));
  expect(await saved).toBe('You cancelled it before your phone answered.');
  await waitFor(() => expect(hub.countOf('post', '/consents/{consentId}/decision')).toBe(1));
  expect(hub.countOf('patch', '/settings')).toBe(1);
});
