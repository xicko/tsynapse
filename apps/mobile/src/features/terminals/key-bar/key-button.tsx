import { t } from '@lingui/core/macro';
import { Button } from '@tsynapse/ui';
import type { Check } from '@tamagui/lucide-icons';

import type { Hold } from './holds';
import { keepFocus } from './keep-focus';
import { useRepeat } from './use-repeat';

type KeyButtonProps = {
  readonly label: string;
  readonly caption?: string;
  readonly icon?: typeof Check;
  readonly repeats?: boolean;
  readonly grows?: boolean;
  readonly onPress: () => void;
};

const shape = {
  ...keepFocus,
  size: '$3',
  height: '$true',
  minW: '$true',
  shrink: 0,
  px: '$2',
  rounded: '$3',
  fontSize: '$4',
} as const;

export function KeyButton({
  label,
  caption,
  icon,
  repeats = false,
  grows = true,
  onPress,
}: KeyButtonProps) {
  const repeat = useRepeat(onPress);
  return (
    <Button
      {...shape}
      grow={grows ? 1 : 0}
      aria-label={label}
      icon={icon}
      {...(repeats ? repeat : { onPress })}
    >
      {caption}
    </Button>
  );
}

const heldNames: Readonly<Record<Hold, (key: string) => string>> = {
  off: (key) => key,
  once: (key) => t`${key}, for the next key`,
  locked: (key) => t`${key}, locked`,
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
      grow={1}
      aria-label={heldNames[hold](label)}
      aria-pressed={hold !== 'off'}
      look={hold !== 'off' ? 'selected' : 'secondary'}
      textProps={{ textDecorationLine: hold === 'locked' ? 'underline' : 'none' }}
      onPress={onPress}
    >
      {caption}
    </Button>
  );
}
