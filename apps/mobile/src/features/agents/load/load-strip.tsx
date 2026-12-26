import { ChevronRight, Cpu } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Text, XStack } from 'tamagui';

import { loadHref } from '../agent-routes';
import { useComputers } from '../use-computers';

import { listLookInterval, useAgentLoad } from './load-queries';
import { pausedWords } from './limit-words';
import { takenBy, takenShown } from './load-words';
import { PauseAllButton } from './pause-all';
import { usePauseAll } from './use-pause-all';

export function LoadStrip() {
  const { data } = useAgentLoad({ every: listLookInterval });
  const { nameOf } = useComputers();
  const taken = data ? takenBy(data) : [];
  const { isPaused, goingOn } = usePauseAll();
  const words = isPaused ? pausedWords(goingOn) : `Agents take ${takenShown(taken, nameOf)}`;
  return (
    <Reveal open={isPaused || taken.length > 0}>
      <XStack items="center" gap="$2" pt="$2">
        <Button
          look="ghost"
          flex={1}
          minW={0}
          height={44}
          px="$1"
          justify="flex-start"
          aria-label={`${words}. Show what each one takes`}
          onPress={() => router.push(loadHref)}
        >
          <XStack flex={1} minW={0} items="center" gap="$2">
            <Cpu size={16} color="$textMuted" />
            <Text
              shrink={1}
              fontSize="$2"
              color="$textMuted"
              numberOfLines={1}
              fontVariant={['tabular-nums']}
            >
              {words}
            </Text>
            <ChevronRight size={16} color="$textFaint" />
          </XStack>
        </Button>
        <PauseAllButton short />
      </XStack>
    </Reveal>
  );
}
