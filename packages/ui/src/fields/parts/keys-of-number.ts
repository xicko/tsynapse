import { Platform, type TextInputProps } from 'react-native';

import type { NumberLimits } from './number-limits';

type KeyEvent = Parameters<NonNullable<TextInputProps['onKeyPress']>>[0];

type Moves = {
  readonly limits: NumberLimits;
  readonly moveBy: (steps: number) => void;
  readonly goTo: (value: number) => void;
};

const steps: Readonly<Record<string, number>> = {
  ArrowUp: 1,
  ArrowDown: -1,
  PageUp: 10,
  PageDown: -10,
};

export function keysOfNumber({ limits: { least, most }, moveBy, goTo }: Moves) {
  const ends: Readonly<Record<string, number>> = { Home: least, End: most };
  return (event: KeyEvent) => {
    const { key } = event.nativeEvent;
    const by = steps[key];
    const end = ends[key];
    if (Platform.OS !== 'web' || (by === undefined && !Number.isFinite(end))) return;
    event.preventDefault();
    if (by !== undefined) moveBy(by);
    else if (end !== undefined) goTo(end);
  };
}
