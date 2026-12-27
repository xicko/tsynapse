import type { Settings } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const updatedAt = '2026-01-02T03:04:05Z';
const row = 'Add a tile to send what I copied';
let shared: boolean | undefined;

const settings = (): Settings => ({
  alertsEnabled: true,
  wakeEnabled: true,
  updatedAt,
  ...(shared === undefined ? {} : { clipboardShared: shared }),
});

beforeEach(() => {
  resetPhone();
  shared = true;
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/clips', { items: [] });
  hub.answer('get', '/settings', settings);
  hub.answer('patch', '/settings', ({ body }) => {
    shared = (body as Partial<Settings>).clipboardShared;
    return settings();
  });
});

test('the ways to send on the phone follow the switch of the hub', async () => {
  shared = false;
  await openApp(hub, '/copied');
  const share = await screen.findByRole('switch', { name: 'Share what I copy' });
  await waitFor(() => expect(phone.offersSending).toBe(false));
  expect(screen.queryByRole('button', { name: row })).toBeNull();
  fireEvent.press(share);
  await waitFor(() => expect(phone.offersSending).toBe(true));
  expect(await screen.findByRole('button', { name: row })).toBeOnTheScreen();
});

test('an older hub changes nothing on the phone', async () => {
  shared = undefined;
  await openApp(hub, '/copied');
  await screen.findByText('The hub needs an update');
  expect(phone.offersSending).toBeUndefined();
});

test('this phone can stay out of it', async () => {
  await openApp(hub, '/copied');
  const taking = await screen.findByRole('switch', { name: 'Copy it to this phone, too' });
  expect(taking).toBeChecked();
  fireEvent.press(taking);
  await waitFor(() => expect(taking).not.toBeChecked());
  expect(phone.takesCopies).toBe(false);
});

test('the offer goes when the tile is there', async () => {
  await openApp(hub, '/copied');
  fireEvent.press(await screen.findByRole('button', { name: row }));
  expect(await screen.findByText('The tile is in the quick settings')).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByRole('button', { name: row })).not.toBeOnTheScreen());
});

test('says how to add the tile when Android does not offer it, and says nothing after a no', async () => {
  phone.tileOutcome = 'not-added';
  await openApp(hub, '/copied');
  const offer = await screen.findByRole('button', { name: row });
  fireEvent.press(offer);
  await waitFor(() => expect(offer).toBeEnabled());
  expect(screen.queryByText(/press the pencil/)).toBeNull();
  phone.tileOutcome = 'by-hand';
  fireEvent.press(offer);
  expect(await screen.findByText(/press the pencil/)).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: row })).toBeOnTheScreen();
});
