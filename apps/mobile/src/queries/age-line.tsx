import { Reveal } from '@tsynapse/ui';
import { Text } from 'tamagui';

import { useHubMissing } from '@/events/connection-watch';
import { clockTime, timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

export function AgeLine({ updatedAt }: { readonly updatedAt: number }) {
  const missing = useHubMissing();
  const now = useNow();
  const age = timeAgo(new Date(updatedAt).toISOString(), now);
  return (
    <Reveal open={missing}>
      <Text px="$4" py="$2" text="center" fontSize="$2" color="$textMuted">
        {`As of ${clockTime(updatedAt, now)}, ${age}`}
      </Text>
    </Reveal>
  );
}
