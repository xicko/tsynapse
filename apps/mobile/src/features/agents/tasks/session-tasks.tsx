import { Button, motion, Reveal, RollingText, settle, StateRing } from '@tsynapse/ui';
import type { AgentTask, AgentTasks } from '@tsynapse/api';
import { ChevronDown, ChevronUp } from '@tamagui/lucide-icons';
import { useState } from 'react';
import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';
import { Text, View, XStack } from 'tamagui';

import { GivingWay } from '@/components/giving-way';
import { PageColumn } from '@/components/page-column';
import { reachable } from '@/components/reachable';

import { revealHidden } from '../text/plain-text';

import { howFar } from './task-words';

const tallest = 240;
const doneOpacity = 0.72;
const curve = cubicBezier(...settle);

const looks = {
  done: { sign: 'done', word: 'Done' },
  working: { sign: 'working', word: 'Now' },
  pending: { sign: 'waiting', word: 'Later' },
} as const satisfies Record<AgentTask['state'], object>;

type TaskRowProps = { readonly task: AgentTask; readonly rests: boolean };

function TaskRow({ task: { text, state }, rests }: TaskRowProps) {
  const isCalm = useReducedMotion();
  const { sign, word } = looks[state];
  const shown = revealHidden(text);
  return (
    <XStack {...reachable} role="listitem" aria-label={`${word}: ${shown}`} gap="$2.5" py="$1.5">
      <View pt={2}>
        <StateRing state={sign} rests={rests} />
      </View>
      <Animated.View
        style={{
          flex: 1,
          minWidth: 0,
          opacity: state === 'done' ? doneOpacity : 1,
          transitionProperty: 'opacity',
          transitionDuration: isCalm ? 0 : motion.relaxed,
          transitionTimingFunction: curve,
        }}
      >
        <Text fontSize="$3">{shown}</Text>
      </Animated.View>
    </XStack>
  );
}

function DoneLine({ tasks: { done, total } }: { readonly tasks: AgentTasks }) {
  const isCalm = useReducedMotion();
  const moves = {
    transitionProperty: 'width',
    transitionDuration: motion.standard,
    transitionTimingFunction: curve,
  } as const;
  return (
    <View height={2} bg="$borderColor">
      <Animated.View
        style={[{ width: `${(done * 100) / Math.max(total, 1)}%` }, isCalm ? undefined : moves]}
      >
        <View height={2} bg="$success" />
      </Animated.View>
    </View>
  );
}

type TaskBarProps = {
  readonly tasks: AgentTasks;
  readonly open: boolean;
  readonly onToggle: () => void;
};

function TaskBar({ tasks, open, onToggle }: TaskBarProps) {
  const Chevron = open ? ChevronUp : ChevronDown;
  const doing = revealHidden(tasks.now ?? '');
  const label = [open ? 'Hide the tasks' : 'Show the tasks', howFar(tasks), doing]
    .filter(Boolean)
    .join('. ');
  return (
    <PageColumn kind="text" px={0}>
      <Button
        look="ghost"
        height="auto"
        minH={44}
        px="$4"
        justify="flex-start"
        aria-label={label}
        aria-expanded={open}
        onPress={onToggle}
      >
        <XStack flex={1} minW={0} items="center" gap="$3">
          <View shrink={0}>
            <RollingText
              fontSize="$2"
              fontWeight="600"
              parts={howFar(tasks)}
              widest={howFar({ ...tasks, done: tasks.total })}
            />
          </View>
          <View flex={1} minW={0}>
            <RollingText by="phrases" text="left" fontSize="$2" color="$textMuted" parts={doing} />
          </View>
          <Chevron size={18} />
        </XStack>
      </Button>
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

type SessionTasksProps = { readonly tasks: AgentTasks | undefined; readonly rests: boolean };

export function SessionTasks({ tasks, rests }: SessionTasksProps) {
  const [open, setOpen] = useState(false);
  if (open && !tasks) setOpen(false);
  const isShown = tasks !== undefined;
  return (
    <>
      <Reveal open={isShown}>
        {tasks ? <TaskBar tasks={tasks} open={open} onToggle={() => setOpen(!open)} /> : null}
      </Reveal>
      <GivingWay tallest={tallest}>
        <Reveal open={isShown && open} follows>
          <TaskList items={tasks?.items ?? []} rests={rests} />
        </Reveal>
      </GivingWay>
      <Reveal open={isShown}>{tasks ? <DoneLine tasks={tasks} /> : null}</Reveal>
    </>
  );
}
