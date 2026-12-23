import { fireEvent, screen } from '@testing-library/react-native';

export function openTab(title: string) {
  fireEvent.press(screen.getByRole('tab', { name: new RegExp(`^${title}`) }));
}
