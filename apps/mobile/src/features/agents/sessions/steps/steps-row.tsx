import { Layers } from '@tamagui/lucide-icons';
import { Button, Reveal, Swap } from '@tsynapse/ui';
import { memo, useEffect, useRef } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { useUnfoldedStore } from '../../text/unfolded-store';
import { useShare } from '../../text/use-share';
import type { StepsRow } from '../timeline-rows';

import { firstEventOf, isStep, statusOf, type Entry, type Step } from './step';
import { NoteLine } from './step-details';
import { FailedMark, FoldButton, stepId, StepRow, TitleText } from './step-row';
import { summaryOf, titleOf } from './words';

const entriesAtOnce = 40;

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
          <XStack key={entry.note.sequence} px="$2" py="$1">
            <NoteLine note={entry.note} now={now} />
          </XStack>
        ),
      )}
      {left > 0 ? (
        <Button look="ghost" self="flex-start" px="$2" color="$textMuted" onPress={takeMore}>
          {`Show ${left.toLocaleString('en')} more`}
        </Button>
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
        <Swap at={`${stepId('', step)} ${statusOf(step)}`} quick>
          <XStack height={20} pl={32} pr="$2">
            <TitleText {...titleOf(step)} />
          </XStack>
        </Swap>
      ) : null}
    </Reveal>
  );
}

function useStaysOpen(id: string, first: string | undefined, isGroup: boolean) {
  const isFirstOpen = useUnfoldedStore((state) => first !== undefined && state.unfolded.has(first));
  const toggle = useUnfoldedStore((state) => state.toggle);
  const wasRead = useRef(false);
  useEffect(() => {
    if (isGroup && wasRead.current) toggle(id);
    wasRead.current = !isGroup && isFirstOpen;
  }, [isGroup, isFirstOpen, toggle, id]);
}

type StepsRowViewProps = {
  readonly sessionId: string;
  readonly row: StepsRow;
  readonly isGoingOn: boolean;
  readonly now: number;
};

function StepsRowContent({ sessionId, row, isGoingOn, now }: StepsRowViewProps) {
  const id = `${sessionId}:steps:${row.key}`;
  const steps = row.entries.filter(isStep);
  const [first] = steps;
  const isGroup = steps.length > 1;
  const open = useUnfoldedStore((state) => state.unfolded.has(id));
  const toggle = useUnfoldedStore((state) => state.toggle);
  useStaysOpen(id, first && stepId(sessionId, first), isGroup);
  const entries = <Entries id={id} sessionId={sessionId} entries={row.entries} now={now} />;
  if (!isGroup) return <YStack mx="$-2">{entries}</YStack>;

  const failed = steps.filter((step) => statusOf(step) === 'failed').length;
  return (
    <YStack mx="$-2">
      <FoldButton
        open={open}
        icon={<Layers size={16} color="$textMuted" />}
        onPress={() => toggle(id)}
      >
        <Text flex={1} minW={0} text="left" fontSize="$2" color="$textMuted" numberOfLines={2}>
          {summaryOf(steps)}
        </Text>
        {failed > 0 ? <FailedMark>{`${failed.toLocaleString('en')} failed`}</FailedMark> : null}
      </FoldButton>
      <Highlight steps={open ? [] : steps} isGoingOn={row.isLast && isGoingOn} />
      <Reveal open={open}>
        <YStack pl="$2" ml="$2" borderLeftWidth={2} borderColor="$borderColor">
          {entries}
        </YStack>
      </Reveal>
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
