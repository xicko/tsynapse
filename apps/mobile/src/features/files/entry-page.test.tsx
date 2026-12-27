import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { contentOf } from './testing/content';
import { resetFileSystem } from './testing/engine-harness';
import { FakeFiles } from './testing/fake-files';

jest.mock('./on-device/native-digest', () => jest.requireActual<object>('./testing/fake-digest'));

const hub = installFakeHub();
let files: FakeFiles;

beforeEach(() => {
  resetFileSystem();
  files = new FakeFiles(hub);
  hub.answer('get', '/devices', { items: [] });
  resizeWindow(1280);
});

afterEach(restoreWindow);

const row = (name: string) => screen.findByRole('button', { name: new RegExp(`^${name}, `) });

test('a file opens beside the list in a wide window, and in a sheet in a narrow one', async () => {
  const file = files.store('film.mp4', contentOf(3_000));
  const app = await openApp(hub, '/storage');
  expect(await screen.findByText('Choose a file')).toBeOnTheScreen();
  fireEvent.press(await row('film.mp4'));
  expect(await screen.findByText(file.sha256)).toBeOnTheScreen();
  expect(app.getPathnameWithParams()).toBe(`/storage?show=${file.id}`);
  expect(await row('film.mp4')).toHaveProp('aria-current', true);

  resizeWindow(500);
  await waitFor(() => expect(screen.queryByText(file.sha256)).not.toBeOnTheScreen());
  fireEvent.press(await row('film.mp4'));
  expect(await screen.findByText('File')).toBeOnTheScreen();
});

test('a file that is deleted leaves the place beside the list free', async () => {
  const file = files.store('film.mp4', contentOf(3_000));
  files.store('notes.txt', contentOf(10));
  const app = await openApp(hub, `/storage?show=${file.id}`);
  fireEvent.press(await screen.findByRole('button', { name: 'Delete' }));
  await screen.findByText('Delete this file?');
  fireEvent.press(screen.getAllByRole('button', { name: 'Delete' }).at(-1) ?? screen.root);
  expect(await screen.findByText('File deleted')).toBeOnTheScreen();
  expect(await screen.findByText('Choose a file')).toBeOnTheScreen();
  expect(files.files.has(file.id)).toBe(false);
  expect(app.getPathname()).toBe('/storage');
});
