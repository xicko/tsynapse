import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { SheetProvider, SheetRegister } from 'react-native-actions-sheet';

import { renderThemed } from '../testing/render';
import { confirm, ConfirmSheet } from './confirm-sheet';

const request = { title: 'Delete the job?', message: 'Its runs go too.', confirmLabel: 'Delete' };

async function ask() {
  renderThemed(
    <SheetProvider>
      <SheetRegister sheets={{ 'confirm-sheet': ConfirmSheet }} />
    </SheetProvider>,
  );
  const answers: boolean[] = [];
  act(() => {
    void confirm(request).then((answer) => answers.push(answer));
  });
  expect(await screen.findByText('Its runs go too.')).toBeOnTheScreen();
  return answers;
}

test.each([
  ['Delete', true],
  ['Cancel', false],
])('pressing %s answers %s', async (button, expected) => {
  const answers = await ask();
  fireEvent.press(screen.getByText(button));
  await waitFor(() => expect(answers).toEqual([expected]));
});

test('dismissing the sheet answers false', async () => {
  const answers = await ask();
  fireEvent.press(screen.getByTestId('confirm-sheet-backdrop'));
  await waitFor(() => expect(answers).toEqual([false]));
});
