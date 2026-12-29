import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Linking } from 'react-native';

import { decodeBase64 } from '@/features/terminals/connection/bytes';
import { installFakeHub, problem } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

import { contentOf } from '../testing/content';
import { resetFileSystem } from '../testing/engine-harness';
import { FakeFiles } from '../testing/fake-files';
import { reader } from '../testing/fake-reader';

jest.mock('../on-device/native-digest', () => jest.requireActual<object>('../testing/fake-digest'));

const hub = installFakeHub();
const content = contentOf(1_000);
let files: FakeFiles;

const press = async (name: string | RegExp) =>
  fireEvent.press(await screen.findByRole('button', { name }));
const pages = () => screen.findByLabelText('Pages of paper.pdf');

async function open() {
  const { id } = files.store('paper.pdf', content, { viewType: 'application/pdf' });
  const app = await openApp(hub, '/storage');
  await press(/^paper\.pdf, /);
  await press('Open');
  await waitFor(() => expect(app.getPathname()).toBe(`/storage/pages/${id}`));
  const drawn = await pages();
  await waitFor(() => expect(drawn).toBeVisible());
  expect(screen.getByText('Opening the PDF…')).toBeOnTheScreen();
}

async function read(begin: number, end: number) {
  const arrived = jest.fn<undefined, [string]>();
  act(() => void reader().readPart(begin, end).then(arrived));
  await waitFor(() => expect(arrived).toHaveBeenCalled());
  return decodeBase64(arrived.mock.calls[0]?.[0] ?? '');
}

beforeEach(() => {
  resetFileSystem();
  files = new FakeFiles(hub);
  hub.answer('get', '/devices', { items: [] });
});

afterEach(() => jest.useRealTimers());

test('the reader gets only the parts of the PDF that it asks for', async () => {
  await open();
  expect(reader().sizeBytes).toBe(1_000);
  expect(await read(200, 300)).toEqual(content.slice(200, 300));
  expect(files.ranges).toEqual(['bytes=200-299']);
  act(() => reader().onPage(2, 12));
  expect(screen.getByText('2 of 12')).toBeOnTheScreen();
  await press('Details, download and share');
  expect(await screen.findByTestId('file-sheet')).toBeOnTheScreen();
});

test('a part that does not arrive is asked for again', async () => {
  await open();
  let failures = 1;
  files.beforeRead = () => (failures-- > 0 ? problem(503, { detail: 'later' }) : undefined);
  expect(await read(0, 10)).toEqual(content.slice(0, 10));
});

test('a PDF with a password says so and offers no other try, which would end the same', async () => {
  await open();
  act(() => reader().onProblem('locked'));
  expect(screen.getByText(/^It asks for a password/)).toBeOnTheScreen();
  expect(screen.queryByLabelText('Pages of paper.pdf')).toBeNull();
  expect(screen.queryByRole('button', { name: 'Retry' })).toBeNull();
});

test('a PDF that cannot be read says why and can be tried again', async () => {
  await open();
  act(() => reader().onProblem('broken'));
  expect(screen.getByText(/^It is damaged/)).toBeOnTheScreen();
  await press('Retry');
  expect(await pages()).toBeOnTheScreen();
  act(() => reader().onProblem('unreachable'));
  expect(screen.getByText('The hub did not answer.')).toBeOnTheScreen();
});

test('a PDF that never appears is given up, but not while a part is on its way', async () => {
  jest.useFakeTimers();
  await open();
  const wait = (time: number) => act(() => jest.advanceTimersByTimeAsync(time));
  let answer = () => {};
  const late = new Promise<undefined>((resolve) => (answer = () => resolve(undefined)));
  files.beforeRead = () => late;
  await wait(15_000);
  act(() => void reader().readPart(0, 10));
  await wait(25_000);
  expect(await pages()).toBeOnTheScreen();
  answer();
  await wait(19_000);
  expect(await pages()).toBeOnTheScreen();
  await wait(25_000);
  expect(screen.getByText(/^It did not open in time/)).toBeOnTheScreen();
  await press('Retry');
  act(() => reader().onPage(1, 40));
  await wait(60_000);
  expect(await pages()).toBeOnTheScreen();
});

test('a link of the PDF opens only after a question that names its address', async () => {
  const openURL = jest.spyOn(Linking, 'openURL').mockResolvedValue(undefined);
  await open();
  act(() => reader().onLink('javascript:alert(1)'));
  act(() => reader().onLink('https://example.com/terms'));
  expect(await screen.findByText(/It opens example\.com/)).toBeOnTheScreen();
  expect(openURL).not.toHaveBeenCalled();
  await press('Open');
  await waitFor(() => expect(openURL).toHaveBeenCalledWith('https://example.com/terms'));
  expect(openURL).toHaveBeenCalledTimes(1);
});
