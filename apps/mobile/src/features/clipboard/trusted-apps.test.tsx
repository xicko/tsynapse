import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const row = /^Send without asking/;
const browser = { packageName: 'com.example.browser', name: 'Browser' };
const reader = { packageName: 'com.example.reader', name: 'Reader' };

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/clips', { items: [] });
  hub.answer('get', '/clips/pins', { items: [] });
  hub.answer('get', '/settings', {
    alertsEnabled: true,
    wakeEnabled: true,
    clipboardShared: true,
    updatedAt: new Date().toISOString(),
  });
});

test('an app that may send without asking can be taken back where the clipboard is shared', async () => {
  phone.trustedApps = [browser, reader];
  await openApp(hub, '/copied');
  fireEvent.press(await screen.findByRole('button', { name: row }));
  const sheet = within(await screen.findByTestId('trusted-apps-sheet'));
  fireEvent.press(await sheet.findByRole('button', { name: 'Ask again for Browser' }));
  await waitFor(() => expect(sheet.queryByText('Browser')).not.toBeOnTheScreen());
  expect(sheet.getByText('Reader')).toBeOnTheScreen();
  expect(phone.trustedApps).toEqual([reader]);
});

test('nothing is said about it while no app may do it', async () => {
  await openApp(hub, '/copied');
  await screen.findByRole('switch', { name: 'Share clipboard' });
  expect(screen.queryByRole('button', { name: row })).toBeNull();
});
