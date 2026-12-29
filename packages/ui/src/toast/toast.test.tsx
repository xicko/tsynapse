import { act, fireEvent, screen, within } from '@testing-library/react-native';
import { useState } from 'react';
import { AccessibilityInfo } from 'react-native';
import { useReanimatedKeyboardAnimation } from 'react-native-keyboard-controller';
import { makeMutable } from 'react-native-reanimated';
import { Button, View } from 'tamagui';

import { inTheme, renderThemed } from '../testing/render';
import { showToast, timeToAct, type ToastRequest } from './current-toast';
import { ToastHost } from './toast';

function show(request: ToastRequest): void {
  act(() => {
    showToast(request);
  });
}

function PageWithSheet() {
  const [open, setOpen] = useState(true);
  return (
    <>
      <ToastHost />
      {open ? (
        <View testID="sheet">
          <Button onPress={() => setOpen(false)}>Close</Button>
          <ToastHost />
        </View>
      ) : null}
    </>
  );
}

function closeSheet() {
  fireEvent.press(screen.getByRole('button', { name: 'Close' }));
  expect(screen.queryByTestId('sheet')).toBeNull();
}

test('a toast shows its title and message', () => {
  renderThemed(<ToastHost />);
  show({ title: 'Not saved', message: 'The hub is busy', tone: 'error' });
  expect(screen.getByText('Not saved')).toBeOnTheScreen();
  expect(screen.getByText('The hub is busy')).toBeOnTheScreen();
});

test('a toast shows above an open sheet and stays when the sheet closes', () => {
  renderThemed(<PageWithSheet />);
  show({ title: 'Not saved', message: 'The hub is busy' });
  expect(within(screen.getByTestId('sheet')).getByText('Not saved')).toBeOnTheScreen();
  closeSheet();
  expect(screen.getByText('Not saved')).toBeOnTheScreen();
  expect(screen.getByText('The hub is busy')).toBeOnTheScreen();
});

test('a toast over a sheet stands at the top and stays there when the sheet is gone', () => {
  const { rerender } = renderThemed(<ToastHost coversButtons />);
  show({ title: 'Not saved' });
  rerender(inTheme(<ToastHost />));
  expect(within(screen.getByTestId('toast-place-top')).getByText('Not saved')).toBeOnTheScreen();
  show({ title: 'Saved' });
  expect(within(screen.getByTestId('toast-place-bottom')).getByText('Saved')).toBeOnTheScreen();
});

test.each([
  [0, 0],
  [100, 0],
  [300, -182],
])('with a keyboard of %d the place of a toast moves by %d', (keyboard, translateY) => {
  const height = makeMutable(-keyboard);
  const progress = makeMutable(1);
  jest.mocked(useReanimatedKeyboardAnimation).mockReturnValueOnce({ height, progress });
  renderThemed(<ToastHost />);
  expect(screen.getByTestId('toast-place-bottom')).toHaveStyle({ transform: [{ translateY }] });
});

test('a toast that was dismissed before the sheet closed does not come back', () => {
  renderThemed(<PageWithSheet />);
  show({ title: 'Not saved' });
  fireEvent.press(screen.getByText('Not saved'));
  closeSheet();
  expect(screen.queryByText('Not saved')).toBeNull();
});

test('the next toast shows above the sheet also after one on the page is gone', () => {
  jest.useFakeTimers();
  const { rerender } = renderThemed(<ToastHost />);
  show({ title: 'Saved' });
  rerender(inTheme(<PageWithSheet />));
  act(() => jest.advanceTimersByTime(3_000));
  expect(screen.queryByText('Saved')).toBeNull();
  show({ title: 'Not saved', tone: 'error' });
  expect(within(screen.getByTestId('sheet')).getByText('Not saved')).toBeOnTheScreen();
  expect(screen.getAllByText('Not saved')).toHaveLength(1);
  jest.useRealTimers();
});

test('a newer toast takes the place of the one before and has its own time', () => {
  jest.useFakeTimers();
  renderThemed(<ToastHost />);
  show({ title: 'First' });
  act(() => jest.advanceTimersByTime(2_000));
  show({ title: 'Second' });
  expect(screen.queryByText('First')).toBeNull();
  act(() => jest.advanceTimersByTime(2_000));
  expect(screen.getByText('Second')).toBeOnTheScreen();
  act(() => jest.advanceTimersByTime(1_000));
  expect(screen.queryByText('Second')).toBeNull();
  jest.useRealTimers();
});

