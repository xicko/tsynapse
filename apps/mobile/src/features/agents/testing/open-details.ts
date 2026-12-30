import { fireEvent, screen } from '@testing-library/react-native';

export async function openDetails(): Promise<void> {
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
}
