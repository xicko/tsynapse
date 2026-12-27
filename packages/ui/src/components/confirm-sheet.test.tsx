import { Copy } from '@tamagui/lucide-icons';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { renderThemed } from '../testing/render';
import { WithSheets } from '../testing/sheets';
import { confirm } from './confirm-sheet';

const request = {
  title: 'Delete the job?',
  message: 'Its runs go too.',
  confirmLabel: 'Delete',
  icon: 'delete',
  because: 'lost',
} as const;

async function ask(asked: Parameters<typeof confirm>[0] = request) {
  renderThemed(<WithSheets />);
  const answers: boolean[] = [];
  act(() => {
    void confirm({ ...asked }).then((answer) => answers.push(answer));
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

test('another way out is an icon with a name and room for a finger, and it answers false', async () => {
  const onPress = jest.fn();
  const instead = { label: 'Copy the link', icon: Copy, onPress };
  const answers = await ask({ ...request, instead });
  const button = screen.getByRole('button', { name: 'Copy the link' });
  expect(screen.queryByText('Copy the link')).toBeNull();
  expect(button).toHaveStyle({ width: 44, height: 44 });
  fireEvent.press(button);
  await waitFor(() => expect(answers).toEqual([false]));
  expect(onPress).toHaveBeenCalledTimes(1);
});

test('pulling the sheet away answers false', async () => {
  const answers = await ask();
  fireEvent(screen.getByTestId('confirm-sheet'), 'didDismiss');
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
