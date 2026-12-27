import { t } from '@lingui/core/macro';
import type { AgentOpinion } from '@tsynapse/api';
import { ArrowUpRight, ChevronDown, ChevronRight, ChevronUp } from '@tamagui/lucide-icons';
import { Button, oneLineOrTwo, Reveal, scale, StateRing, Text } from '@tsynapse/ui';
import { useMemo } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { openSession } from '../open-agent';
import { Blocks } from '../text/answer/answer-blocks';
import { CopyAndQuote } from '../text/answer/copy-and-quote';
import { parseBlocks } from '../text/markdown/parse-blocks';
import { useUnfoldedStore } from '../text/unfolded-store';

import { opinionInShort, opinionTitle } from './opinion-words';

type OpinionRowProps = { readonly opinion: AgentOpinion };

function Opinion({ opinion: { sessionId, text = '' } }: OpinionRowProps) {
  const blocks = useMemo(() => parseBlocks(text), [text]);
  return (
    <YStack
      gap="$3"
      mt="$2"
      pl="$3"
      minW={0}
      borderLeftWidth="$line.strong"
      borderColor="$borderColor"
    >
      <Blocks blocks={blocks} />
      <XStack flexWrap="wrap" gap="$2">
        <CopyAndQuote text={text} what="opinion" />
        <Button
          look="outline"
          icon={ArrowUpRight}
          color="$textMuted"
          onPress={() => openSession(sessionId)}
        >
          {t`Open its session`}
        </Button>
      </XStack>
    </YStack>
  );
}

function OpinionRow({ opinion }: OpinionRowProps) {
  const { sessionId, state } = opinion;
  const isDone = state === 'done';
  const isOpen = useUnfoldedStore(({ unfolded }) => unfolded.has(sessionId)) && isDone;
  const toggle = useUnfoldedStore((store) => store.toggle);
  const title = opinionTitle(opinion);
  const short = opinionInShort(opinion);
  const Chevron = isOpen ? ChevronUp : isDone ? ChevronDown : ChevronRight;
  return (
    <YStack minW={0}>
      <Button
        look="ghost"
        height="auto"
        minH="$true"
        mx="$-2"
        px="$2"
        py="$2"
        justify="flex-start"
        aria-label={[title, isOpen ? '' : short].filter(Boolean).join('. ')}
        {...(isDone ? { 'aria-expanded': isOpen } : {})}
        onPress={() => (isDone ? toggle(sessionId) : openSession(sessionId))}
      >
        <XStack flex={1} minW={0} items="center" gap="$2">
          <View width="$4">
            <StateRing state={state} cools />
          </View>
          <YStack flex={1} minW={0}>
            <Text text="left" fontSize="$2" color="$color" numberOfLines={oneLineOrTwo()}>
              {title}
            </Text>
            <Reveal open={short !== '' && !isOpen}>
              <Text text="left" fontSize="$2" color="$textMuted" numberOfLines={isDone ? 1 : 3}>
                {short}
              </Text>
            </Reveal>
          </YStack>
          <View shrink={0}>
            <Chevron size={scale.icon.small} color="$textMuted" />
          </View>
        </XStack>
      </Button>
      <Reveal open={isOpen}>{isOpen ? <Opinion opinion={opinion} /> : null}</Reveal>
    </YStack>
  );
}

export function OpinionsMade({ made }: { readonly made: readonly AgentOpinion[] }) {
  return (
    <Reveal open={made.length > 0} inGap="$3">
      <YStack>
        {made.map((opinion) => (
          <OpinionRow key={opinion.sessionId} opinion={opinion} />
        ))}
      </YStack>
    </Reveal>
  );
}
