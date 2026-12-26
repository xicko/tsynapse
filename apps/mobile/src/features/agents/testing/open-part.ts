import { fireEvent, screen, within } from '@testing-library/react-native';

type Part = 'Agents' | 'Load' | 'Limits' | 'Archive';

export async function openPart(name: Part): Promise<void> {
  const parts = await screen.findByLabelText('Parts of agents');
  fireEvent.press(within(parts).getByRole('tab', { name }));
}
