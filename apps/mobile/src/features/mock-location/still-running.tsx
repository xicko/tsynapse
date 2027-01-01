import { t } from '@lingui/core/macro';
import type { MockLocation } from '@tsynapse/api';
import { Square } from '@tamagui/lucide-icons';
import { QuietButton, Spoken, Text } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { useStop } from './mock-location-queries';
import { followerOf } from './movement';
import { doesWhat, useStarter } from './running-words';

type StillRunningProps = { readonly location: MockLocation; readonly clockAhead: number };

export function StillRunning({ location, clockAhead }: StillRunningProps) {
  const now = useNow() + clockAhead;
  const stop = useStop(location.deviceId);
  const starter = useStarter(location);
  const isLost = location.state === 'failed';
  const last = Date.parse(isLost ? location.mayLastUntil : location.endsAt);
  const until = clockTime(last - clockAhead, now);
  const isAtEnd = followerOf(location)(now)?.isAtEnd === true;
  return (
    <XStack items="center" gap="$2">
      <Spoken role="status" flex={1} minW={0}>
        <Text numberOfLines={1}>{doesWhat(location, isAtEnd)}</Text>
        <Text fontSize="$2" color="$textMuted" numberOfLines={2}>
          {[isLost ? t`May be on until ${until}` : t`Until ${until}`, starter]
            .filter(Boolean)
            .join(' · ')}
        </Text>
      </Spoken>
      <QuietButton
        icon={Square}
        tone="full"
        disabled={stop.isPending}
        onPress={() => stop.mutate()}
      >
        {t`Stop`}
      </QuietButton>
    </XStack>
  );
}
