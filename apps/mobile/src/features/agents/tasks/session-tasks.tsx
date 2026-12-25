import { Button, motion, Reveal, settle } from '@tsynapse/ui';
import type { AgentTask, AgentTasks } from '@tsynapse/api';
import { ChevronDown, ChevronUp, Circle, CircleCheck, CircleDot } from '@tamagui/lucide-icons';
import { useState } from 'react';
import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';
import { Text, View, XStack } from 'tamagui';

import { GivingWay } from '@/components/giving-way';
import { PageColumn } from '@/components/page-column';
import { reachable } from '@/components/reachable';

import { revealHidden } from '../text/plain-text';

import { howFar } from './task-words';

const tallest = 240;
const curve = cubicBezier(...settle);

const looks = {
  done: { icon: CircleCheck, word: 'Done', color: '$successText', text: '$textMuted' },
  working: { icon: CircleDot, word: 'Now', color: '$infoText', text: '$color' },
  pending: { icon: Circle, word: 'Later', color: '$textFaint', text: '$color' },
} as const satisfies Record<AgentTask['state'], object>;

function TaskRow({ task: { text, state } }: { readonly task: AgentTask }) {
  const { icon: Icon, word, color, text: textColor } = looks[state];
  const shown = revealHidden(text);
  return (
    <XStack {...reachable} role="listitem" aria-label={`${word}: ${shown}`} gap="$2.5" py="$1.5">
      <View pt={2}>
        <Icon size={16} color={color} />
      </View>
      <Text flex={1} minW={0} fontSize="$3" color={textColor}>
        {shown}
      </Text>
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
          <Text shrink={0} fontSize="$2" fontWeight="600">
            {howFar(tasks)}
          </Text>
          <Text
            grow={1}
            shrink={1}
            flexBasis={0}
            minW={0}
            text="left"
            fontSize="$2"
            color="$textMuted"
            numberOfLines={1}
          >
            {doing}
          </Text>
          <Chevron size={18} />
        </XStack>
      </Button>
    </PageColumn>
  );
}

function TaskList({ items }: { readonly items: readonly AgentTask[] }) {
  return (
    <PageColumn kind="text" role="list" pb="$3">
      {items.map((task, index) => (
        <TaskRow key={`${index.toString()} ${task.text}`} task={task} />
      ))}
    </PageColumn>
  );
}

export function SessionTasks({ tasks }: { readonly tasks: AgentTasks | undefined }) {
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
          <TaskList items={tasks?.items ?? []} />
        </Reveal>
      </GivingWay>
      <Reveal open={isShown}>{tasks ? <DoneLine tasks={tasks} /> : null}</Reveal>
    </>
  );
}
