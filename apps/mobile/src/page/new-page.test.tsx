import { Button } from '@tsynapse/ui';
import { useMutation } from '@tanstack/react-query';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { hasUnfinishedWork } from '@/desktop/unfinished-work';
import { installFakeHub } from '@/testing/fake-hub';
import { lastSocket } from '@/testing/fake-socket';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { loadPage } from './load-page';
import { NewPageLine } from './new-page-line';
import { useNewPageStore } from './new-page-store';
import { NewPageWatch } from './new-page-watch';
import { isPageOfHub } from './page-of-hub';

jest.mock('./load-page', () => ({ loadPage: jest.fn() }));
jest.mock('./page-of-hub', () => ({ isPageOfHub: jest.fn() }));
jest.mock('@/desktop/unfinished-work', () => ({ hasUnfinishedWork: jest.fn() }));

const hub = installFakeHub();
const load = jest.mocked(loadPage);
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
const offer = () => screen.queryByRole('button', { name: 'Load again' });

beforeEach(() => {
  gate = createGate();
  jest.mocked(isPageOfHub).mockReturnValue(true);
  unfinished.mockReturnValue(false);
  load.mockClear();
  useNewPageStore.setState(useNewPageStore.getInitialState(), true);
});

test('an open page loads itself again after the hub was updated', () => {
  open();
  hear('1.0.0');
  hear('1.0.0');
  hear();
  expect(load).not.toHaveBeenCalled();
  hear('1.1.0');
  expect(load).toHaveBeenCalledTimes(1);
});

test('a page with unfinished work only offers it', () => {
  unfinished.mockReturnValue(true);
  open();
  hear('1.0.0');
  expect(offer()).toBeNull();
  hear('1.1.0');
  expect(load).not.toHaveBeenCalled();
  expect(screen.getByText(/The hub was updated/)).toBeOnTheScreen();
  fireEvent.press(screen.getByText('Load again'));
  expect(load).toHaveBeenCalledTimes(1);
});

test('a change that is on its way to the hub is not cut off', async () => {
  open();
  hear('1.0.0');
  fireEvent.press(screen.getByText('Send: idle'));
  expect(await screen.findByText('Send: pending')).toBeOnTheScreen();
  hear('1.1.0');
  expect(load).not.toHaveBeenCalled();
  expect(screen.getByText('Load again')).toBeOnTheScreen();
  gate.open();
  await waitFor(() => expect(screen.getByText('Send: success')).toBeOnTheScreen());
});

test('the offer goes away when the hub goes back to the version of the page', () => {
  unfinished.mockReturnValue(true);
  open();
  hear('1.0.0');
  hear('1.1.0');
  hear('1.0.0');
  expect(useNewPageStore.getState().isOld).toBe(false);
});

test('an app that does not come from the hub stays as it is', () => {
  jest.mocked(isPageOfHub).mockReturnValue(false);
  open();
  hear('1.0.0');
  hear('1.1.0');
  expect(load).not.toHaveBeenCalled();
  expect(useNewPageStore.getState().isOld).toBe(false);
});
