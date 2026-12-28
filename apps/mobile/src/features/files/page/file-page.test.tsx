import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { setStringAsync } from 'expo-clipboard';

import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { resetFileSystem } from '../testing/engine-harness';
import { FakeFiles } from '../testing/fake-files';

jest.mock('../on-device/native-digest', () => jest.requireActual<object>('../testing/fake-digest'));
jest.mock('expo-clipboard', () => ({ setStringAsync: jest.fn(() => Promise.resolve(true)) }));

const hub = installFakeHub();
let files: FakeFiles;

const button = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await button(name));
const view = () => screen.findByTestId('web view');
const offer = async (text: string) => {
  const nativeEvent = { data: JSON.stringify({ page: 'reply', text }) };
  const page = await view();
  act(() => fireEvent(page, 'message', { nativeEvent }));
};

function storePage(isPage = true) {
  const content = new TextEncoder().encode('<!doctype html><p>Plan</p>');
  return files.store('plan.html', content, { viewType: 'text/plain; charset=utf-8', isPage });
}

beforeEach(() => {
  resetFileSystem();
  files = new FakeFiles(hub);
  hub.answer('get', '/devices', { items: [] });
});

afterEach(restoreWindow);

test('on a phone a page fills the screen, and its text is only copied', async () => {
  const { id } = storePage();
  const app = await openApp(hub, '/storage');
  await press(/^plan\.html, /);
  await press('Open the page');
  await waitFor(() => expect(app.getPathname()).toBe(`/storage/pages/${id}`));
  expect((await view()).props['source']).toEqual({
    uri: `${hub.url}/api/v1/files/${id}/page/view?replies=true`,
  });
  await offer('A: yes');
  expect(setStringAsync).not.toHaveBeenCalled();
  await press('Copy it');
  await waitFor(() => expect(setStringAsync).toHaveBeenCalledWith('A: yes'));
  await press('Details, download and share');
  expect(await screen.findByTestId('file-sheet')).toBeOnTheScreen();
});

test('in a wide window the page stands beside the file', async () => {
  resizeWindow(1440);
  const { id } = storePage();
  const app = await openApp(hub, '/storage');
  await press(/^plan\.html, /);
  await press('Open the page');
  expect(await view()).toBeOnTheScreen();
  expect(app.getPathnameWithParams()).toBe(`/storage?show=${id}&page=${id}`);
  expect(screen.getByText('SHA-256')).toBeOnTheScreen();
  await press('Close the page');
  await waitFor(() => expect(app.getPathnameWithParams()).toBe(`/storage?show=${id}`));
});

test('a file that the hub does not call a page stays a text', async () => {
  storePage(false);
  await openApp(hub, '/storage');
  await press(/^plan\.html, /);
  expect(await button('Download')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Open the page' })).toBeNull();
});

test('a page that was opened by its address leads back to Files', async () => {
  const { id } = storePage();
  const app = await openApp(hub, `/storage/pages/${id}`);
  expect(await view()).toBeOnTheScreen();
  await press('Back');
  await waitFor(() => expect(app.getPathname()).toBe('/storage'));
});

test('the page of a deleted file says that it is gone and offers no other try', async () => {
  const { id } = storePage();
  files.files.delete(id);
  await openApp(hub, `/storage/pages/${id}`);
  expect(await screen.findByText('This file no longer exists')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Try again' })).toBeNull();
});
