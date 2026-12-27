import { t } from '@lingui/core/macro';
import { Text, type TextProps } from '@tsynapse/ui';
import { timeLeft } from '@/time/format-time';
import { useNow } from '@/time/use-now';

type TimeLeftProps = TextProps & { readonly until: string };

export function TimeLeft({ until, ...props }: TimeLeftProps) {
  const left = timeLeft(until, useNow(1_000));
  return (
    <Text fontSize="$2" color="$textMuted" fontVariant={['tabular-nums']} {...props}>
      {left ? t`${left} left` : t`Time is up`}
    </Text>
  );
}
