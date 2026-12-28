import type { ReleasedApp } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Linking } from 'react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { LinuxApp } from './linux-app';

const hub = installFakeHub();

const offered = (name: string, app: Pick<ReleasedApp, 'os' | 'arch' | 'bundle'>): ReleasedApp => ({
  name,
  sizeBytes: 80_000_000,
  sha256: 'a'.repeat(64),
  ...app,
});

const apps = [
  offered('tsynapse-windows-amd64.exe', { os: 'windows', arch: 'amd64', bundle: 'nsis' }),
  offered('tsynapse-linux-amd64.deb', { os: 'linux', arch: 'amd64', bundle: 'deb' }),
  offered('tsynapse-linux-amd64.AppImage', { os: 'linux', arch: 'amd64', bundle: 'appimage' }),
];

function browseWith(userAgent: string) {
  Object.defineProperty(navigator, 'userAgent', { value: userAgent, configurable: true });
  hub.answer('get', '/programs', { version: '2026.1.1', items: [], apps });
  renderWithHub(hub, <LinuxApp />);
}

test('a browser on Linux gets the desktop app in both forms', async () => {
  const openURL = jest.spyOn(Linking, 'openURL').mockResolvedValue();
  browseWith('Mozilla/5.0 (X11; Linux x86_64) Chrome/140.0');
  fireEvent.press(await screen.findByText('For Debian and Ubuntu'));
  fireEvent.press(screen.getByText('For any other Linux'));
  expect(openURL.mock.calls).toEqual([
    [`${hub.url}/api/v1/programs/tsynapse-linux-amd64.deb`],
    [`${hub.url}/api/v1/programs/tsynapse-linux-amd64.AppImage`],
  ]);
});

test('without an app for its processor there is no section', async () => {
  browseWith('Mozilla/5.0 (X11; Linux aarch64) Firefox/145.0');
  await waitFor(() => expect(hub.countOf('get', '/programs')).toBe(1));
  expect(screen.queryByText('Desktop app')).toBeNull();
});

test.each(['Mozilla/5.0 (Linux; Android 17) Chrome/140.0', 'Mozilla/5.0 (Windows NT 10.0)'])(
  'nobody asks for it with %s',
  (userAgent) => {
    browseWith(userAgent);
    expect(hub.countOf('get', '/programs')).toBe(0);
    expect(screen.queryByText('Desktop app')).toBeNull();
  },
);
