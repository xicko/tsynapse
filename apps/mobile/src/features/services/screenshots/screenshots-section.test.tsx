import type { Node } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { focusManager } from '@tanstack/react-query';
import type { ScreenshotObstacle } from 'tsynapse-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone, tsynapseNative } from '@/testing/fake-phone';
import { renderWithHub } from '@/testing/render-with-hub';

import { ScreenshotsSection } from './screenshots-section';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const computer = (
  id: string,
  connected = true,
  capabilities: Node['capabilities'] = ['files'],
): Node => ({
  id,
  name: id,
  displayName: id,
  version: '1',
  os: 'darwin',
  arch: 'arm64',
  capabilities,
  withheldCapabilities: [],
  connected,
  connectedAt: '2026-01-02T03:04:05Z',
});

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/devices', {
    items: [createDevice({ id: 'laptop' }), createDevice({ id: 'mini', hostsHub: true })],
  });
  hub.answer('get', '/nodes', {
    items: [
      computer('attic', false),
      computer('laptop'),
      computer('old', true, []),
      computer('mini'),
    ],
  });
});

afterEach(() => act(() => focusManager.setFocused(undefined)));

const newOnes = { name: 'Send new screenshots' };
const theSwitch = () => screen.getByRole('switch', newOnes);
const findSwitch = () => screen.findByRole('switch', newOnes);

function open(obstacle: ScreenshotObstacle) {
  phone.screenshots = {
    folder: 'DCIM/Screenshots',
    computer: { id: 'mini', name: 'mini' },
    sent: 214,
    lastSentAt: new Date().setHours(0, 0, 0, 0),
    obstacle,
  };
  show();
}

function show() {
  const { screenshots } = tsynapseNative;
  if (screenshots) renderWithHub(hub, <ScreenshotsSection screenshots={screenshots} />);
}

test('one press sends them to the computer that is always on, and another can be chosen', async () => {
  show();
  fireEvent.press(await findSwitch());
  await screen.findByRole('radio', { name: 'mini' });
  const names = screen.getAllByRole('radio').map(({ props }) => String(props['aria-label']));
  expect(names).toEqual(['mini', 'laptop', 'attic']);
  fireEvent.press(screen.getByRole('radio', { name: 'laptop' }));
  await waitFor(() => expect(screen.getByRole('radio', { name: 'laptop' })).toBeChecked());
  expect(phone.calls).toEqual(['screenshots to mini', 'screenshots to laptop']);
  expect(screen.getByText('To laptop')).toBeOnTheScreen();
  fireEvent.press(theSwitch());
  await waitFor(() => expect(theSwitch()).not.toBeChecked());
  expect(screen.getByText('To mini')).toBeOnTheScreen();
});

test('another folder is not taken', async () => {
  phone.picksFolder = 'other-folder';
  show();
  fireEvent.press(await findSwitch());
  expect(await screen.findByText('That was another folder')).toBeOnTheScreen();
  expect(theSwitch()).not.toBeChecked();
});

test('says what waits and why, and lets the owner open the folder again', async () => {
  open({ reason: 'computer-refuses', waiting: 2, detail: 'it has no room for this file' });
  expect(
    await screen.findByText(
      'mini does not take them. It says: it has no room for this file. 2 screenshots wait on this phone and go by themselves later.',
    ),
  ).toBeOnTheScreen();
  phone.screenshots &&= {
    ...phone.screenshots,
    obstacle: { reason: 'no-access', waiting: 0, detail: null },
  };
  act(() => {
    focusManager.setFocused(false);
    focusManager.setFocused(true);
  });
  fireEvent.press(await screen.findByRole('button', { name: 'Choose the folder again' }));
  await waitFor(() => expect(phone.calls).toEqual(['screenshots to mini']));
});

test('a computer that is gone can still be left', async () => {
  hub.answer('get', '/nodes', { items: [computer('laptop')] });
  open({ reason: 'computer-gone', waiting: 1, detail: null });
  expect(
    await screen.findByText(/^mini does not take files any more\. 1 screenshot waits/),
  ).toBeOnTheScreen();
  fireEvent.press(await screen.findByRole('radio', { name: 'laptop' }));
  await waitFor(() => expect(phone.calls).toEqual(['screenshots to laptop']));
});

test('says what is missing without a computer', async () => {
  hub.answer('get', '/nodes', { items: [] });
  show();
  expect(await screen.findByText(/^To send screenshots, turn on/)).toBeOnTheScreen();
  expect(screen.queryByRole('switch')).toBeNull();
});
