import { t } from '@lingui/core/macro';
import {
  faded,
  motion,
  ProgressBar,
  readAsOne,
  Reveal,
  RollingText,
  scale,
  settleCurve,
  StateRing,
  Text,
} from '@tsynapse/ui';
import { FoldHead } from '@tsynapse/ui/show/fold';
import type { AgentTask, AgentTasks } from '@tsynapse/api';
import { useState } from 'react';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { View, XStack } from 'tamagui';

import { GivingWay } from '@/components/giving-way';
import { PageColumn } from '@/components/page-column';
import { revealHidden } from '@/components/plain-text';

import { useFoldingPart, useHoldsHead } from '../room/room-to-read';

import { howFar } from './task-words';

const tallest = scale.width.short;

const looks = {
  done: { sign: 'done', word: t`Done` },
  working: { sign: 'working', word: t`Now` },
  pending: { sign: 'waiting', word: t`Later` },
} as const satisfies Record<AgentTask['state'], object>;

type TaskRowProps = { readonly task: AgentTask; readonly rests: boolean };

function TaskRow({ task: { text, state }, rests }: TaskRowProps) {
  const isCalm = useReducedMotion();
  const { sign, word } = looks[state];
  const shown = revealHidden(text);
  return (
    <XStack {...readAsOne} role="listitem" aria-label={`${word}: ${shown}`} gap="$2.5" py="$1.5">
      <View pt="$0.5">
        <StateRing state={sign} rests={rests} />
      </View>
      <Animated.View
        style={{
          flex: 1,
          minWidth: 0,
          opacity: state === 'done' ? faded.past : 1,
          transitionProperty: 'opacity',
          transitionDuration: isCalm ? 0 : motion.relaxed,
          transitionTimingFunction: settleCurve,
        }}
      >
        <Text fontSize="$3">{shown}</Text>
      </Animated.View>
    </XStack>
  );
}

function DoneLine({ tasks: { done, total } }: { readonly tasks: AgentTasks }) {
  return <ProgressBar percent={(done * 100) / Math.max(total, 1)} tone="success" thin />;
}

type TaskBarProps = {
  readonly tasks: AgentTasks;
  readonly open: boolean;
  readonly onToggle: () => void;
};

function TaskBar({ tasks, open, onToggle }: TaskBarProps) {
  const doing = revealHidden(tasks.now ?? '');
  const label = [open ? t`Hide the tasks` : t`Show the tasks`, howFar(tasks), doing]
    .filter(Boolean)
    .join('. ');
  return (
    <PageColumn kind="text" px="$2">
      <FoldHead dense open={open} name={label} onToggle={onToggle}>
        <XStack items="center" gap="$3">
          <View shrink={0}>
            <RollingText
              fontSize="$2"
              fontWeight="600"
              parts={howFar(tasks)}
              widest={howFar({ ...tasks, done: tasks.total })}
            />
          </View>
          <View flex={1} minW={0}>
            <RollingText by="phrases" fontSize="$2" color="$textMuted" parts={doing} />
          </View>
        </XStack>
      </FoldHead>
    </PageColumn>
  );
}

type TaskListProps = { readonly items: readonly AgentTask[]; readonly rests: boolean };

function TaskList({ items, rests }: TaskListProps) {
  return (
    <PageColumn kind="text" role="list" pb="$3">
      {items.map((task, index) => (
        <TaskRow key={`${index.toString()} ${task.text}`} task={task} rests={rests} />
      ))}
    </PageColumn>
  );
}

type SessionTasksProps = {
  readonly tasks: AgentTasks | undefined;
  readonly rests: boolean;
  readonly inDetails?: boolean;
};

export function SessionTasks({ tasks, rests, inDetails = false }: SessionTasksProps) {
  const [open, setOpen] = useState(false);
  if (open && !tasks) setOpen(false);
  const { isShown, onLayout } = useFoldingPart('tasks', tasks !== undefined);
  useHoldsHead('list of tasks', open);
  return (
    <>
      <Reveal open={isShown}>
        {tasks ? (
          <View onLayout={onLayout}>
            <TaskBar tasks={tasks} open={open} onToggle={() => setOpen(!open)} />
          </View>
        ) : null}
      </Reveal>
      <GivingWay when="late" tallest={tallest}>
        <Reveal open={isShown && open} follows>
          <TaskList items={tasks?.items ?? []} rests={rests} />
        </Reveal>
      </GivingWay>
      <Reveal open={tasks !== undefined && !inDetails}>
        {tasks ? <DoneLine tasks={tasks} /> : null}
      </Reveal>
    </>
  );
}
