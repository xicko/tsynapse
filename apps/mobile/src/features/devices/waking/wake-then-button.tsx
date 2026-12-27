import { t } from '@lingui/core/macro';
import { Power } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import type { Waking } from './use-wake-then';

type WakeThenButtonProps = {
  readonly waking: Waking;
  readonly wake: string;
  readonly join?: string | undefined;
  readonly label?: string;
};

export function captionOf({ waiting, open, names }: Waking, wake: string, join?: string): string {
  if (waiting || (open && !join)) return t`Waking ${names}…`;
  return open && join ? join : wake;
}

export function WakeThenButton({ waking, wake, join, label }: WakeThenButtonProps) {
  const caption = captionOf(waking, wake, join);
  return (
    <Button
      icon={Power}
      busy={waking.waiting || (waking.open && !join)}
      aria-label={label ? `${caption}. ${label}` : undefined}
      onPress={waking.begin}
    >
      {caption}
    </Button>
  );
}
