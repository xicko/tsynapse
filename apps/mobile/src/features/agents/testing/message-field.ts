import { fireEvent, screen } from '@testing-library/react-native';

export async function openGlance(name: RegExp): Promise<void> {
  fireEvent.press(await screen.findByRole('button', { name, expanded: false }));
}

export const whenButton = () =>
  screen.findByRole('button', { name: 'When the agent gets the message' });

export async function sendWhen(way: string): Promise<void> {
  fireEvent.press(await whenButton());
  fireEvent.press(await screen.findByRole('button', { name: way }));
}

export const sendLater = () => sendWhen('Later…');
