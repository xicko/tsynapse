import { Power } from '@tamagui/lucide-icons';
import { Button, type ButtonProps } from '@tsynapse/ui';

import type { Waking } from './use-wake-then';

type WakeThenButtonProps = Pick<ButtonProps, 'look'> & {
  readonly waking: Waking;
  readonly wake: string;
  readonly join: string;
  readonly label?: string;
};

export function captionOf({ waiting, open, names }: Waking, wake: string, join: string): string {
  if (waiting) return `Waking ${names}…`;
  return open ? join : wake;
}

export function WakeThenButton({ waking, wake, join, label, ...rest }: WakeThenButtonProps) {
  const caption = captionOf(waking, wake, join);
  return (
    <Button
      {...rest}
      icon={Power}
      busy={waking.waiting}
      aria-label={label ? `${caption}. ${label}` : undefined}
      onPress={waking.begin}
    >
      {caption}
    </Button>
  );
}
