import { fireEvent, screen } from '@testing-library/react-native';

export async function openTab(name: 'Files' | 'Arrived' | 'Sent'): Promise<void> {
  fireEvent.press(await screen.findByRole('tab', { name: new RegExp(`^${name}`) }));
}
