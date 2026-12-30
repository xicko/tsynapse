import { t } from '@lingui/core/macro';
import {
  Button,
  FadeIn,
  Reveal,
  Text,
  useForFingers,
  useQuietSizes,
  useTouched,
} from '@tsynapse/ui';
import { FoldArrow } from '@tsynapse/ui/show/fold';
import type { ComponentProps, ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';

import { useStepOpen } from '../../shown/use-step-open';

import { countsInWords, LineCounts } from './diff-view';
import { changesOf, firstEventOf, statusOf, type Step } from './step';
import { hasDetails, StepDetails } from './step-details';
import { EntrySign } from './step-picture';
import { signOf } from './step-sign';
import { CodeLine, LineIs, TitleLine, titleParts, type LineKind } from './step-title';
import { titleOf } from './words';

export function FailedMark({ children }: { readonly children: string }) {
  return (
    <Text shrink={0} fontSize="$1" fontWeight="600" color="$dangerText">
      {children}
    </Text>
  );
}

const stateWords = {
  running: undefined,
  waiting: t`Waits for you`,
  failed: t`Failed`,
  unknown: t`No result`,
  done: undefined,
} as const;

const colors = { waiting: '$warningText', failed: '$dangerText', unknown: '$textMuted' } as const;

export function StepMark({ step }: { readonly step: Step }) {
  const status = statusOf(step);
  const words = stateWords[status];
  if (words === undefined || status === 'running' || status === 'done') return null;
  return (
    <FadeIn key={status} quick>
      <Text
        shrink={0}
        fontSize="$1"
        fontWeight={status === 'unknown' ? '400' : '600'}
        color={colors[status]}
      >
        {words}
      </Text>
    </FadeIn>
  );
}

const linesOf = (step: Step) => {
  const changes = statusOf(step) === 'done' ? changesOf(step) : [];
  return {
    added: changes.reduce((sum, change) => sum + change.added, 0),
    removed: changes.reduce((sum, change) => sum + change.removed, 0),
  };
};

const still = { role: 'none', tabIndex: -1, cursor: 'default', pressStyle: {} } as const;
const lights = {
  hoverStyle: { bg: '$wash' },
  pressStyle: { bg: '$washStrong' },
} as const;

type FlatRowProps = Pick<
  ComponentProps<typeof Button>,
  'aria-label' | 'aria-expanded' | 'onPress'
> & {
  readonly kind?: LineKind;
  readonly sign: ReactNode;
  readonly end?: ReactNode;
  readonly children: ReactNode;
};

export function FlatRow({ kind = 'line', sign, end, children, onPress, ...told }: FlatRowProps) {
  const isForFingers = useForFingers();
  const { height, round } = useQuietSizes();
  const { isTouched, watches } = useTouched();
  const ofAMouse = kind === 'line' ? height : '$5';
  return (
    <Button
      look="ghost"
      tag="button"
      height="auto"
      minH={isForFingers ? '$true' : ofAMouse}
      maxW="100%"
      self={isForFingers ? 'stretch' : 'flex-start'}
      px="$1.5"
      py={0}
      rounded={round}
      justify="flex-start"
      {...(onPress ? { ...lights, ...watches, ...told, onPress } : still)}
    >
      <LineIs value={{ kind, isLit: isTouched }}>
        <XStack shrink={1} minW={0} items="center" gap="$2">
          {sign}
          {children}
          {end ? <View shrink={0}>{end}</View> : null}
        </XStack>
      </LineIs>
    </Button>
  );
}

type FoldButtonProps = Pick<FlatRowProps, 'kind' | 'sign' | 'children' | 'aria-label'> & {
  readonly open: boolean | undefined;
  readonly onPress: () => void;
};

export function FoldButton({ open, onPress, children, ...row }: FoldButtonProps) {
  if (open === undefined) return <FlatRow {...row}>{children}</FlatRow>;
  return (
    <FlatRow {...row} end={<FoldArrow beside open={open} />} aria-expanded={open} onPress={onPress}>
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
  const title = titleOf(step);
  const { say, about, isCode } = title;
  const lines = linesOf(step);
  const label = [say(revealHidden(about)), stateWords[statusOf(step)], countsInWords(lines)];
  return (
    <YStack>
      <FoldButton
        kind="entry"
        open={hasDetails(step) ? open : undefined}
        sign={<EntrySign sign={signOf(step)} />}
        aria-label={label.filter(Boolean).join(', ')}
        onPress={toggle}
      >
        {isCode && about ? <CodeLine>{about}</CodeLine> : <TitleLine parts={titleParts(title)} />}
        <StepMark step={step} />
        {lines.added + lines.removed > 0 ? <LineCounts {...lines} /> : null}
      </FoldButton>
      <Reveal open={open}>
        <StepDetails id={id} step={step} now={now} isEntry />
      </Reveal>
    </YStack>
  );
}
