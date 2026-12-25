import type { AgentSession } from '@tsynapse/api';
import { ChevronDown, ChevronUp } from '@tamagui/lucide-icons';
import { Button, motion, Reveal, Swap } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { Text, View, XStack, YStack } from 'tamagui';

import { helpersWork } from '../helpers/helper-words';
import { PlainText } from '../text/plain-text-view';

import { lastLines } from './last-lines';
import type { LiveBlocks, LiveState } from './live-blocks';
import type { LiveKind } from './live-frames';
import { Pulse } from './pulse';
import { useLiveText } from './use-live-text';

const lineHeight = 44;
const roomBelow = 100;
const shownLines = 6;
const calmBefore = 300;

type ActivityProps = {
  readonly state: AgentSession['state'];
  readonly helpers: number;
  readonly standsStill: boolean;
  readonly live: { readonly blocks: LiveBlocks; readonly state: LiveState };
};

function openBlock({ blocks }: LiveState, kind: LiveKind): string | undefined {
  return blocks.findLast((block) => block.kind === kind && !block.end)?.id;
}

function Line({ isShown, children }: { readonly isShown: boolean; readonly children: ReactNode }) {
  const isStill = useReducedMotion();
  return (
    <Animated.View
      aria-hidden={!isShown}
      pointerEvents={isShown ? 'auto' : 'none'}
      style={{
        height: lineHeight,
        justifyContent: 'center',
        opacity: isShown ? 1 : 0,
        transitionProperty: 'opacity',
        transitionDuration: isStill ? 0 : motion.standard,
        transitionDelay: isShown && !isStill ? calmBefore : 0,
      }}
    >
      {children}
    </Animated.View>
  );
}

function Caption({ children }: { readonly children: string }) {
  return (
    <XStack items="center" gap="$2" minH={lineHeight}>
      <Pulse />
      <Text fontSize="$2" color="$textMuted">
        {children}
      </Text>
    </XStack>
  );
}

type ThinkingProps = {
  readonly caption: string;
  readonly isOpen: boolean;
  readonly onPress: () => void;
};

function Thinking({ caption, isOpen, onPress }: ThinkingProps) {
  const Chevron = isOpen ? ChevronUp : ChevronDown;
  return (
    <Button
      look="ghost"
      self="flex-start"
      height={lineHeight}
      px="$2"
      ml="$-2"
      aria-expanded={isOpen}
      aria-label={isOpen ? 'Hide what the agent thinks' : 'Show what the agent thinks'}
      onPress={onPress}
    >
      <Caption>{caption}</Caption>
      <Chevron size={16} color="$textMuted" />
    </Button>
  );
}

type TextOfProps = { readonly blocks: LiveBlocks; readonly id: string };

function Thought({ blocks, id }: TextOfProps) {
  return (
    <YStack pl="$3" borderLeftWidth={2} borderColor="$borderStrong">
      <PlainText fontSize="$2" color="$textMuted">
        {useLiveText(blocks, id).trimEnd()}
      </PlainText>
    </YStack>
  );
}

function LastOutput({ blocks, id }: TextOfProps) {
  return (
    <YStack
      pl="$3"
      maxH={shownLines * 20}
      overflow="hidden"
      justify="flex-end"
      borderLeftWidth={2}
      borderColor="$infoBorder"
    >
      <PlainText code shrink={0} fontSize="$1" lineHeight={20} color="$textMuted">
        {lastLines(useLiveText(blocks, id), shownLines)}
      </PlainText>
    </YStack>
  );
}

function captionOf(doing: string | undefined, helpers: number): string {
  if (helpers === 0) return doing ?? '';
  return [doing, helpersWork(helpers)].filter(Boolean).join(' · ');
}

export function Activity({ state, helpers, standsStill, live }: ActivityProps) {
  const [isOpen, setIsOpen] = useState(false);
  const thinking = openBlock(live.state, 'thinking');
  const output = openBlock(live.state, 'output');
  const isWriting = openBlock(live.state, 'message') !== undefined;
  const works = state === 'starting' || state === 'working';
  const isShown = ((works && !isWriting) || helpers > 0) && !standsStill;
  const usual = state === 'starting' ? 'Starting' : 'Working';
  const caption = captionOf(works && !isWriting ? usual : undefined, helpers);
  return (
    <View pb={roomBelow}>
      <Line isShown={isShown}>
        <Swap at={thinking === undefined ? 'working' : 'thinking'}>
          {thinking === undefined ? (
            <Caption>{caption}</Caption>
          ) : (
            <Thinking
              caption={captionOf('Thinking', helpers)}
              isOpen={isOpen}
              onPress={() => setIsOpen(!isOpen)}
            />
          )}
        </Swap>
      </Line>
      <Reveal open={isOpen && thinking !== undefined} follows>
        {thinking === undefined ? null : <Thought blocks={live.blocks} id={thinking} />}
      </Reveal>
      <Reveal open={output !== undefined} follows>
        {output === undefined ? null : <LastOutput blocks={live.blocks} id={output} />}
      </Reveal>
    </View>
  );
}
