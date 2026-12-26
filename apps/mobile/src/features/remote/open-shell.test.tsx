import { fireEvent, screen, waitFor } from '@testing-library/react-native';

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

test.each([
  ['the list', '/devices', openShellFromList],
  ['its page', '/devices/phone', openShellFromDetails],
])(
  'the shell opens from %s with that device selected, and Back leads there',
  async (_, start, open) => {
    const app = await openApp(hub, start);
    await open();
    await waitFor(() => expect(app.getPathname()).toBe('/shell'));
    expect(await screen.findByRole('button', { name: headerOf(phone) })).toBeOnTheScreen();
    fireEvent.press(screen.getByLabelText('Back'));
    await waitFor(() => expect(app.getPathname()).toBe(start));
  },
);

test('the old address opens it with the phone that was used last, and leads to the devices', async () => {
  const app = await openApp(hub, '/shell');
  expect(await screen.findByRole('button', { name: headerOf(tablet) })).toBeOnTheScreen();
  fireEvent.press(screen.getByLabelText('Back'));
  await waitFor(() => expect(app.getPathname()).toBe('/devices'));
});

test('the screen of a phone opens from its details with one press', async () => {
  const app = await openApp(hub, '/devices/phone');
  fireEvent.press(await screen.findByRole('button', { name: 'See the screen' }));
  await waitFor(() => expect(app.getPathnameWithParams()).toContain('section=screen'));
  expect(await screen.findByRole('tab', { name: 'Screen' })).toHaveProp('aria-selected', true);
  await waitFor(() => expect(hub.countOf('post', '/screens')).toBe(1));
});
