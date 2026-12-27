import { t } from '@lingui/core/macro';
import { BottomSheet, Text, TextPart } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { openSheet } from '@/sheets/open-sheet';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { FoldableText } from '../../text/foldable-text';

import type { Letter } from './letter';
import { LetterText } from './letter-text';
import type { Worker } from './worker-news';

const sheetId = 'letter-sheet';
type LetterRequest = { readonly id: string; readonly at: string; readonly letter: Letter };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'letter-sheet': SheetDefinition<{ payload: LetterRequest }>;
  }
}

export function openLetter(request: LetterRequest) {
  void openSheet(sheetId, request);
}

type WorkerPartProps = {
  readonly id: string;
  readonly worker: Worker;
  readonly isFirst: boolean;
  readonly isOnlyOne: boolean;
};

function WorkerPart({ id, worker, isFirst, isOnlyOne }: WorkerPartProps) {
  const name = revealHidden(worker.name);
  return (
    <YStack
      gap="$3"
      minW={0}
      {...(isFirst
        ? {}
        : { pt: '$4', borderTopWidth: '$line.hairline', borderColor: '$borderColor' })}
    >
      <YStack gap="$0.5">
        <Text role="heading" fontSize="$4" fontWeight="600">
          {name}
        </Text>
        <Text fontSize="$2" color="$textMuted">
          {t`On ${{ computer: revealHidden(worker.computer) }}`}
        </Text>
      </YStack>
      {worker.news.map(({ state, failed, note, said }, index) => (
        <YStack key={index} gap="$3" minW={0}>
          <Text select="text" fontSize="$2" color={failed ? '$dangerText' : '$textMuted'}>
            <TextPart fontSize="$2" fontWeight="600" color={failed ? '$dangerText' : '$color'}>
              {state}
            </TextPart>
            {note ? `. ${revealHidden(note)}` : ''}
          </Text>
          {said ? (
            <LetterText id={`${id}:${worker.handle}:${index}`} writer={name} isOnlyOne={isOnlyOne}>
              {said}
            </LetterText>
          ) : null}
        </YStack>
      ))}
    </YStack>
  );
}

function LetterBody({ id, letter: { workers, said, text } }: Omit<LetterRequest, 'at'>) {
  if (said) {
    return (
      <LetterText id={id} writer={t`the manager`} isOnlyOne>
        {said}
      </LetterText>
    );
  }
  if (workers.length === 0) {
    return (
      <FoldableText id={id} kind="prose">
        {text}
      </FoldableText>
    );
  }
  return workers.map((worker, index) => (
    <WorkerPart
      key={worker.handle}
      id={id}
      worker={worker}
      isFirst={index === 0}
      isOnlyOne={workers.length === 1}
    />
  ));
}

function OpenedLetter({ id, at, letter }: LetterRequest) {
  const now = useNow();
  const { from, title, workers } = letter;
  const time = clockTime(at, now);
  return (
    <BottomSheet
      id={sheetId}
      title={workers.length === 1 ? t`News from one worker` : title.say(title.about)}
      subtitle={
        from === 'workers'
          ? t`Put together by tsynapse, ${time}`
          : t`Written by another agent, ${time}`
      }
      inWideWindow="wide"
    >
      <LetterBody id={id} letter={letter} />
    </BottomSheet>
  );
}

export function LetterSheet({ payload }: SheetProps<'letter-sheet'>) {
  return payload ? <OpenedLetter {...payload} /> : null;
}
