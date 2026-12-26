import { act, fireEvent, screen } from '@testing-library/react-native';
import { timeToAct } from '@tsynapse/ui';

export async function undoRemoval(): Promise<void> {
  fireEvent.press(await screen.findByRole('button', { name: 'Undo' }));
  await act(() => jest.advanceTimersByTimeAsync(2 * timeToAct));
}

export const untilRemoved = () => act(() => jest.advanceTimersByTimeAsync(timeToAct));
