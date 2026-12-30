import type { AgentEvent } from '@tsynapse/api';
import { scale, Text } from '@tsynapse/ui';
import { ChevronRight, UserRound, UsersRound } from '@tamagui/lucide-icons';
import { YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { clockTime } from '@/time/format-time';

import { usePages } from '../../pages/pages-of';
import { FailedMark, FlatRow } from '../steps/step-row';
import { TitleLine, titleParts } from '../steps/step-title';

import type { Letter } from './letter';
import { openLetter } from './letter-sheet';

type LetterRowProps = {
  readonly id: string;
  readonly event: AgentEvent;
  readonly letter: Letter;
  readonly now: number;
};

export function LetterRow({ id, event, letter, now }: LetterRowProps) {
  const { from, title, failed } = letter;
  const Icon = from === 'workers' ? UsersRound : UserRound;
  const sessionId = usePages()?.sessionId;
  const time = clockTime(event.at, now);
  const label = [title.say(revealHidden(title.about)), failed, time];
  return (
    <YStack mx="$-2">
      <FlatRow
        sign={<Icon size={scale.icon.standard} color="$textFaint" />}
        end={<ChevronRight size="$icon.small" color="$textFaint" />}
        aria-label={label.filter(Boolean).join(', ')}
        onPress={() => openLetter({ id, at: event.at, letter, sessionId })}
      >
        <TitleLine parts={titleParts({ ...title, isCode: false })} />
        {failed ? <FailedMark>{failed}</FailedMark> : null}
        <Text shrink={0} fontSize="$1" color="$textFaint">
          {time}
        </Text>
      </FlatRow>
    </YStack>
  );
}
