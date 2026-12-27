import { Pause } from '@tamagui/lucide-icons';
import { Reveal, Text } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { pausedWords } from './limit-words';
import { PauseAllButton } from './pause-all';
import { usePauseAll } from './use-pause-all';

export function PausedLine() {
  const { isPaused, goingOn } = usePauseAll();
  return (
    <Reveal open={isPaused} inGap="$2">
      <XStack items="center" gap="$2" px="$1">
        <Pause size="$icon.standard" color="$textMuted" />
        <Text flex={1} minW={0} fontSize="$2" color="$textMuted" numberOfLines={2}>
          {pausedWords(goingOn)}
        </Text>
        <PauseAllButton short />
      </XStack>
    </Reveal>
  );
}
