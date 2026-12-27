import { plural, t } from '@lingui/core/macro';
import { WifiOff } from '@tamagui/lucide-icons';
import { Reveal, Text } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { useWaitingChanges } from '@/changes/use-pending-changes';
import { lettersInHeader } from '@/theme/app-theme';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { useHubMissing } from './connection-watch';
import { useShownAge } from './shown-age';
import { useReach } from './use-reach';

const textFor = {
  ok: t`No connection`,
  'no-hub': t`No connection`,
  'no-tailnet': t`Tailscale is off`,
  'no-network': t`Offline`,
} as const;

const waitingText = (count: number) =>
  plural(count, { one: '# change waits', other: '# changes wait' });

export function useConnectionText(): string {
  const reach = textFor[useReach()];
  const waiting = useWaitingChanges();
  const updatedAt = useShownAge();
  const now = useNow();
  const known = updatedAt === undefined ? undefined : clockTime(updatedAt, now);
  return [reach, known !== undefined && t`as of ${known}`, waiting > 0 && waitingText(waiting)]
    .filter(Boolean)
    .join(' · ');
}

export function ConnectionLine({ isAlone = false }: { readonly isAlone?: boolean }) {
  const missing = useHubMissing();
  const text = useConnectionText();
  return (
    <View shrink={1} maxW="100%">
      <Reveal open={missing} appears>
        <XStack
          {...(isAlone ? { role: 'status' as const, py: '$1' as const } : { 'aria-hidden': true })}
          items="center"
          justify="center"
          gap="$1"
          maxW="100%"
        >
          <WifiOff size="$icon.small" color="$warningText" />
          <Text
            {...(isAlone ? {} : lettersInHeader)}
            shrink={1}
            fontSize="$1"
            color="$warningText"
            numberOfLines={1}
          >
            {text}
          </Text>
        </XStack>
      </Reveal>
    </View>
  );
}
