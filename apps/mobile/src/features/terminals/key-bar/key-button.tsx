import type { Check } from '@tamagui/lucide-icons';
import { useEffect, useRef } from 'react';
import { Button } from 'tamagui';

import type { Hold } from './holds';
import { keepFocus } from './keep-focus';

const repeatEvery = 70;

type KeyButtonProps = {
  readonly label: string;
  readonly caption?: string;
  readonly icon?: typeof Check;
  readonly repeats?: boolean;
  readonly onPress: () => void;
};

const shape = {
  ...keepFocus,
  size: '$3',
  height: 44,
  minW: 44,
  grow: 1,
  px: '$2',
  rounded: '$3',
  fontSize: '$4',
} as const;

function useRepeat(onPress: () => void) {
  const timer = useRef<ReturnType<typeof setInterval>>(undefined);
  const stop = () => clearInterval(timer.current);
  useEffect(() => () => clearInterval(timer.current), []);
  return {
    onLongPress: () => {
      stop();
      onPress();
      timer.current = setInterval(onPress, repeatEvery);
    },
    onPressOut: stop,
  };
}

export function KeyButton({ label, caption, icon, repeats = false, onPress }: KeyButtonProps) {
  const repeat = useRepeat(onPress);
  return (
    <Button
      {...shape}
      aria-label={label}
      icon={icon}
      onPress={onPress}
      {...(repeats ? repeat : {})}
    >
      {caption}
    </Button>
  );
}

const holdNames: Readonly<Record<Hold, string>> = {
  off: '',
  once: ', for the next key',
  locked: ', locked',
};

type ModifierButtonProps = {
  readonly label: string;
  readonly caption: string;
  readonly hold: Hold;
  readonly onPress: () => void;
};

export function ModifierButton({ label, caption, hold, onPress }: ModifierButtonProps) {
  return (
    <Button
      {...shape}
      aria-label={`${label}${holdNames[hold]}`}
      aria-pressed={hold !== 'off'}
      themeInverse={hold !== 'off'}
      textProps={{ textDecorationLine: hold === 'locked' ? 'underline' : 'none' }}
      onPress={onPress}
    >
      {caption}
    </Button>
  );
}
