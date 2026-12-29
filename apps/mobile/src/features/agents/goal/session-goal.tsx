import { t } from '@lingui/core/macro';
import { IconButton, Reveal, scale, Text } from '@tsynapse/ui';
import { FoldHead } from '@tsynapse/ui/show/fold';
import type { AgentSession } from '@tsynapse/api';
import { X } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { GivingWay } from '@/components/giving-way';
import { PageColumn } from '@/components/page-column';
import { revealHidden } from '@/components/plain-text';
import { showFailure } from '@/hub/show-failure';

import { useFoldingPart, useHoldsHead } from '../room/room-to-read';

import { useRemoveGoal } from './goal-queries';
import { goalState, hasEndedGoal, whatIsNext, type Goal } from './goal-words';

const tallest = scale.width.short;

type GoalProps = { readonly session: AgentSession; readonly goal: Goal };

function RemoveButton({ session, goal }: GoalProps) {
  const remove = useRemoveGoal(session.id);
  const isLeaving =
    remove.isSuccess &&
    remove.variables === goal.text &&
    session.state === 'working' &&
    !hasEndedGoal(goal);
  return (
    <IconButton
      label={isLeaving ? t`The goal is removed at the end of this turn` : t`Remove the goal`}
      icon={X}
      iconSize="$icon.standard"
      busy={remove.isPending || isLeaving}
      onPress={() =>
        remove.mutate(goal.text, {
          onError: (error) => showFailure(t`The goal was not removed`, error),
        })
      }
    />
  );
}

type GoalBarProps = GoalProps & { readonly open: boolean; readonly onToggle: () => void };

function GoalBar({ session, goal, open, onToggle }: GoalBarProps) {
  const text = revealHidden(goal.text);
  const state = goalState(goal);
  const action = open ? t`Hide the goal` : t`Show the goal`;
  return (
    <PageColumn kind="text" px="$2">
      <XStack items="center">
        <View flex={1} minW={0}>
          <FoldHead dense open={open} name={`${action}. ${state}: ${text}`} onToggle={onToggle}>
            <XStack items="center" gap="$3">
              <Text shrink={0} fontSize="$2" fontWeight="600">
                {state}
              </Text>
              <Text flex={1} minW={0} fontSize="$2" color="$textMuted" numberOfLines={1}>
                {text}
              </Text>
            </XStack>
          </FoldHead>
        </View>
        <RemoveButton session={session} goal={goal} />
      </XStack>
    </PageColumn>
  );
}

function WholeGoal({ session, goal }: GoalProps) {
  const next = whatIsNext(goal, session.state === 'working');
  return (
    <PageColumn kind="text" pb="$3">
      <YStack gap="$2">
        <Text fontSize="$3">{revealHidden(goal.text)}</Text>
        {goal.reason ? (
          <Text fontSize="$2" color="$textMuted">
            {t`Last check: ${revealHidden(goal.reason)}`}
          </Text>
        ) : null}
        {next ? (
          <Text fontSize="$2" color="$textMuted">
            {next}
          </Text>
        ) : null}
      </YStack>
    </PageColumn>
  );
}

export function SessionGoal({ session }: { readonly session: AgentSession }) {
  const { goal } = session;
  const [open, setOpen] = useState(false);
  if (open && !goal) setOpen(false);
  const { isShown, onLayout } = useFoldingPart('goal', goal !== undefined);
  useHoldsHead('goal', open);
  return (
    <>
      <Reveal open={isShown}>
        {goal ? (
          <View onLayout={onLayout}>
            <GoalBar session={session} goal={goal} open={open} onToggle={() => setOpen(!open)} />
          </View>
        ) : null}
      </Reveal>
      <GivingWay when="late" tallest={tallest}>
        <Reveal open={isShown && open} follows>
          {goal ? <WholeGoal session={session} goal={goal} /> : null}
        </Reveal>
      </GivingWay>
    </>
  );
}
