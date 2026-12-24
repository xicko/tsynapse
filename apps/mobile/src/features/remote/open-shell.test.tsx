import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';

import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import {
  answerAsConnected,
  headerOf,
  phone,
  rememberPhone,
  tablet,
} from '@/testing/open-shell-tab';

jest.mock('./screen/player/player-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakePlayerView: unknown }>('./screen/testing/fake-player')
    .FakePlayerView,
}));

const hub = installFakeHub();

beforeEach(() => {
  rememberPhone(hub, tablet.id);
  answerAsConnected(hub);
  hub.answer('get', '/devices/{deviceId}', phone);
});

async function openShellFromList() {
  fireEvent.press(await screen.findByRole('button', { name: 'Phone control of phone' }));
}

async function openShellFromDetails() {
  fireEvent.press(await screen.findByRole('button', { name: 'Phone control' }));
}

test('the shell opens from the list with that device selected', async () => {
  const app = await openApp(hub, '/devices');
  await openShellFromList();
  await waitFor(() => expect(app.getPathname()).toBe('/shell'));
  expect(await screen.findByRole('button', { name: headerOf(phone) })).toBeOnTheScreen();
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
  expect(await screen.findByRole('button', { name: headerOf(phone) })).toBeOnTheScreen();
  expect(screen.getAllByTestId('tab-list', { includeHiddenElements: true })).toHaveLength(1);
  expect(screen.getByRole('tab', { name: 'Phone control' })).toBeSelected();
  expect(router.canDismiss()).toBe(canGoBackToDetails);
});

test('the screen of a phone opens from its details with one press', async () => {
  const app = await openApp(hub, '/devices/phone');
  fireEvent.press(await screen.findByRole('button', { name: 'See the screen' }));
  await waitFor(() => expect(app.getPathnameWithParams()).toContain('section=screen'));
  expect(await screen.findByRole('tab', { name: 'Screen' })).toHaveProp('aria-selected', true);
  await waitFor(() => expect(hub.countOf('post', '/screens')).toBe(1));
});
