import type { AgentEvent } from '@tsynapse/api';
import { scale } from '@tsynapse/ui';
import { ChevronRight, UserRound, UsersRound } from '@tamagui/lucide-icons';
import { Text, YStack } from 'tamagui';

import { clockTime } from '@/time/format-time';

import { revealHidden } from '../../text/plain-text';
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
  const time = clockTime(event.at, now);
  const label = [`${title.word} ${revealHidden(title.about)}`, failed, time];
  return (
    <YStack mx="$-2">
      <FlatRow
        sign={<Icon size={scale.icon.standard} color="$textMuted" />}
        end={<ChevronRight size="$icon.standard" color="$textMuted" />}
        aria-label={label.filter(Boolean).join(', ')}
        onPress={() => openLetter({ id, at: event.at, letter })}
      >
        <TitleLine parts={titleParts({ ...title, isCode: false })} />
        {failed ? <FailedMark>{failed}</FailedMark> : null}
        <Text fontSize="$1" color="$textMuted">
          {time}
        </Text>
      </FlatRow>
    </YStack>
  );
}
