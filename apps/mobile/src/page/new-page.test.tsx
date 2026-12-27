import { Button } from '@tsynapse/ui';
import { useMutation } from '@tanstack/react-query';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { hasUnfinishedWork } from '@/desktop/unfinished-work';
import { ownRelease } from '@/releases/own-release';
import { installFakeHub } from '@/testing/fake-hub';
import { lastSocket } from '@/testing/fake-socket';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { loadPage } from './load-page';
import { bringNewPage } from './new-page-files';
import { NewPageLine } from './new-page-line';
import { useNewPageStore } from './new-page-store';
import { NewPageWatch } from './new-page-watch';
import { isPageOfHub } from './page-of-hub';

jest.mock('./load-page', () => ({ loadPage: jest.fn() }));
jest.mock('./new-page-files', () => ({ bringNewPage: jest.fn() }));
jest.mock('./page-of-hub', () => ({ isPageOfHub: jest.fn() }));
jest.mock('@/desktop/unfinished-work', () => ({ hasUnfinishedWork: jest.fn() }));
jest.mock('@/releases/own-release', () => ({ ownRelease: jest.fn() }));

const hub = installFakeHub();
const load = jest.mocked(loadPage);
const bring = jest.mocked(bringNewPage);
const unfinished = jest.mocked(hasUnfinishedWork);
let gate = createGate();

function Sender() {
  const { mutate, status } = useMutation({ mutationFn: () => gate.pass() });
  return <Button onPress={() => mutate()}>{`Send: ${status}`}</Button>;
}

function open() {
  renderWithHub(
    hub,
    <>
      <Sender />
      <NewPageWatch />
      <NewPageLine />
    </>,
  );
}

const hear = (release?: string) =>
  act(() => lastSocket().receiveEvent('ready', release === undefined ? undefined : { release }));
async function connectAgain(release: string) {
  await act(async () => {
    lastSocket().drop();
    await jest.advanceTimersByTimeAsync(5_000);
  });
  hear(release);
  await act(() => jest.advanceTimersByTimeAsync(5_000));
}
const offer = () => screen.queryByRole('button', { name: 'Load again' });

beforeEach(() => {
  gate = createGate();
  jest.mocked(isPageOfHub).mockReturnValue(true);
  unfinished.mockReturnValue(false);
  load.mockClear();
  bring.mockReset().mockResolvedValue(true);
  jest.mocked(ownRelease).mockReturnValue(undefined);
  useNewPageStore.setState(useNewPageStore.getInitialState(), true);
});

afterEach(() => jest.useRealTimers());

test('an open page loads itself again after the hub was updated', async () => {
  open();
  hear('1.0.0');
  hear('1.0.0');
  hear();
  expect(bring).not.toHaveBeenCalled();
  hear('1.1.0');
  await waitFor(() => expect(load).toHaveBeenCalledTimes(1));
});

test('the old page stays until the new files are here', async () => {
  const files = createGate();
  bring.mockImplementation(() => files.pass().then(() => true));
  open();
  hear('1.0.0');
  hear('1.1.0');
  await waitFor(() => expect(bring).toHaveBeenCalledTimes(1));
  expect(load).not.toHaveBeenCalled();
  expect(offer()).toBeNull();
  files.open();
  await waitFor(() => expect(load).toHaveBeenCalledTimes(1));
});

test('a page with unfinished work only offers it', async () => {
  unfinished.mockReturnValue(true);
  open();
  hear('1.0.0');
  expect(offer()).toBeNull();
  hear('1.1.0');
  expect(await screen.findByText(/The hub was updated/)).toBeOnTheScreen();
  expect(load).not.toHaveBeenCalled();
  fireEvent.press(screen.getByText('Load again'));
  expect(load).toHaveBeenCalledTimes(1);
});

test('a page that waited loads itself with the next connection when the work is done', async () => {
  jest.useFakeTimers();
  unfinished.mockReturnValue(true);
  open();
  hear('1.0.0');
  hear('1.1.0');
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  expect(offer()).toBeOnTheScreen();
  unfinished.mockReturnValue(false);
  await connectAgain('1.1.0');
  expect(load).toHaveBeenCalledTimes(1);
});

test('files that do not come never take the old page away', async () => {
  jest.useFakeTimers();
  bring.mockRejectedValue(new Error('gone'));
  open();
  hear('1.0.0');
  hear('1.1.0');
  await act(() => jest.advanceTimersByTimeAsync(5_000));
  expect(offer()).toBeOnTheScreen();
  expect(load).not.toHaveBeenCalled();
  bring.mockResolvedValue(true);
  await connectAgain('1.1.0');
  expect(load).toHaveBeenCalledTimes(1);
});

test('a page out of the memory of the browser knows that it is old', async () => {
  jest.mocked(ownRelease).mockReturnValue('1.0.0');
  open();
  hear('1.1.0');
  await waitFor(() => expect(load).toHaveBeenCalledTimes(1));
});

test('a hub that sends the same page again does not make it go round', async () => {
  bring.mockResolvedValue(false);
  jest.mocked(ownRelease).mockReturnValue('1.0.0');
  open();
  hear('1.1.0');
  await waitFor(() => expect(bring).toHaveBeenCalledTimes(1));
  expect(load).not.toHaveBeenCalled();
  expect(offer()).toBeNull();
});

test('a change that is on its way to the hub is not cut off', async () => {
  open();
  hear('1.0.0');
  fireEvent.press(screen.getByText('Send: idle'));
  expect(await screen.findByText('Send: pending')).toBeOnTheScreen();
  hear('1.1.0');
  expect(await screen.findByText('Load again')).toBeOnTheScreen();
  expect(load).not.toHaveBeenCalled();
  gate.open();
  await waitFor(() => expect(screen.getByText('Send: success')).toBeOnTheScreen());
});

test('the offer goes away when the hub goes back to the version of the page', async () => {
  unfinished.mockReturnValue(true);
  open();
  hear('1.0.0');
  hear('1.1.0');
  expect(await screen.findByText('Load again')).toBeOnTheScreen();
  hear('1.0.0');
  expect(useNewPageStore.getState().isOffered).toBe(false);
});

test('an app that does not come from the hub stays as it is', () => {
  jest.mocked(isPageOfHub).mockReturnValue(false);
  open();
  hear('1.0.0');
  hear('1.1.0');
  expect(bring).not.toHaveBeenCalled();
  expect(load).not.toHaveBeenCalled();
});
