import { t } from '@lingui/core/macro';
import {
  Button,
  FadeIn,
  motion,
  RestsWhen,
  Reveal,
  RollingText,
  scale,
  useQuietSizes,
} from '@tsynapse/ui';
import { FoldArrow } from '@tsynapse/ui/show/fold';
import { useState } from 'react';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { View, XStack, YStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';
import { PageIsShown } from '@/events/shown-age';

import { roomAtTheEnd, useIsCramped } from '../room/room-to-read';
import { useShownWorkStore, type ShownWork } from '../shown/shown-work';

import { lastLines } from './last-lines';
import type { LiveBlocks, LiveState } from './live-blocks';
import { LiveSign } from './live-sign';
import { SoFar } from './so-far';
import { useLiveText } from './use-live-text';
import { openBlock, useWork, type Work, type WorkOptions } from './use-work';

const lineHeight = scale.size.true;
const leastBelow = scale.space[3];
const shownLines = 6;
const calmBefore = 300;

type ThoughtsProps = { readonly isOpen: boolean; readonly onPress: () => void };

function ThoughtsButton({ isOpen, onPress }: ThoughtsProps) {
  return (
    <Button
      look="plain"
      position="absolute"
      inset={0}
      height={lineHeight}
      rounded={useQuietSizes().round}
      aria-expanded={isOpen}
      aria-label={isOpen ? t`Hide what the agent thinks` : t`Show what the agent thinks`}
      onPress={onPress}
    />
  );
}

type LineProps = {
  readonly nodeId: string;
  readonly work: Work;
  readonly thoughts: ThoughtsProps | undefined;
  readonly isSeen: boolean;
};

function Line({ nodeId, work, thoughts, isSeen }: LineProps) {
  const { sign, caption, isShown, since } = work;
  const { stepLetters } = useQuietSizes();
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
            gap="$2.5"
            borderWidth="$line.hairline"
            borderColor="transparent"
            pointerEvents="none"
          >
            <LiveSign nodeId={nodeId} sign={sign} />
            <XStack shrink={1} minW={0} aria-live={sign === 'working' ? 'off' : 'polite'}>
              <RollingText by="phrases" fontSize={stepLetters} color="$textMuted" parts={caption} />
              <PageIsShown value={isSeen && isShown}>
                {since ? <SoFar since={since} /> : null}
              </PageIsShown>
            </XStack>
            {thoughts ? (
              <FadeIn>
                <FoldArrow beside open={thoughts.isOpen} />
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
  readonly isSeen: boolean;
};

export function Activity({ live, isSeen, ...options }: ActivityProps) {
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
            nodeId={options.session.nodeId}
            work={work}
            isSeen={isSeen}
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
        <View testID="room at the end" height={roomAtTheEnd} />
      </Reveal>
    </View>
  );
}
