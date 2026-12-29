import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { XStack, YStack } from 'tamagui';

import { isOpinion } from '../overview/arrange-sessions';

import { isAtWork } from './answer-opinions';
import { AskOpinionButton } from './ask-opinion-button';
import { useOpinions } from './opinion-queries';
import { OpinionsMade } from './opinion-row';

type PlanOpinionsProps = { readonly approval: AgentApproval; readonly session: AgentSession };

export function PlanOpinions({ approval, session }: PlanOpinionsProps) {
  const opinions = useOpinions(session);
  const made = opinions.filter(({ approvalId }) => approvalId === approval.id);
  const canBeAsked = approval.status === 'pending' && !isOpinion(session);
  if (!canBeAsked && made.length === 0) return null;
  return (
    <YStack gap="$3">
      {canBeAsked ? (
        <XStack>
          <AskOpinionButton
            judged={{ sessionId: session.id, about: { approvalId: approval.id } }}
            offered={!opinions.some(isAtWork)}
          />
        </XStack>
      ) : null}
      <OpinionsMade made={made} judgedId={session.id} />
    </YStack>
  );
}
