import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const name = 'Send from this phone';

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/clips', { items: [] });
  hub.answer('get', '/settings', {
    alertsEnabled: true,
    wakeEnabled: true,
    clipboardShared: true,
    updatedAt: '2026-01-02T03:04:05Z',
  });
});

test('a phone that does not use root has no such switch', async () => {
  await openApp(hub, '/copied');
  await screen.findByRole('switch', { name: 'Copy to this phone' });
  expect(screen.queryByRole('switch', { name })).toBeNull();
});

test('copying alone is enough after one press, and another one ends it', async () => {
  phone.sendsCopies = false;
  await openApp(hub, '/copied');
  const sending = await screen.findByRole('switch', { name });
  expect(sending).not.toBeChecked();
  fireEvent.press(sending);
  await waitFor(() => expect(sending).toBeChecked());
  expect(await screen.findByText(/show a short message/)).toBeOnTheScreen();
  fireEvent.press(sending);
  await waitFor(() => expect(sending).not.toBeChecked());
  expect(phone.rootCalls).toEqual(['copies on', 'copies off']);
});

test('the switch goes when the root app says no, and the page says why', async () => {
  phone.sendsCopies = false;
  phone.root = () => Promise.resolve('refused');
  await openApp(hub, '/copied');
  fireEvent.press(await screen.findByRole('switch', { name }));
  expect(await screen.findByText(/Root was not allowed/)).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByRole('switch', { name })).not.toBeOnTheScreen());
});
