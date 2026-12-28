import { plural, t } from '@lingui/core/macro';
import type { AgentEvent } from '@tsynapse/api';
import { Button, endGoesBelow, Problem, Text, textBeforeAnEnd } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';
import { clockTime } from '@/time/format-time';

import { useOpensAll } from '../../shown/shown-work';
import { FoldableText } from '../../text/foldable-text';

import { DiffView } from './diff-view';
import { changesOf, describe, statusOf, type Step } from './step';
import { useWholeStep } from './whole-step';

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

type PartProps = {
  readonly id: string;
  readonly title: string;
  readonly leftOut?: number | undefined;
  readonly children: string;
};

function Part({ id, title, leftOut = 0, children }: PartProps) {
  const opensAll = useOpensAll();
  if (children === '') return null;
  return (
    <YStack gap="$1">
      <Text fontSize="$1" fontWeight="600" color="$textMuted">
        {title}
      </Text>
      {leftOut > 0 ? (
        <Text fontSize="$1" color="$textMuted">
          {plural(leftOut, {
            one: '# character in the middle was removed because of its age',
            other: '# characters in the middle were removed because of their age',
          })}
        </Text>
      ) : null}
      <FoldableText
        id={id}
        kind={opensAll ? 'wholeCode' : 'code'}
        fontSize="$1"
        lineHeight="$1"
        color="$color"
      >
        {children}
      </FoldableText>
    </YStack>
  );
}

type StepDetailsProps = { readonly id: string; readonly step: Step; readonly now: number };

export function StepDetails({ id, step: known, now }: StepDetailsProps) {
  const { step, failed: isCut, retry } = useWholeStep(known);
  const failed = statusOf(step) === 'failed';
  const changes = changesOf(step);
  return (
    <YStack
      gap="$2"
      pl="$3"
      pr="$2"
      pb="$2"
      ml="$2"
      borderLeftWidth="$line.strong"
      borderColor="$borderStrong"
    >
      {step.notes.map((note) => (
        <NoteLine key={note.sequence} note={note} now={now} />
      ))}
      <Part id={`${id}:in`} title={t`Asked for`}>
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
      <Part
        id={`${id}:out`}
        leftOut={step.ended?.leftOut}
        title={
          failed ? t`Failed with` : t({ message: 'Answer', context: 'what an agent answered' })
        }
      >
        {outputOf(step)}
      </Part>
      {isCut ? (
        <XStack {...endGoesBelow} items="center" columnGap="$2">
          <Problem {...textBeforeAnEnd()}>{t`Could not load the rest.`}</Problem>
          <Button look="outline" onPress={retry}>
            {t`Try again`}
          </Button>
        </XStack>
      ) : null}
    </YStack>
  );
}
