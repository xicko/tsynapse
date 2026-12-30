import { plural, t } from '@lingui/core/macro';
import type { AgentEvent } from '@tsynapse/api';
import { RotateCcw } from '@tamagui/lucide-icons';
import { endGoesBelow, Problem, QuietButton, Text, textBeforeAnEnd } from '@tsynapse/ui';
import { View, XStack, YStack } from 'tamagui';

import { QuietCopy } from '@/components/copy-button';
import { PlainText } from '@/components/plain-text-view';
import { clockTime } from '@/time/format-time';

import { useOpensAll } from '../../shown/shown-work';
import { FoldableText } from '../../text/foldable-text';

import { DiffView } from './diff-view';
import { answersIn, changesOf, describe, statusOf, type Step } from './step';
import { lineStart } from './step-title';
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

function notesOf(step: Step): readonly AgentEvent[] {
  const answers = answersIn([step]);
  return step.notes.filter((note) => !answers.includes(note));
}

export function hasDetails(step: Step): boolean {
  return (
    notesOf(step).length > 0 ||
    changesOf(step).length > 0 ||
    inputOf(step) !== '' ||
    outputOf(step) !== ''
  );
}

type PartProps = {
  readonly id: string;
  readonly title: string;
  readonly copy: string;
  readonly leftOut?: number | undefined;
  readonly children: string;
};

function Part({ id, title, copy, leftOut = 0, children }: PartProps) {
  const opensAll = useOpensAll();
  if (children === '') return null;
  return (
    <YStack gap="$1">
      <XStack items="center" justify="space-between" gap="$2">
        <Text shrink={1} fontSize="$1" fontWeight="600" color="$textMuted">
          {title}
        </Text>
        <View my="$-2" mx="$-2">
          <QuietCopy atEnd label={copy} text={children} />
        </View>
      </XStack>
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

type StepDetailsProps = {
  readonly id: string;
  readonly step: Step;
  readonly now: number;
  readonly isEntry?: boolean;
};

export function StepDetails({ id, step: known, now, isEntry = false }: StepDetailsProps) {
  const { step, failed: isCut, retry } = useWholeStep(known);
  const failed = statusOf(step) === 'failed';
  const changes = changesOf(step);
  return (
    <YStack gap="$2" pt="$1" pl={lineStart.words} pr="$2" pb="$2">
      {notesOf(step).map((note) => (
        <NoteLine key={note.sequence} note={note} now={now} />
      ))}
      <Part id={`${id}:in`} title={t`Asked for`} copy={t`Copy what was asked for`}>
        {inputOf(step)}
      </Part>
      {changes.map((change, index) => (
        <DiffView
          key={index}
          id={`${id}:${index.toString()}`}
          change={change}
          isOnlyOne={isEntry && changes.length === 1}
        />
      ))}
      <Part
        id={`${id}:out`}
        copy={t`Copy the result`}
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
          <QuietButton icon={RotateCcw} onPress={retry}>
            {t`Try again`}
          </QuietButton>
        </XStack>
      ) : null}
    </YStack>
  );
}
