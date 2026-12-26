import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const row = /^Apps That Send Without Asking/;
const browser = { packageName: 'com.example.browser', name: 'Browser' };
const reader = { packageName: 'com.example.reader', name: 'Reader' };

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/devices', { items: [] });
});

test('an app that may send without asking can be taken back in the settings', async () => {
  phone.trustedApps = [browser, reader];
  await openApp(hub, '/settings');
  fireEvent.press(await screen.findByRole('button', { name: row }));
  const sheet = within(await screen.findByTestId('trusted-apps-sheet'));
  fireEvent.press(await sheet.findByRole('button', { name: 'Ask again for Browser' }));
  await waitFor(() => expect(sheet.queryByText('Browser')).not.toBeOnTheScreen());
  expect(sheet.getByText('Reader')).toBeOnTheScreen();
  expect(phone.trustedApps).toEqual([reader]);
});

test('the settings say nothing about it while no app may do it', async () => {
  await openApp(hub, '/settings');
  await screen.findByRole('button', { name: /^Change Hub Address/ });
  expect(screen.queryByRole('button', { name: row })).toBeNull();
});
