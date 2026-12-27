import { t } from '@lingui/core/macro';
import type { AgentApproval } from '@tsynapse/api';
import { endGoesBelow, oneLineOrTwo, StateRing, Swap, Text, textBeforeAnEnd } from '@tsynapse/ui';
import { useId } from 'react';
import { XStack } from 'tamagui';

import { fold } from '@/components/plain-text';
import { PlainText } from '@/components/plain-text-view';
import { isMissing } from '@/hub/is-missing';
import { useTellMissing } from '@/queries/missing-parts';
import { spanUntil, timeLeft } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { CardButton } from '../card-button';
import { askingHelper } from '../helpers/helper-words';
import { providerName, workplaceName } from '../names';
import { openApproval } from '../open-agent';
import { useAskingWorker } from '../projects/project-queries';
import { useSession } from '../sessions/session-queries';
import { useComputers } from '../use-computers';

import { kindOf, previewOf, whatWaits } from './asked-kind';
import { outcomeInShort, signOfOutcome } from './decided';
import { keptAnswerOf } from './kept-answer';
import { TimeLeft } from './time-left';

const preview = { lines: 2, characters: 200 };
const actions = { permission: t`Review`, question: t`Answer`, plan: t`Read` } as const;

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
      <Text fontSize="$2" fontWeight="600" color="$warningText">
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
  const query = useSession(approval.sessionId);
  const { data: session, error } = query;
  useTellMissing(query, t`names of agents`);
  const { nameOf } = useComputers();
  const worker = useAskingWorker(approval);
  const place = session
    ? [
        ...worker,
        ...(approval.helper ? [askingHelper(approval.helper)] : []),
        nameOf(session.nodeId),
        ...(worker.length > 0 ? [] : [workplaceName(session)]),
        providerName(session.provider),
      ].join(' · ')
    : isMissing(error)
      ? t`Unknown agent`
      : '…';
  const kind = kindOf(approval);
  const title = whatWaits(approval);
  const outcome = outcomeInShort(approval);
  const label = outcome
    ? `${outcome}, ${title}, ${place}`
    : approval.keptAnswer
      ? `${keptAnswerOf(approval).waitsForComputer}, ${title}, ${place}`
      : kind === 'permission'
        ? t`Review the request for ${title}, ${place}`
        : kind === 'question'
          ? t`Answer ${{ questions: title.toLowerCase() }}, ${place}`
          : t`Read ${{ plan: title.toLowerCase() }}, ${place}`;
  const id = useId();
  const now = useNow();
  const asked = fold(previewOf(approval), preview).shown;
  const left = timeLeft(approval.expiresAt, now)
    ? t`${{ time: spanUntil(approval.expiresAt, now) }} left`
    : t`Time is up`;
  const described = isClosed
    ? { ids: `${id}asked`, words: asked }
    : { ids: `${id}asked ${id}left`, words: `${asked}. ${left}` };
  const isAnswered = isClosed || approval.keptAnswer !== undefined;
  return (
    <CardButton
      urgent={!isAnswered}
      framed={isAnswered}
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
        {isClosed ? null : <TimeLeft id={`${id}left`} until={approval.expiresAt} />}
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
        <Swap at={approval.keptAnswer ? 'kept' : approval.status} quick>
          <Action approval={approval} />
        </Swap>
      </XStack>
    </CardButton>
  );
}
