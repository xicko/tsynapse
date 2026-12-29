import { fireEvent, screen } from '@testing-library/react-native';

export async function openTab(name: 'Files' | 'Arrived' | 'Downloads' | 'Sent'): Promise<void> {
  fireEvent.press(await screen.findByRole('tab', { name: new RegExp(`^${name}`) }));
}
