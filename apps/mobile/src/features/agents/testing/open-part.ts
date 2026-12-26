import { fireEvent, screen, within } from '@testing-library/react-native';

type Part = 'Agents' | 'Load' | 'Limits' | 'Archive';

export const partTab = (name: Part) =>
  within(screen.getByLabelText('Parts of agents')).getByRole('tab', { name });

export async function openPart(name: Part): Promise<void> {
  await screen.findByLabelText('Parts of agents');
  fireEvent.press(partTab(name));
}
