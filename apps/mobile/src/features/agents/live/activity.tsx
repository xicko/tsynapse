import { t } from '@lingui/core/macro';
import {
  Button,
  FadeIn,
  motion,
  RestsWhen,
  Reveal,
  RollingText,
  scale,
  StateRing,
} from '@tsynapse/ui';
import { FoldArrow } from '@tsynapse/ui/show/fold';
import { useState } from 'react';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { View, XStack, YStack } from 'tamagui';

import { useIsCramped } from '../room-for-field';
import { useShownWorkStore, type ShownWork } from '../shown/shown-work';
import { PlainText } from '../text/plain-text-view';

import { lastLines } from './last-lines';
import type { LiveBlocks, LiveState } from './live-blocks';
import { useLiveText } from './use-live-text';
import { openBlock, useWork, type Work, type WorkOptions } from './use-work';

const lineHeight = scale.size.true;
const leastBelow = scale.space[3];
const roomBelow = scale.size[11];
const shownLines = 6;
const calmBefore = 300;

type ThoughtsProps = { readonly isOpen: boolean; readonly onPress: () => void };

function ThoughtsButton({ isOpen, onPress }: ThoughtsProps) {
  return (
    <Button
      look="ghost"
      position="absolute"
      inset={0}
      height={lineHeight}
      aria-expanded={isOpen}
      aria-label={isOpen ? t`Hide what the agent thinks` : t`Show what the agent thinks`}
      onPress={onPress}
    />
  );
}

type LineProps = { readonly work: Work; readonly thoughts: ThoughtsProps | undefined };

function Line({ work: { sign, caption, isShown }, thoughts }: LineProps) {
  const isStill = useReducedMotion();
  return (
    <Animated.View
      aria-hidden={!isShown}
      pointerEvents={isShown ? 'auto' : 'none'}
      style={{
        height: lineHeight,
        opacity: isShown ? 1 : 0,
        transitionProperty: 'opacity',
        transitionDuration: isStill ? 0 : motion.standard,
        transitionDelay: isShown && !isStill ? calmBefore : 0,
      }}
    >
      <RestsWhen resting={!isShown}>
        <View>
          {thoughts ? <ThoughtsButton {...thoughts} /> : null}
          <XStack
            height={lineHeight}
            px="$2"
            items="center"
            gap="$2"
            borderWidth="$line.hairline"
            borderColor="transparent"
            pointerEvents="none"
          >
            <StateRing state={sign} />
            <View flex={1} minW={0} aria-live={sign === 'working' ? 'off' : 'polite'}>
              <RollingText by="phrases" fontSize="$2" color="$textMuted" parts={caption} />
            </View>
            {thoughts ? (
              <FadeIn>
                <FoldArrow open={thoughts.isOpen} />
              </FadeIn>
            ) : null}
          </XStack>
        </View>
      </RestsWhen>
    </Animated.View>
  );
}

type TextOfProps = { readonly blocks: LiveBlocks; readonly id: string };

function Thought({ blocks, id }: TextOfProps) {
  return (
    <YStack pl="$3" borderLeftWidth="$line.strong" borderColor="$borderStrong">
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
      maxH={shownLines * scale.lineHeight[2]}
      overflow="hidden"
      justify="flex-end"
      borderLeftWidth="$line.strong"
      borderColor="$infoBorder"
    >
      <PlainText code shrink={0} fontSize="$1" lineHeight="$2" color="$textMuted">
        {lastLines(useLiveText(blocks, id), shownLines)}
      </PlainText>
    </YStack>
  );
}

type ActivityProps = Omit<WorkOptions, 'live'> & {
  readonly live: { readonly blocks: LiveBlocks; readonly state: LiveState };
};

export function Activity({ live, ...options }: ActivityProps) {
  const shown = useShownWorkStore((state) => state.shown);
  const [turned, setTurned] = useState<{ readonly in: ShownWork; readonly isOpen: boolean }>();
  const isOpen = turned?.in === shown ? turned.isOpen : shown === 'everything';
  const work = useWork({ ...options, live: live.state });
  const thinking = openBlock(live.state, 'thinking');
  const output = shown === 'answers' ? undefined : openBlock(live.state, 'output');
  const isCramped = useIsCramped();
  return (
    <View pb={leastBelow}>
      <View mx="$-2">
        <Reveal open={work.isShown || !isCramped} follows>
          <Line
            work={work}
            thoughts={
              thinking === undefined
                ? undefined
                : { isOpen, onPress: () => setTurned({ in: shown, isOpen: !isOpen }) }
            }
          />
        </Reveal>
      </View>
      <Reveal open={isOpen && thinking !== undefined} follows>
        {thinking === undefined ? null : <Thought blocks={live.blocks} id={thinking} />}
      </Reveal>
      <Reveal open={output !== undefined} follows>
        {output === undefined ? null : <LastOutput blocks={live.blocks} id={output} />}
      </Reveal>
      <Reveal open={!isCramped} follows>
        <View height={roomBelow} />
      </Reveal>
    </View>
  );
}
