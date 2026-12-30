import { t } from '@lingui/core/macro';
import { Button, FadeIn, Reveal, StateRing, Text, useForFingers, useTouched } from '@tsynapse/ui';
import { FoldArrow } from '@tsynapse/ui/show/fold';
import type { ComponentProps, ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { useStepOpen } from '../../shown/use-step-open';

import { LineCounts } from './diff-view';
import { changesOf, firstEventOf, statusOf, type Step } from './step';
import { hasDetails, StepDetails } from './step-details';
import { signOf } from './step-sign';
import { LineLight, TitleLine, titleParts } from './step-title';
import { titleOf } from './words';

export function FailedMark({ children }: { readonly children: string }) {
  return (
    <Text fontSize="$1" fontWeight="600" color="$dangerText">
      {children}
    </Text>
  );
}

function Mark({ step }: { readonly step: Step }) {
  switch (statusOf(step)) {
    case 'running':
      return null;
    case 'waiting':
      return (
        <Text fontSize="$1" fontWeight="600" color="$warningText">
          {t`Waits for you`}
        </Text>
      );
    case 'failed':
      return <FailedMark>{t`Failed`}</FailedMark>;
    case 'unknown':
      return (
        <Text fontSize="$1" color="$textMuted">
          {t`No result`}
        </Text>
      );
    case 'done': {
      const changes = changesOf(step);
      const added = changes.reduce((sum, change) => sum + change.added, 0);
      const removed = changes.reduce((sum, change) => sum + change.removed, 0);
      return <LineCounts added={added} removed={removed} />;
    }
  }
}

function hasMark(step: Step): boolean {
  const state = statusOf(step);
  if (state !== 'done') return state !== 'running';
  return changesOf(step).some(({ added, removed }) => added > 0 || removed > 0);
}

export function StepMark({ step }: { readonly step: Step }) {
  if (!hasMark(step)) return null;
  return (
    <FadeIn key={statusOf(step)} quick>
      <Mark step={step} />
    </FadeIn>
  );
}

const still = { role: 'none', tabIndex: -1, cursor: 'default', pressStyle: {} } as const;
const lights = {
  hoverStyle: { bg: '$wash' },
  pressStyle: { bg: '$washPress' },
} as const;

type FlatRowProps = Pick<
  ComponentProps<typeof Button>,
  'aria-label' | 'aria-expanded' | 'onPress'
> & {
  readonly sign: ReactNode;
  readonly end?: ReactNode;
  readonly children: ReactNode;
};

export function FlatRow({ sign, end, children, onPress, ...told }: FlatRowProps) {
  const isForFingers = useForFingers();
  const { isTouched, watches } = useTouched();
  return (
    <Button
      look="ghost"
      tag="button"
      height="auto"
      minH={isForFingers ? '$true' : '$6'}
      maxW="100%"
      self={isForFingers ? 'stretch' : 'flex-start'}
      px="$2"
      py={0}
      justify="flex-start"
      {...(onPress ? { ...lights, ...watches, ...told, onPress } : still)}
    >
      <XStack shrink={1} minW={0} items="center" gap="$2">
        {sign}
        <LineLight value={isTouched}>{children}</LineLight>
        {end ? <View shrink={0}>{end}</View> : null}
      </XStack>
    </Button>
  );
}

type FoldButtonProps = {
  readonly open: boolean | undefined;
  readonly sign: ReactNode;
  readonly onPress: () => void;
  readonly children: ReactNode;
};

export function FoldButton({ open, sign, onPress, children }: FoldButtonProps) {
  if (open === undefined) return <FlatRow sign={sign}>{children}</FlatRow>;
  return (
    <FlatRow
      sign={sign}
      end={<FoldArrow beside open={open} />}
      aria-expanded={open}
      onPress={onPress}
    >
      {children}
    </FlatRow>
  );
}

export function stepId(sessionId: string, step: Step): string {
  return `${sessionId}:${(firstEventOf(step)?.sequence ?? 0).toString()}`;
}

type StepRowProps = { readonly sessionId: string; readonly step: Step; readonly now: number };

export function StepRow({ sessionId, step, now }: StepRowProps) {
  const id = stepId(sessionId, step);
  const { open, toggle } = useStepOpen(id);
  return (
    <YStack>
      <FoldButton
        open={hasDetails(step) ? open : undefined}
        sign={<StateRing {...signOf(step)} cools />}
        onPress={toggle}
      >
        <TitleLine parts={titleParts(titleOf(step))} />
        <StepMark step={step} />
      </FoldButton>
      <Reveal open={open}>
        <StepDetails id={id} step={step} now={now} />
      </Reveal>
    </YStack>
  );
}
