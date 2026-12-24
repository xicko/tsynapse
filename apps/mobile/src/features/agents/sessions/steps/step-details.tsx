import type { AgentEvent } from '@tsynapse/api';
import { Text, YStack } from 'tamagui';

import { clockTime } from '@/time/format-time';

import { FoldableText } from '../../text/foldable-text';
import { PlainText } from '../../text/plain-text-view';

import { DiffView } from './diff-view';
import { changesOf, describe, statusOf, type Step } from './step';

export function NoteLine({ note, now }: { readonly note: AgentEvent; readonly now: number }) {
  return (
    <PlainText fontSize="$1" color="$textMuted">
      {`${[note.tool, note.detail].filter(Boolean).join(': ')} · ${clockTime(note.at, now)}`}
    </PlainText>
  );
}

function inputOf(step: Step): string {
  const { detail = '' } = step.started ?? {};
  const { about } = describe(step);
  const isShownAlready = !detail.includes('\n') && about !== '' && detail.endsWith(`: ${about}`);
  return isShownAlready || changesOf(step).length > 0 ? '' : detail;
}

function outputOf(step: Step): string {
  const isOnlyAChange = changesOf(step).length > 0 && statusOf(step) === 'done';
  return isOnlyAChange ? '' : (step.ended?.text ?? '');
}

export function hasDetails(step: Step): boolean {
  return (
    step.notes.length > 0 ||
    changesOf(step).length > 0 ||
    inputOf(step) !== '' ||
    outputOf(step) !== ''
  );
}

type PartProps = { readonly id: string; readonly title: string; readonly children: string };

function Part({ id, title, children }: PartProps) {
  if (children === '') return null;
  return (
    <YStack gap="$1">
      <Text fontSize="$1" fontWeight="600" color="$textMuted">
        {title}
      </Text>
      <FoldableText id={id} kind="code" fontSize="$1" lineHeight="$1" color="$color">
        {children}
      </FoldableText>
    </YStack>
  );
}

type StepDetailsProps = { readonly id: string; readonly step: Step; readonly now: number };

export function StepDetails({ id, step, now }: StepDetailsProps) {
  const failed = statusOf(step) === 'failed';
  const changes = changesOf(step);
  return (
    <YStack
      gap="$2"
      pl="$3"
      pr="$2"
      pb="$2"
      ml="$2"
      borderLeftWidth={2}
      borderColor="$borderStrong"
    >
      {step.notes.map((note) => (
        <NoteLine key={note.sequence} note={note} now={now} />
      ))}
      <Part id={`${id}:in`} title="Asked for">
        {inputOf(step)}
      </Part>
      {changes.map((change, index) => (
        <DiffView
          key={index}
          id={`${id}:${index.toString()}`}
          change={change}
          isOnlyOne={changes.length === 1}
        />
      ))}
      <Part id={`${id}:out`} title={failed ? 'Failed with' : 'Answer'}>
        {outputOf(step)}
      </Part>
    </YStack>
  );
}
