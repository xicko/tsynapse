import { t } from '@lingui/core/macro';
import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { ArrowUpRight } from '@tamagui/lucide-icons';
import { endGoesBelow, oneOff, QuietButton, Reveal, StateRing, Swap, Text } from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { View, XStack, YStack } from 'tamagui';

import { AnswerButton } from '@/components/answer-button';
import { PlainText } from '@/components/plain-text-view';

import { DangerLine } from '../dangers/danger-notice';
import { openApproval } from '../open-agent';

import { actions } from './approval-card';
import { wasAnsweredBefore } from './approval-queries';
import { askedInWords, isAnsweredHere } from './asked-here';
import { useAskedWords } from './asked-words';
import { CardWords, useCardWords } from './card-words';
import { outcomeInShort, signOfOutcome } from './decided';
import { AllowButton, DenyButton, Refusal, WhatHoldsItUp } from './decision-buttons';
import { FailedAnswer } from './failed-answer';
import { TimeLeft } from './time-left';
import { useDecision, type RequestDecision } from './use-decision';

const roomForWords = oneOff(300, 'with less room the answers go below the words');
const roomForAnswer = oneOff(96, 'the answers keep their place when the last one changes');

function StateOf({ approval }: { readonly approval: AgentApproval }) {
  const outcome = outcomeInShort(approval);
  if (outcome === undefined) return <TimeLeft until={approval.expiresAt} />;
  return (
    <XStack items="center" gap="$1.5">
      <StateRing {...signOfOutcome(approval)} draws />
      <Text fontSize="$2" fontWeight="600" color="$color">
        {outcome}
      </Text>
    </XStack>
  );
}

type PartProps = {
  readonly approval: AgentApproval;
  readonly decision: RequestDecision;
  readonly words: ReturnType<typeof useCardWords>;
};

function Yes({ approval, decision, words }: PartProps) {
  if (!isAnsweredHere(approval)) {
    return (
      <AnswerButton look="primary" onPress={() => openApproval(approval.id)}>
        {actions.permission}
      </AnswerButton>
    );
  }
  if (!decision.approvers && words.isCut && !words.isOpen && !words.wasRead) {
    return (
      <AnswerButton key="show all" look="soft" onPress={words.toggle}>
        {t`Show all`}
      </AnswerButton>
    );
  }
  return <AllowButton short decision={decision} />;
}

function Answers({ approval, decision, words }: PartProps) {
  const { isOpen, toggle } = words;
  return (
    <XStack grow={1} shrink={0} maxW="100%" self="flex-end" items="center" justify="space-between">
      {isAnsweredHere(approval) ? (
        <View ml="$-2">
          <ShowMore iconOnly open={isOpen} onPress={toggle} />
        </View>
      ) : (
        <View />
      )}
      <XStack
        testID="what to do"
        shrink={1}
        flexWrap="wrap"
        items="center"
        justify="flex-end"
        gap="$2"
      >
        <DenyButton short decision={decision} />
        <View minW={roomForAnswer} maxW="100%">
          <Yes approval={approval} decision={decision} words={words} />
        </View>
      </XStack>
    </XStack>
  );
}

function More({
  approval,
  decision,
  place,
}: Omit<PartProps, 'words'> & { readonly place: string }) {
  const { always, approvers, mayAllow, isPending } = decision;
  return (
    <YStack pt="$1" gap="$1">
      <PlainText fontSize="$1" color="$textMuted">
        {place}
      </PlainText>
      <XStack flexWrap="wrap" items="center" justify="space-between" gap="$2">
        <QuietButton mx="$-2" icon={ArrowUpRight} onPress={() => openApproval(approval.id)}>
          {t`Open the request`}
        </QuietButton>
        {always && !approvers ? (
          <AnswerButton
            key={mayAllow ? 'always' : 'always later'}
            look="soft"
            disabled={isPending || !mayAllow}
            onPress={always}
          >
            {t`Always…`}
          </AnswerButton>
        ) : null}
      </XStack>
    </YStack>
  );
}

type AnswerCardProps = {
  readonly approval: AgentApproval;
  readonly session: AgentSession;
  readonly isElsewhere: boolean;
};

export function AnswerCard({ approval, session, isElsewhere }: AnswerCardProps) {
  const { title, place, asked: preview } = useAskedWords(approval);
  const words = useCardWords();
  const isHere = isAnsweredHere(approval);
  const decision = useDecision(approval, session, isHere && words.wasRead);
  const outcome = outcomeInShort(approval);
  const { error } = decision;
  const mustReadOn = words.isOpen && !words.reachedEnd;
  return (
    <XStack
      role="group"
      aria-label={
        outcome ? `${outcome}, ${title}, ${place}` : t`Request for ${{ tool: title }}, ${place}`
      }
      flexWrap="wrap"
      columnGap="$3"
      rowGap="$1"
      px="$3"
      py="$1.5"
      rounded="$5"
      bg="$surface"
      borderWidth="$line.hairline"
      borderColor="$borderCard"
    >
      <YStack flexBasis={roomForWords} grow={1_000} shrink={1} minW={0} self="center">
        <XStack {...endGoesBelow} items="flex-start" columnGap="$3">
          <CardWords
            words={words}
            isCode
            title={title}
            asked={isHere ? askedInWords(approval) : preview}
          />
          <Swap at={approval.status} quick>
            <StateOf approval={approval} />
          </Swap>
        </XStack>
        {isElsewhere && !words.isOpen ? (
          <PlainText fontSize="$1" color="$textMuted" numberOfLines={1}>
            {place}
          </PlainText>
        ) : null}
        <DangerLine dangers={approval.dangers} />
        {wasAnsweredBefore(error) ? null : <FailedAnswer error={error} />}
        <Refusal decision={decision} />
        {isHere ? <WhatHoldsItUp decision={decision} tellsToRead={mustReadOn} /> : null}
        <Reveal open={words.isOpen}>
          <More approval={approval} decision={decision} place={place} />
        </Reveal>
      </YStack>
      <Answers approval={approval} decision={decision} words={words} />
    </XStack>
  );
}
