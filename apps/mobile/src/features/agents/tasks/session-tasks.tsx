import { Button, motion, Reveal, settle } from '@tsynapse/ui';
import type { AgentTask, AgentTasks } from '@tsynapse/api';
import { ChevronDown, ChevronUp, Circle, CircleCheck, CircleDot } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { ScrollView } from 'react-native';
import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';
import { Text, View, XStack, YStack } from 'tamagui';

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

function TaskBar({ tasks }: { readonly tasks: AgentTasks }) {
  const [open, setOpen] = useState(false);
  const { items = [], now = '' } = tasks;
  const Chevron = open ? ChevronUp : ChevronDown;
  const doing = revealHidden(now);
  const label = [open ? 'Hide the tasks' : 'Show the tasks', howFar(tasks), doing]
    .filter(Boolean)
    .join('. ');
  return (
    <YStack>
      <PageColumn kind="text" px={0}>
        <Button
          look="ghost"
          height="auto"
          minH={44}
          px="$4"
          justify="flex-start"
          aria-label={label}
          aria-expanded={open}
          onPress={() => setOpen(!open)}
        >
          <XStack flex={1} minW={0} items="center" gap="$3">
            <Text shrink={0} fontSize="$2" fontWeight="600">
              {howFar(tasks)}
            </Text>
            <Text flex={1} minW={0} text="left" fontSize="$2" color="$textMuted" numberOfLines={1}>
              {doing}
            </Text>
            <Chevron size={18} />
          </XStack>
        </Button>
        <Reveal open={open} follows>
          <ScrollView style={{ maxHeight: tallest }} nestedScrollEnabled>
            <YStack role="list" px="$4" pb="$3">
              {items.map((task, index) => (
                <TaskRow key={`${index.toString()} ${task.text}`} task={task} />
              ))}
            </YStack>
          </ScrollView>
        </Reveal>
      </PageColumn>
      <DoneLine tasks={tasks} />
    </YStack>
  );
}

export function SessionTasks({ tasks }: { readonly tasks: AgentTasks | undefined }) {
  return <Reveal open={tasks !== undefined}>{tasks ? <TaskBar tasks={tasks} /> : null}</Reveal>;
}
