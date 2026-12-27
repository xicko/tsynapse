import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { AppErrorBoundary } from '@/components/app-error-boundary';
import { hasUnfinishedWork } from '@/desktop/unfinished-work';
import { useHubStore } from '@/hub/hub-store';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderInApp } from '@/testing/render-in-app';

import { loadPage, loadPageOnce } from './load-page';
import { bringNewPage } from './new-page-files';
import { isPageOfHub } from './page-of-hub';

jest.mock('./load-page', () => ({ loadPage: jest.fn(), loadPageOnce: jest.fn() }));
jest.mock('./new-page-files', () => ({ bringNewPage: jest.fn() }));
jest.mock('./page-of-hub', () => ({ isPageOfHub: jest.fn() }));
jest.mock('@/desktop/unfinished-work', () => ({ hasUnfinishedWork: jest.fn() }));

const hub = installFakeHub();
const once = jest.mocked(loadPageOnce);
const bring = jest.mocked(bringNewPage);
const settings = {
  alertsEnabled: true,
  wakeEnabled: true,
} as Parameters<typeof hub.answer<'/settings', 'get'>>[2];

function fail(name: string) {
  const error = Object.assign(new Error('Loading module /_expo/a.js failed.'), { name });
  renderInApp(<AppErrorBoundary error={error} retry={() => Promise.resolve()} />);
}

beforeEach(() => {
  useHubStore.setState({ hubUrl: hub.url });
  jest.mocked(isPageOfHub).mockReturnValue(true);
  jest.mocked(hasUnfinishedWork).mockReturnValue(false);
  once.mockReset().mockReturnValue(true);
  bring.mockReset().mockResolvedValue(true);
  jest.mocked(loadPage).mockClear();
  hub.answer('get', '/settings', settings);
});

test('a page whose script is gone loads itself again when the hub answers', async () => {
  fail('AsyncRequireError');
  await waitFor(() => expect(once).toHaveBeenCalledTimes(1));
  expect(screen.getByText('Loading the page again…')).toBeOnTheScreen();
});

test('it waits until the new files are here', async () => {
  const gate = createGate();
  bring.mockImplementation(() => gate.pass().then(() => true));
  fail('AsyncRequireError');
  await waitFor(() => expect(bring).toHaveBeenCalledTimes(1));
  expect(screen.getByText('Loading the page again…')).toBeOnTheScreen();
  expect(once).not.toHaveBeenCalled();
  gate.open();
  await waitFor(() => expect(once).toHaveBeenCalledTimes(1));
});

test('new files that do not come leave the choice to the reader', async () => {
  bring.mockRejectedValue(new Error('gone'));
  fail('AsyncRequireError');
  expect(await screen.findByText('Load again')).toBeOnTheScreen();
  expect(once).not.toHaveBeenCalled();
});

test('a page that was just loaded again offers it instead of going round', async () => {
  once.mockReturnValue(false);
  fail('AsyncRequireError');
  expect(await screen.findByText('The hub was updated')).toBeOnTheScreen();
  fireEvent.press(screen.getByText('Load again'));
  expect(loadPage).toHaveBeenCalledTimes(1);
});

test('unfinished work keeps the page', async () => {
  jest.mocked(hasUnfinishedWork).mockReturnValue(true);
  fail('AsyncRequireError');
  expect(await screen.findByText('Load again')).toBeOnTheScreen();
  expect(once).not.toHaveBeenCalled();
});

test('a script that is missing because the hub is away does not lose the page', async () => {
  hub.reachable = false;
  fail('AsyncRequireError');
  expect(await screen.findByText('Could not load this screen')).toBeOnTheScreen();
  expect(once).not.toHaveBeenCalled();
  hub.reachable = true;
  fireEvent.press(screen.getByText('Retry'));
  await waitFor(() => expect(once).toHaveBeenCalledTimes(1));
});

test('any other failure says what went wrong', () => {
  fail('TypeError');
  expect(screen.getByText('The app stopped working')).toBeOnTheScreen();
  expect(screen.queryByText(/^Loading module/)).toBeNull();
  fireEvent.press(screen.getByText('Details'));
  expect(screen.getByText(/^Loading module/)).toBeOnTheScreen();
  expect(once).not.toHaveBeenCalled();
});

test('a script of an app that is not from the hub is a failure like any other', () => {
  jest.mocked(isPageOfHub).mockReturnValue(false);
  fail('AsyncRequireError');
  expect(screen.getByText('The app stopped working')).toBeOnTheScreen();
});