test('an action runs once, closes the toast and leaves time to press it', () => {
  jest.useFakeTimers();
  const undo = jest.fn();
  renderThemed(<ToastHost />);
  show({ title: 'Deleted', action: { label: 'Undo', onPress: undo } });
  act(() => jest.advanceTimersByTime(timeToAct - 1));
  fireEvent.press(screen.getByRole('button', { name: 'Undo' }));
  expect(undo).toHaveBeenCalledTimes(1);
  expect(screen.queryByText('Deleted')).toBeNull();
  jest.useRealTimers();
});

test('what an action missed is told once, also when another toast takes the place', () => {
  jest.useFakeTimers();
  const missed: string[] = [];
  const deleted = (title: string) => {
    const onMissed = () => void missed.push(title);
    show({ title, action: { label: 'Undo', onPress: jest.fn(), onMissed } });
  };
  const { unmount } = renderThemed(<ToastHost />);
  deleted('In time');
  fireEvent.press(screen.getByRole('button', { name: 'Undo' }));
  deleted('Too late');
  act(() => jest.advanceTimersByTime(timeToAct));
  deleted('Replaced');
  deleted('Closed');
  fireEvent.press(screen.getByText('Closed'));
  deleted('Left');
  unmount();
  act(() => jest.advanceTimersByTime(2 * timeToAct));
  expect(missed).toEqual(['Too late', 'Replaced', 'Closed', 'Left']);
  jest.useRealTimers();
});

test('a toast stays as long as the phone gives its owner to act', async () => {
  jest.useFakeTimers();
  const recommended = jest.spyOn(AccessibilityInfo, 'getRecommendedTimeoutMillis');
  recommended.mockResolvedValueOnce(30_000);
  const { unmount } = renderThemed(<ToastHost />);
  await act(async () => {});
  show({ title: 'Deleted', action: { label: 'Undo', onPress: jest.fn() } });
  act(() => jest.advanceTimersByTime(29_000));
  expect(screen.getByText('Deleted')).toBeOnTheScreen();
  act(() => jest.advanceTimersByTime(1_000));
  expect(screen.queryByText('Deleted')).toBeNull();
  unmount();
  recommended.mockResolvedValueOnce(0);
  renderThemed(<ToastHost />);
  await act(async () => {});
  jest.useRealTimers();
});

test('a toast that stays comes back after another one, until its owner takes it away', () => {
  jest.useFakeTimers();
  const cancel = jest.fn();
  const { unmount } = renderThemed(<ToastHost />);
  let takeAway = () => {};
  act(() => {
    takeAway = showToast({
      title: 'Waits',
      stays: true,
      action: { label: 'Cancel', onPress: cancel },
    });
  });
  act(() => jest.advanceTimersByTime(10 * timeToAct));
  fireEvent.press(screen.getByText('Waits'));
  expect(screen.getByText('Waits')).toBeOnTheScreen();
  show({ title: 'Saved' });
  expect(screen.queryByText('Waits')).toBeNull();
  act(() => jest.advanceTimersByTime(timeToAct));
  expect(screen.getByText('Waits')).toBeOnTheScreen();
  show({ title: 'Saved' });
  act(takeAway);
  act(() => jest.advanceTimersByTime(timeToAct));
  expect(screen.queryByText('Waits')).toBeNull();
  act(
    () =>
      void showToast({ title: 'Again', stays: true, action: { label: 'Cancel', onPress: cancel } }),
  );
  fireEvent.press(screen.getByRole('button', { name: 'Cancel' }));
  expect(screen.queryByText('Again')).toBeNull();
  expect(cancel).toHaveBeenCalledTimes(1);
  unmount();
  jest.useRealTimers();
});

test('a toast does not outlive the last place that could show it', () => {
  const { unmount } = renderThemed(<ToastHost />);
  show({ title: 'Saved' });
  unmount();
  renderThemed(<ToastHost />);
  expect(screen.queryByText('Saved')).toBeNull();
});
