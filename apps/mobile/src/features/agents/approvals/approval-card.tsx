import { t } from '@lingui/core/macro';
import type { AgentApproval } from '@tsynapse/api';
import { endGoesBelow, oneLineOrTwo, StateRing, Swap, Text, textBeforeAnEnd } from '@tsynapse/ui';
import { useId } from 'react';
import { XStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';

import { CardButton } from '../card-button';
import { openApproval } from '../open-agent';

import { kindOf } from './asked-kind';
import { useAskedWords } from './asked-words';
import { outcomeInShort, signOfOutcome } from './decided';
import { keptAnswerOf } from './kept-answer';
import { TimeLeft } from './time-left';

export const actions = { permission: t`Review`, question: t`Answer`, plan: t`Read` } as const;

function Action({ approval }: { readonly approval: AgentApproval }) {
  const outcome = outcomeInShort(approval);
  if (outcome === undefined && approval.keptAnswer) {
    return (
      <Text fontSize="$2" color="$textMuted">
        {keptAnswerOf(approval).waits}
      </Text>
    );
  }
  if (outcome === undefined) {
    return (
      <Text testID="what to do" fontSize="$2" fontWeight="600" color="$warningText">
        {actions[kindOf(approval)]}
      </Text>
    );
  }
  return (
    <XStack items="center" gap="$1.5">
      <StateRing {...signOfOutcome(approval)} draws />
      <Text fontSize="$2" fontWeight="600" color="$color">
        {outcome}
      </Text>
    </XStack>
  );
}

type ApprovalCardProps = {
  readonly approval: AgentApproval;
  readonly isClosed?: boolean;
  readonly shown?: boolean | undefined;
};

export function ApprovalCard({ approval, isClosed = false, shown }: ApprovalCardProps) {
  const { place, kind, title, label, asked, left } = useAskedWords(approval);
  const id = useId();
  const described = isClosed
    ? { ids: `${id}asked`, words: asked }
    : { ids: `${id}asked ${id}left`, words: `${asked}. ${left}` };
  const isAnswered = isClosed || approval.keptAnswer !== undefined;
  return (
    <CardButton
      urgent={!isAnswered}
      label={label}
      described={described}
      shown={shown}
      onPress={isClosed ? undefined : () => openApproval(approval.id)}
    >
      <XStack {...endGoesBelow} items="center" columnGap="$3">
        <PlainText
          {...textBeforeAnEnd()}
          fontWeight="600"
          numberOfLines={oneLineOrTwo()}
          select="none"
        >
          {title}
        </PlainText>
        <Swap at={approval.keptAnswer ? 'kept' : approval.status} quick>
          <Action approval={approval} />
        </Swap>
      </XStack>
      <PlainText
        id={`${id}asked`}
        code={kind === 'permission'}
        fontSize="$2"
        numberOfLines={2}
        select="none"
      >
        {asked}
      </PlainText>
      <XStack {...endGoesBelow} items="center" columnGap="$3">
        <PlainText
          {...textBeforeAnEnd()}
          fontSize="$2"
          color="$textMuted"
          numberOfLines={oneLineOrTwo()}
          select="none"
        >
          {place}
        </PlainText>
        {isClosed ? null : <TimeLeft id={`${id}left`} until={approval.expiresAt} />}
      </XStack>
    </CardButton>
  );
}
