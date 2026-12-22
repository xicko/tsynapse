import { act, fireEvent, screen, within } from '@testing-library/react-native';
import { useState } from 'react';
import { Button, View } from 'tamagui';

import { renderThemed } from '../testing/render';
import { SheetToastHost, showToast, ToastHost } from './toast';

function PageWithSheet() {
  const [open, setOpen] = useState(true);
  return (
    <>
      <ToastHost />
      {open ? (
        <View testID="sheet">
          <Button onPress={() => setOpen(false)}>Close</Button>
          <SheetToastHost />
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

test('a toast that was dismissed before the sheet closed does not come back', () => {
  renderThemed(<PageWithSheet />);
  act(() => showToast({ title: 'Not saved' }));
  fireEvent.press(screen.getByText('Not saved'));
  closeSheet();
  expect(screen.queryByText('Not saved')).toBeNull();
});
