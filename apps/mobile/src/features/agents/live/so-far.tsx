import { FadeIn, Text, useQuietSizes } from '@tsynapse/ui';

import { timeTaken } from '@/time/format-time';
import { everySecond, useClock } from '@/time/use-now';

const worthTelling = 10_000;

export function SoFar({ since }: { readonly since: string }) {
  const { stepLetters } = useQuietSizes();
  const began = Date.parse(since);
  const time = useClock(
    (now) => (now - began < worthTelling ? undefined : timeTaken(since, now)),
    everySecond,
  );
  if (!time) return null;
  return (
    <FadeIn>
      <Text fontSize={stepLetters} color="$textMuted" fontVariant={['tabular-nums']}>
        {`, ${time}`}
      </Text>
    </FadeIn>
  );
}
