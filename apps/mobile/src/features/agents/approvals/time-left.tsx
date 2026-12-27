import { Text, type TextProps } from '@tsynapse/ui';
import { timeLeft } from '@/time/format-time';
import { useNow } from '@/time/use-now';

type TimeLeftProps = TextProps & { readonly until: string };

export function TimeLeft({ until, ...props }: TimeLeftProps) {
  const left = timeLeft(until, useNow(1_000));
  return (
    <Text fontSize="$2" color="$textMuted" fontVariant={['tabular-nums']} {...props}>
      {left ? `${left} left` : 'Time is up'}
    </Text>
  );
}
