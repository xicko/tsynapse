import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Linking } from 'react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { installFakeShell } from '@/testing/fake-shell';
import { renderWithHub } from '@/testing/render-with-hub';

import { UsualAction } from './device-actions';

jest.mock('@/desktop/shell', () => jest.requireActual<object>('@/testing/fake-shell'));

const hub = installFakeHub();
const shell = installFakeShell();
const addresses = ['100.64.0.2', 'fd7a:115c:a1e0::2'];
const opener = () => screen.queryByRole('button', { name: /^Open the screen of/ });

function show(os: string) {
  hub.respond('get', '/devices', () => Response.json({ items: [] }));
  renderWithHub(hub, <UsualAction device={createDevice({ os, addresses })} menu={[]} />);
}

test('the desktop app opens the screen itself, and names only the system and the address', async () => {
  const openUrl = jest.spyOn(Linking, 'openURL');
  show('windows');
  await shell.show({ screens: ['windows'] });
  fireEvent.press(await screen.findByRole('button', { name: /^Open the screen of/ }));
  await waitFor(() => expect(shell.calls.openScreen).toHaveBeenCalledWith('windows', '100.64.0.2'));
  expect(openUrl).not.toHaveBeenCalled();
});

test('a button is there only while a program opens such a screen', async () => {
  show('macOS');
  await shell.show({ screens: ['windows'] });
  expect(opener()).not.toBeOnTheScreen();
  await shell.show({ screens: ['windows', 'macos'] });
  expect(opener()).toBeOnTheScreen();
});

test('says why the screen did not open', async () => {
  shell.refuse('openScreen', 'no program here opens the screen of this computer');
  show('macOS');
  await shell.show({ screens: ['macos'] });
  fireEvent.press(await screen.findByRole('button', { name: /^Open the screen of/ }));
  expect(await screen.findByText(/no program here opens/)).toBeOnTheScreen();
});
