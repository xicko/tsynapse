import { plural } from '@lingui/core/macro';
import type { AgentEvent } from '@tsynapse/api';
import { FadeIn, Reveal, scale } from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { memo, useLayoutEffect, useRef } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { useLate } from '@/time/use-late';

import { useStepOpen } from '../../shown/use-step-open';
import { useUnfoldedStore } from '../../text/unfolded-store';
import { useShare } from '../../text/use-share';
import type { StepsRow } from '../timeline-rows';

import { answersIn, firstEventOf, isStep, statusOf, type Entry, type Step } from './step';
import { hasDetails, NoteLine, StepDetails } from './step-details';
import { FailedMark, FoldButton, stepId, StepMark, StepRow } from './step-row';
import { StepSign } from './step-picture';
import { signOf, signOfGroup } from './step-sign';
import { LineIs, lineStart, TitleLine, titleParts } from './step-title';
import { summaryOf, titleOf } from './words';

const calmBeforeSign = 600;
const entriesAtOnce = 40;
const atRest = { kind: 'line', isLit: false } as const;

type StrayNoteProps = { readonly note: AgentEvent; readonly now: number };

function StrayNote(props: StrayNoteProps) {
  return (
    <XStack pl={lineStart.words} pr="$2" py="$1">
      <NoteLine {...props} />
    </XStack>
  );
}

type EntriesProps = {
  readonly id: string;
  readonly sessionId: string;
  readonly entries: readonly Entry[];
  readonly now: number;
};

function Entries({ id, sessionId, entries, now }: EntriesProps) {
  const { shares, takeMore } = useShare(id);
  const shown = entries.slice(0, entriesAtOnce * shares);
  const left = entries.length - shown.length;
  return (
    <YStack>
      {shown.map((entry) =>
        isStep(entry) ? (
          <StepRow
            key={firstEventOf(entry)?.sequence}
            sessionId={sessionId}
            step={entry}
            now={now}
          />
        ) : (
          <StrayNote key={entry.note.sequence} note={entry.note} now={now} />
        ),
      )}
      {left > 0 ? (
        <View my="$2" pl={lineStart.words}>
          <ShowMore quiet more={left} step={entriesAtOnce} onPress={takeMore} />
        </View>
      ) : null}
    </YStack>
  );
}

type HighlightProps = { readonly steps: readonly Step[]; readonly isGoingOn: boolean };

function highlightOf({ steps, isGoingOn }: HighlightProps): Step | undefined {
  if (isGoingOn) return steps.at(-1);
  return steps.findLast((step) => statusOf(step) === 'failed');
}

function Highlight(props: HighlightProps) {
  const step = highlightOf(props);
  return (
    <Reveal open={step !== undefined}>
      {step ? (
        <XStack height={scale.lineHeight[2]} pl={lineStart.words} pr="$2">
          <LineIs value={atRest}>
            <TitleLine parts={titleParts(titleOf(step))} />
          </LineIs>
        </XStack>
      ) : null}
    </Reveal>
  );
}

function useStaysOpen(id: string, first: string | undefined, isGroup: boolean) {
  const isFirstOpen = useUnfoldedStore((state) => first !== undefined && state.unfolded.has(first));
  const toggle = useUnfoldedStore((state) => state.toggle);
  const wasRead = useRef(false);
  useLayoutEffect(() => {
    if (isGroup && wasRead.current) toggle(id);
    wasRead.current = !isGroup && isFirstOpen;
  }, [isGroup, isFirstOpen, toggle, id]);
}

function FailedCount({ steps }: { readonly steps: readonly Step[] }) {
  const failed = steps.filter((step) => statusOf(step) === 'failed').length;
  if (failed === 0) return null;
  return (
    <FadeIn quick>
      <FailedMark>{plural(failed, { one: '# failed', other: '# failed' })}</FailedMark>
    </FadeIn>
  );
}

type NotesProps = { readonly entries: readonly Entry[]; readonly now: number };

function Notes({ entries, now }: NotesProps) {
  return entries.map((entry) =>
    isStep(entry) ? null : <StrayNote key={entry.note.sequence} note={entry.note} now={now} />,
  );
}

type AnswersProps = { readonly answers: readonly AgentEvent[]; readonly now: number };

function Answers({ answers, now }: AnswersProps) {
  return (
    <Reveal open={answers.length > 0} follows>
      {answers.map((note) => (
        <StrayNote key={note.sequence} note={note} now={now} />
      ))}
    </Reveal>
  );
}

type StepsRowViewProps = {
  readonly sessionId: string;
  readonly row: StepsRow;
  readonly isGoingOn: boolean;
  readonly now: number;
};

function StepsRowContent({ sessionId, row, isGoingOn, now }: StepsRowViewProps) {
  const answers = answersIn(row.entries);
  const entries = row.entries.filter((entry) => isStep(entry) || !answers.includes(entry.note));
  const groupId = `${sessionId}:steps:${row.key}`;
  const steps = entries.filter(isStep);
  const [first] = steps;
  const firstId = first && stepId(sessionId, first);
  const isGroup = steps.length > 1;
  const id = isGroup ? groupId : (firstId ?? groupId);
  const { open, toggle } = useStepOpen(id);
  useStaysOpen(groupId, firstId, isGroup);
  const goesOn = row.isLast && isGoingOn;
  const signNow = isGroup ? signOfGroup(steps) : first && signOf(first);
  const mayRunAgain = isGroup && goesOn && signNow?.state === 'done';
  const sign = useLate(signNow, mayRunAgain ? calmBeforeSign : 0);
  if (!first || !sign) {
    return (
      <YStack mx="$-1.5">
        <Notes entries={entries} now={now} />
        <Answers answers={answers} now={now} />
      </YStack>
    );
  }
  const at = entries.indexOf(first);
  return (
    <YStack mx="$-1.5">
      {isGroup ? null : <Notes entries={entries.slice(0, at)} now={now} />}
      <FoldButton
        open={isGroup || hasDetails(first) ? open : undefined}
        sign={<StepSign sign={sign} steps={steps} />}
        onPress={toggle}
      >
        <TitleLine parts={isGroup ? summaryOf(steps) : titleParts(titleOf(first))} />
        {isGroup ? <FailedCount steps={steps} /> : <StepMark step={first} />}
      </FoldButton>
      <Highlight steps={open || !isGroup ? [] : steps} isGoingOn={goesOn} />
      <Reveal open={open}>
        {isGroup ? (
          <Entries id={id} sessionId={sessionId} entries={entries} now={now} />
        ) : (
          <StepDetails id={id} step={first} now={now} />
        )}
      </Reveal>
      {isGroup ? null : <Notes entries={entries.slice(at + 1)} now={now} />}
      <Answers answers={answers} now={now} />
    </YStack>
  );
}

function isSameStep(entry: Entry, other: Entry | undefined): boolean {
  return (
    other !== undefined && (!isStep(entry) || (isStep(other) && entry.isOver === other.isOver))
  );
}

function isSameRow(row: StepsRow, other: StepsRow): boolean {
  return (
    row.key === other.key &&
    row.isLast === other.isLast &&
    row.events.length === other.events.length &&
    row.events.every((event, index) => event === other.events[index]) &&
    row.entries.every((entry, index) => isSameStep(entry, other.entries[index]))
  );
}

export const StepsRowView = memo(
  StepsRowContent,
  (before, after) =>
    before.sessionId === after.sessionId &&
    before.isGoingOn === after.isGoingOn &&
    before.now === after.now &&
    isSameRow(before.row, after.row),
);
