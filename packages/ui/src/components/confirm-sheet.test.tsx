import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { renderThemed } from '../testing/render';
import { WithSheets } from '../testing/sheets';
import { confirm } from './confirm-sheet';

const request = { title: 'Delete the job?', message: 'Its runs go too.', confirmLabel: 'Delete' };

async function ask() {
  renderThemed(<WithSheets />);
  const answers: boolean[] = [];
  act(() => {
    void confirm({ ...request }).then((answer) => answers.push(answer));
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

test('a question that went away with its screen does not get the answer to the next one', async () => {
  const lost = await ask();
  screen.unmount();
  const answers = await ask();
  fireEvent.press(screen.getByText('Delete'));
  await waitFor(() => expect(answers).toEqual([true]));
  expect(lost).not.toContain(true);
});
