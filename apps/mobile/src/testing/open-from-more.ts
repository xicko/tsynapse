import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

export async function openFromMore(title: string) {
  fireEvent.press(screen.getByRole('button', { name: /^More/ }));
  const sheet = within(await screen.findByTestId('more-sheet'));
  fireEvent.press(sheet.getByRole('button', { name: new RegExp(`^${title}`) }));
  await waitFor(() => expect(screen.queryByTestId('more-sheet')).not.toBeOnTheScreen());
}
