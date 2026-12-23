import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';

import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { answerAsConnected, phone, tablet } from '@/testing/open-shell-tab';

import { useRemoteStore } from './remote-store';

const hub = installFakeHub();

beforeEach(() => {
  useRemoteStore.setState({ deviceId: tablet.id });
  answerAsConnected(hub);
  hub.answer('get', '/devices/{deviceId}', phone);
});

async function openShellFromList() {
  fireEvent.press(await screen.findByRole('button', { name: 'Open the shell of phone' }));
}

async function openShellFromDetails() {
  fireEvent.press(await screen.findByRole('button', { name: 'Open Shell' }));
}

test('the shell opens from the list with that device selected', async () => {
  const app = await openApp(hub, '/devices');
  await openShellFromList();
  await waitFor(() => expect(app.getPathname()).toBe('/shell'));
  expect(await screen.findByRole('button', { name: 'Device: phone' })).toBeOnTheScreen();
});

test.each([
  ['closes details that came from the list', '/devices', false],
  ['keeps details from a direct link to go back to', '/devices/phone', true],
])('opening the shell %s, with one tab bar', async (_, start, canGoBackToDetails) => {
  const app = await openApp(hub, start);
  if (start === '/devices') {
    fireEvent.press(await screen.findByRole('button', { name: /^phone, / }));
    await waitFor(() => expect(app.getPathname()).toBe('/devices/phone'));
  }
  await openShellFromDetails();
  await waitFor(() => expect(app.getPathname()).toBe('/shell'));
  expect(await screen.findByRole('button', { name: 'Device: phone' })).toBeOnTheScreen();
  const bars = screen.getAllByRole('button', {
    name: /^More, Phone control is open/,
    includeHiddenElements: true,
  });
  expect(bars).toHaveLength(1);
  expect(router.canDismiss()).toBe(canGoBackToDetails);
});
