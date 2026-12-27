import { Pause } from '@tamagui/lucide-icons';
import { endGoesBelow, Reveal, Text, textBeforeAnEnd } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { pausedWords } from './limit-words';
import { PauseAllButton } from './pause-all';
import { usePauseAll } from './use-pause-all';

export function PausedLine() {
  const { isPaused, goingOn } = usePauseAll();
  return (
    <Reveal open={isPaused} inGap="$2">
      <XStack {...endGoesBelow} items="center" columnGap="$2" px="$1">
        <Pause size="$icon.standard" color="$textMuted" />
        <Text {...textBeforeAnEnd()} fontSize="$2" color="$textMuted" numberOfLines={2}>
          {pausedWords(goingOn)}
        </Text>
        <PauseAllButton short />
      </XStack>
    </Reveal>
  );
}
