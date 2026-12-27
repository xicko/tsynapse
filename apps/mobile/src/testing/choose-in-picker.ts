import { fireEvent, screen } from '@testing-library/react-native';

export const fieldOf = (label: string) =>
  screen.getByRole('button', { name: new RegExp(`^${label}, `) });

export async function chooseInPicker(label: string, typed: string): Promise<void> {
  fireEvent.press(fieldOf(label));
  fireEvent.changeText(await screen.findByLabelText(`Write ${label.toLowerCase()}`), typed);
  fireEvent.press(screen.getByRole('button', { name: 'Done' }));
  await screen.findByRole('button', { name: new RegExp(`^${label}, `), busy: false });
}
