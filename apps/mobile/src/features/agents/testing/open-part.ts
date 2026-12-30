import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { sheetToClose } from '@/testing/sheet-to-close';

type Part = 'Agents' | 'Load' | 'Limits' | 'Archive' | 'Artifacts';

const partsButton = { name: /, other parts of agents$/ };

export async function openPart(name: Part): Promise<void> {
  fireEvent.press(await screen.findByRole('button', partsButton));
  fireEvent.press(await screen.findByRole('button', { name: new RegExp(`^${name}`) }));
  await isPartOpen(name);
  await sheetToClose('Parts of agents');
}

export const isPartOpen = (name: Part) =>
  waitFor(() =>
    expect(screen.getByRole('button', partsButton)).toHaveAccessibleName(
      `${name}, other parts of agents`,
    ),
  );

export async function openSearch(): Promise<void> {
  fireEvent.press(await screen.findByRole('button', { name: 'Search agents' }));
}
