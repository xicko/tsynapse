import { plural, t } from '@lingui/core/macro';
import type { AgentLoadLimit } from '@tsynapse/api';
import { Pause, Play } from '@tamagui/lucide-icons';
import { Button, Reveal, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { inOneLine } from '@/features/devices/names';
import { useNodes } from '@/features/nodes/nodes-queries';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';
import { useItemsOf } from '@/queries/items-of';

import { useComputers } from '../use-computers';

import { usePauseAll } from './use-pause-all';

export function PauseAllButton({ short = false }: { readonly short?: boolean }) {
  const { isPaused, isPending, change } = usePauseAll();
  const label = isPaused ? t`Let all agents continue` : t`Pause all agents`;
  const brief = isPaused ? t`Continue` : t`Pause all`;
  return (
    <Button
      look={short ? 'outline' : 'secondary'}
      minH="$true"
      icon={isPaused ? Play : Pause}
      busy={isPending}
      aria-label={label}
      onPress={change}
    >
      {short ? brief : label}
    </Button>
  );
}

function useStateOf(paused: readonly AgentLoadLimit[], goingOn: readonly string[]): string {
  const nodes = useItemsOf(useNodes(), t`computers`);
  const { nameOf } = useComputers();
  const now = useNow();
  const since = paused[0]?.pausedAt;
  if (since === undefined) return '';
  const away = paused
    .filter(({ nodeId }) => nodes.some(({ id, connected }) => id === nodeId && !connected))
    .map(({ nodeId }) => nameOf(nodeId));
  const begun = clockTime(since, now);
  const names = inOneLine(away);
  const others = inOneLine(goingOn);
  return [
    t`Paused since ${begun}.`,
    away.length > 0 &&
      plural(away.length, {
        one: `${names} pauses as soon as it connects.`,
        other: `${names} pause as soon as they connect.`,
      }),
    goingOn.length > 0 && t`Agents on ${others} are not paused.`,
  ]
    .filter(Boolean)
    .join(' ');
}

export function PauseAll() {
  const { paused, goingOn } = usePauseAll();
  const state = useStateOf(paused, goingOn);
  return (
    <YStack>
      <PauseAllButton />
      <Reveal open={state !== ''} inGap="$2">
        <Text px="$1" fontSize="$2" color="$textMuted" role="status">
          {state}
        </Text>
      </Reveal>
    </YStack>
  );
}
