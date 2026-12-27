import { act } from '@testing-library/react-native';

const enoughTurns = 5;

const nextTurn = () => new Promise<void>((resolve) => setTimeout(resolve, 0));

export async function untilQuiet(isAtRest = () => true): Promise<void> {
  let quiet = 0;
  while (quiet < enoughTurns) {
    await act(nextTurn);
    quiet = isAtRest() ? quiet + 1 : 0;
  }
}
