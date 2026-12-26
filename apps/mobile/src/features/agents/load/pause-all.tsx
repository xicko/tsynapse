import type { AgentLoadLimit } from '@tsynapse/api';
import { Pause, Play } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { Text, YStack } from 'tamagui';

import { inOneLine } from '@/features/devices/names';
import { useNodes } from '@/features/nodes/nodes-queries';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { useComputers } from '../use-computers';

import { usePauseAll } from './use-pause-all';

const promise =
  'Nothing is ended. Agents stand still on every computer until you let them go on, and each computer then gets its own limit back. What runs in Docker goes on.';

export function PauseAllButton({ short = false }: { readonly short?: boolean }) {
  const { isPaused, isPending, change } = usePauseAll();
  const label = isPaused ? 'Let all agents go on' : 'Pause all agents';
  const brief = isPaused ? 'Go on' : 'Pause all';
  return (
    <Button
      look={short ? 'outline' : 'secondary'}
      minH={44}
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
  const { data: nodes = [] } = useNodes();
  const { nameOf } = useComputers();
  const now = useNow();
  const since = paused[0]?.pausedAt;
  if (since === undefined) return promise;
  const away = paused
    .filter(({ nodeId }) => nodes.some(({ id, connected }) => id === nodeId && !connected))
    .map(({ nodeId }) => nameOf(nodeId));
  const later = away.length > 1 ? 'pause as soon as they connect' : 'pauses as soon as it connects';
  return [
    `Paused since ${clockTime(since, now)}. Nothing was ended, and each computer gets its own limit back.`,
    away.length > 0 ? `${inOneLine(away)} ${later}.` : '',
    goingOn.length > 0 ? `Agents on ${inOneLine(goingOn)} are not paused.` : '',
  ]
    .filter(Boolean)
    .join(' ');
}

export function PauseAll() {
  const { paused, goingOn } = usePauseAll();
  return (
    <YStack gap="$2">
      <PauseAllButton />
      <Text px="$1" fontSize="$2" color="$textMuted" role="status">
        {useStateOf(paused, goingOn)}
      </Text>
    </YStack>
  );
}
