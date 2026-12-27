import { BottomSheet } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { Text, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { openSheet } from '@/sheets/open-sheet';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { FoldableText } from '../../text/foldable-text';
import { revealHidden } from '../../text/plain-text';

import type { Letter } from './letter';
import { LetterText } from './letter-text';
import type { Worker } from './worker-news';

const sheetId = 'letter-sheet';
const shareOfScreen = 0.7;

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
          {`On ${revealHidden(worker.computer)}`}
        </Text>
      </YStack>
      {worker.news.map(({ state, failed, note, said }, index) => (
        <YStack key={index} gap="$3" minW={0}>
          <Text select="text" fontSize="$2" color={failed ? '$dangerText' : '$textMuted'}>
            <Text fontSize="$2" fontWeight="600" color={failed ? '$dangerText' : '$color'}>
              {state}
            </Text>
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
      <LetterText id={id} writer="the manager" isOnlyOne>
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
  const { word, about } = letter.title;
  const whom = letter.workers.length === 1 ? 'one worker' : about;
  const by = letter.from === 'workers' ? 'Put together by tsynapse' : 'Written by another agent';
  return (
    <BottomSheet
      id={sheetId}
      title={`${word} ${whom}`}
      subtitle={`${by}, ${clockTime(at, now)}`}
      inWideWindow="wide"
    >
      <SheetScroll shareOfScreen={shareOfScreen}>
        <LetterBody id={id} letter={letter} />
      </SheetScroll>
    </BottomSheet>
  );
}

export function LetterSheet({ payload }: SheetProps<'letter-sheet'>) {
  return payload ? <OpenedLetter {...payload} /> : null;
}
