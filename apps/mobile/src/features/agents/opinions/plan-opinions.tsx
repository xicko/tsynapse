import { t } from '@lingui/core/macro';
import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { QuietActions } from '@tsynapse/ui/content/quiet-actions';
import { YStack } from 'tamagui';

import { isOpinion } from '../overview/arrange-sessions';

import { isAtWork } from './answer-opinions';
import { askOpinionOn } from './ask-opinion-action';
import { useOpinions } from './opinion-queries';
import { OpinionsMade } from './opinion-row';

type PlanOpinionsProps = { readonly approval: AgentApproval; readonly session: AgentSession };

export function PlanOpinions({ approval, session }: PlanOpinionsProps) {
  const opinions = useOpinions(session);
  const made = opinions.filter(({ approvalId }) => approvalId === approval.id);
  const canBeAsked = approval.status === 'pending' && !isOpinion(session);
  if (!canBeAsked && made.length === 0) return null;
  const ask = askOpinionOn(
    { sessionId: session.id, about: { approvalId: approval.id } },
    !opinions.some(isAtWork),
  );
  return (
    <YStack gap="$3">
      {canBeAsked ? <QuietActions more={t`More for this plan`} actions={[ask]} /> : null}
      <OpinionsMade made={made} judgedId={session.id} />
    </YStack>
  );
}
