import { act, fireEvent, screen, within } from '@testing-library/react-native';
import { useState } from 'react';
import { useReanimatedKeyboardAnimation } from 'react-native-keyboard-controller';
import { makeMutable } from 'react-native-reanimated';
import { Button, View } from 'tamagui';

import { inTheme, renderThemed } from '../testing/render';
import { showToast, timeToAct } from './current-toast';
import { ToastHost } from './toast';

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
  act(() => showToast({ title: 'Not saved', message: 'The hub is busy', tone: 'error' }));
  expect(screen.getByText('Not saved')).toBeOnTheScreen();
  expect(screen.getByText('The hub is busy')).toBeOnTheScreen();
});

test('a toast shows above an open sheet and stays when the sheet closes', () => {
  renderThemed(<PageWithSheet />);
  act(() => showToast({ title: 'Not saved', message: 'The hub is busy' }));
  expect(within(screen.getByTestId('sheet')).getByText('Not saved')).toBeOnTheScreen();
  closeSheet();
  expect(screen.getByText('Not saved')).toBeOnTheScreen();
  expect(screen.getByText('The hub is busy')).toBeOnTheScreen();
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
  expect(screen.getByTestId('toast-place')).toHaveStyle({ transform: [{ translateY }] });
});

test('a toast that was dismissed before the sheet closed does not come back', () => {
  renderThemed(<PageWithSheet />);
  act(() => showToast({ title: 'Not saved' }));
  fireEvent.press(screen.getByText('Not saved'));
  closeSheet();
  expect(screen.queryByText('Not saved')).toBeNull();
});

test('the next toast shows above the sheet also after one on the page is gone', () => {
  jest.useFakeTimers();
  const { rerender } = renderThemed(<ToastHost />);
  act(() => showToast({ title: 'Saved' }));
  rerender(inTheme(<PageWithSheet />));
  act(() => jest.advanceTimersByTime(3_000));
  expect(screen.queryByText('Saved')).toBeNull();
  act(() => showToast({ title: 'Not saved', tone: 'error' }));
  expect(within(screen.getByTestId('sheet')).getByText('Not saved')).toBeOnTheScreen();
  expect(screen.getAllByText('Not saved')).toHaveLength(1);
  jest.useRealTimers();
});

test('a newer toast takes the place of the one before and has its own time', () => {
  jest.useFakeTimers();
  renderThemed(<ToastHost />);
  act(() => showToast({ title: 'First' }));
  act(() => jest.advanceTimersByTime(2_000));
  act(() => showToast({ title: 'Second' }));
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
  act(() => showToast({ title: 'Deleted', action: { label: 'Undo', onPress: undo } }));
  act(() => jest.advanceTimersByTime(timeToAct - 1));
  fireEvent.press(screen.getByRole('button', { name: 'Undo' }));
  expect(undo).toHaveBeenCalledTimes(1);
  expect(screen.queryByText('Deleted')).toBeNull();
  jest.useRealTimers();
});

test('a toast does not outlive the last place that could show it', () => {
  const { unmount } = renderThemed(<ToastHost />);
  act(() => showToast({ title: 'Saved' }));
  unmount();
  renderThemed(<ToastHost />);
  expect(screen.queryByText('Saved')).toBeNull();
});
