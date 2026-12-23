import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub, problem } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { resetFileSystem } from '../testing/engine-harness';
import { FakeFiles } from '../testing/fake-files';

jest.mock('../on-device/native-digest', () => jest.requireActual<object>('../testing/fake-digest'));

const hub = installFakeHub();
let files: FakeFiles;

beforeEach(() => {
  resetFileSystem();
  files = new FakeFiles(hub);
  hub.answer('get', '/devices', { items: [] });
  resizeWindow(1280);
});

afterEach(restoreWindow);

const bytes = (text: string) => new TextEncoder().encode(text);
const button = (name: string | RegExp) => screen.findByRole('button', { name });

async function open(name: string, content: string, viewType?: string) {
  files.store(name, bytes(content), viewType ? { viewType } : {});
  await openApp(hub, '/storage');
  fireEvent.press(await button(new RegExp(`^${name}, `)));
}

test('a text is shown from its beginning, and whole when asked for', async () => {
  const lines = Array.from({ length: 80 }, (_, line) => `line ${line}`);
  await open('notes.log', lines.join('\n'), 'text/plain; charset=utf-8');
  expect(await screen.findByText(/^line 0 line 1 /)).toBeOnTheScreen();
  expect(screen.queryByText(/line 79$/)).toBeNull();
  fireEvent.press(await button('Show more'));
  expect(screen.getByText(/line 79$/)).toBeOnTheScreen();
  expect(files.ranges).toEqual(['bytes=0-63999']);
});

test('a text that cannot be read can be asked for again', async () => {
  files.beforeRead = () => problem(404, { detail: 'there is no such file' });
  await open('notes.txt', 'hello', 'text/plain; charset=utf-8');
  expect(await screen.findByText(/^This text could not be shown here/)).toBeOnTheScreen();
  files.beforeRead = () => undefined;
  fireEvent.press(await button('Try again'));
  expect(await screen.findByText('hello')).toBeOnTheScreen();
});

test('a picture opens large and closes again', async () => {
  await open('photo.jpg', 'a photo', 'image/jpeg');
  fireEvent.press(await button('Show photo.jpg large'));
  fireEvent.press(await button('Close'));
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: 'Close' })).not.toBeOnTheScreen(),
  );
});

test('a file without a view has only its facts', async () => {
  await open('backup.zip', 'PK');
  expect(await button('Download')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^(Play|Open|Show )/ })).toBeNull();
});
