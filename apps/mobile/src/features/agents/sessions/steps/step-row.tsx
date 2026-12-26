import { ChevronDown, ChevronUp } from '@tamagui/lucide-icons';
import { Button, FadeIn, Reveal, StateRing } from '@tsynapse/ui';
import type { ComponentProps, ReactNode } from 'react';
import { Text, View, XStack, YStack } from 'tamagui';

import { useUnfoldedStore } from '../../text/unfolded-store';

import { LineCounts } from './diff-view';
import { changesOf, firstEventOf, statusOf, type Step } from './step';
import { hasDetails, StepDetails } from './step-details';
import { signOf } from './step-sign';
import { TitleLine, titleParts } from './step-title';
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
          Waits for you
        </Text>
      );
    case 'failed':
      return <FailedMark>Failed</FailedMark>;
    case 'unknown':
      return (
        <Text fontSize="$1" color="$textMuted">
          No result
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

export function StepMark({ step }: { readonly step: Step }) {
  return (
    <FadeIn key={statusOf(step)} quick>
      <Mark step={step} />
    </FadeIn>
  );
}

const still = { role: 'none', tabIndex: -1, cursor: 'default', pressStyle: {} } as const;

type FlatRowProps = Pick<
  ComponentProps<typeof Button>,
  'aria-label' | 'aria-expanded' | 'onPress'
> & {
  readonly sign: ReactNode;
  readonly end?: ReactNode;
  readonly children: ReactNode;
};

export function FlatRow({ sign, end, children, onPress, ...told }: FlatRowProps) {
  return (
    <Button
      look="ghost"
      tag="button"
      height="auto"
      minH={44}
      px="$2"
      py={0}
      justify="flex-start"
      {...(onPress ? { ...told, onPress } : still)}
    >
      <XStack flex={1} minW={0} items="center" gap="$2">
        {sign}
        {children}
        <View width={16}>{end}</View>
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
  const Chevron = open ? ChevronUp : ChevronDown;
  return (
    <FlatRow
      sign={sign}
      end={<Chevron size={16} color="$textMuted" />}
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
  const open = useUnfoldedStore((state) => state.unfolded.has(id));
  const toggle = useUnfoldedStore((state) => state.toggle);
  return (
    <YStack>
      <FoldButton
        open={hasDetails(step) ? open : undefined}
        sign={<StateRing {...signOf(step)} cools />}
        onPress={() => toggle(id)}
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
