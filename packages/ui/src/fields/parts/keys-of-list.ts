import { Platform, type TextInputProps } from 'react-native';

type KeyEvent = Parameters<NonNullable<TextInputProps['onKeyPress']>>[0];

type KeyInBrowser = KeyEvent['nativeEvent'] & { readonly isComposing?: boolean };

type Moves = {
  readonly place: number;
  readonly count: number;
  readonly goTo: (place: number) => void;
  readonly choose: () => void;
};

const steps: Readonly<Record<string, number>> = {
  ArrowDown: 1,
  ArrowUp: -1,
  PageDown: 6,
  PageUp: -6,
};

export function keysOfList({ place, count, goTo, choose }: Moves) {
  return (event: KeyEvent) => {
    const { key, isComposing }: KeyInBrowser = event.nativeEvent;
    const by = steps[key];
    if (Platform.OS !== 'web' || isComposing || (by === undefined && key !== 'Enter')) return;
    event.preventDefault();
    if (by === undefined) choose();
    else goTo(Math.max(0, Math.min(place + by, count - 1)));
  };
}
