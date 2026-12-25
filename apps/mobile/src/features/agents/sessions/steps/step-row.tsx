import {
  Bot,
  ChevronDown,
  ChevronUp,
  CircleAlert,
  FilePenLine,
  FileText,
  Globe,
  Search,
  SquareTerminal,
  Wrench,
} from '@tamagui/lucide-icons';
import { Button, FadeIn, Reveal } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { Platform } from 'react-native';
import { Spinner, Text, View, XStack, YStack } from 'tamagui';

import { codeStyle } from '../../text/monospace';
import { revealHidden } from '../../text/plain-text';
import { useUnfoldedStore } from '../../text/unfolded-store';

import { LineCounts } from './diff-view';
import { changesOf, describe, firstEventOf, statusOf, type Step } from './step';
import type { StepAction } from './step-actions';
import { hasDetails, StepDetails } from './step-details';
import { titleOf, type StepTitle } from './words';

const icons = {
  run: SquareTerminal,
  read: FileText,
  edit: FilePenLine,
  search: Search,
  fetch: Globe,
  task: Bot,
  other: Wrench,
} as const satisfies Record<StepAction, unknown>;

export function FailedMark({ children }: { readonly children: string }) {
  return (
    <XStack items="center" gap="$1">
      <CircleAlert size={14} color="$dangerText" />
      <Text fontSize="$1" fontWeight="600" color="$dangerText">
        {children}
      </Text>
    </XStack>
  );
}

function StepMark({ step }: { readonly step: Step }) {
  switch (statusOf(step)) {
    case 'running':
      return <Spinner size="small" color="$textMuted" aria-label="Still running" />;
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

const staysOnOneLine = Platform.OS === 'web' ? ({ whiteSpace: 'inherit' } as const) : {};

type TitleTextProps = StepTitle & { readonly small?: boolean };

export function TitleText({ word, about, isCode, small = false }: TitleTextProps) {
  const size = small ? '$1' : '$2';
  return (
    <Text flex={1} minW={0} text="left" fontSize={size} color="$textMuted" numberOfLines={1}>
      {word}{' '}
      <Text
        color="$color"
        {...staysOnOneLine}
        {...(isCode ? { style: codeStyle, fontSize: '$1' } : { fontSize: size })}
      >
        {revealHidden(about)}
      </Text>
    </Text>
  );
}

type FoldButtonProps = {
  readonly open: boolean | undefined;
  readonly icon: ReactNode;
  readonly onPress: () => void;
  readonly children: ReactNode;
};

export function FoldButton({ open, icon, onPress, children }: FoldButtonProps) {
  const Chevron = open ? ChevronUp : ChevronDown;
  const inside = (
    <XStack flex={1} minW={0} items="center" gap="$2">
      {icon}
      {children}
      <View width={16}>{open === undefined ? null : <Chevron size={16} color="$textMuted" />}</View>
    </XStack>
  );
  if (open === undefined) {
    return (
      <XStack minH={44} px="$2">
        {inside}
      </XStack>
    );
  }
  return (
    <Button
      look="ghost"
      height="auto"
      minH={44}
      px="$2"
      py="$1"
      justify="flex-start"
      aria-expanded={open}
      onPress={onPress}
    >
      {inside}
    </Button>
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
  const Icon = icons[describe(step).action];
  return (
    <YStack>
      <FoldButton
        open={hasDetails(step) ? open : undefined}
        icon={<Icon size={16} color="$textMuted" />}
        onPress={() => toggle(id)}
      >
        <TitleText {...titleOf(step)} />
        <FadeIn key={statusOf(step)} quick>
          <StepMark step={step} />
        </FadeIn>
      </FoldButton>
      <Reveal open={open}>
        <StepDetails id={id} step={step} now={now} />
      </Reveal>
    </YStack>
  );
}
