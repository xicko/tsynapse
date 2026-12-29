import { t } from '@lingui/core/macro';
import { PlanOpinions } from '../opinions/plan-opinions';
import { AnswerText } from '../text/answer-text';
import { useOpenFor } from '../use-open-for';

import { useDecide } from './approval-queries';
import { AskerNotices } from './asker-notices';
import { PlanBar } from './plan-bar';
import { doubleTap, isCut } from './request';
import { RequestPage, type RequestProps } from './request-page';
import { RequestPlace } from './request-place';
import { goesOutLater, useAsker, whyItCannotHear } from './use-asker';
import { useReadToEnd } from './use-read-to-end';

const shorterPlan = 'This plan is too long for me to read. Make it shorter.';

const afterwards = {
  ask: t`After that it works on, and asks before it changes anything.`,
  edit: t`After that it changes files in its folder on its own.`,
  auto: t`After that it works on without asking you, with a safety check.`,
  read_only: t`After that it works on.`,
} as const;

export function PlanRequest({ approval, session }: RequestProps) {
  const asker = useAsker(session);
  const { reachedEnd, scroller, endMarker } = useReadToEnd();
  const ready = useOpenFor(doubleTap);
  const decide = useDecide(approval.id, asker.isAway);
  const cut = isCut(approval.summary);

  const blocked = () => {
    if (cut) return t`It is too long to show here in full, so it cannot be approved.`;
    const deaf = whyItCannotHear(asker);
    if (deaf) return deaf;
    return ready && !reachedEnd ? t`Read the plan to its end to approve it.` : undefined;
  };

  return (
    <RequestPage
      approval={approval}
      session={session}
      title={t`Plan`}
      computer={asker.name}
      decide={decide}
      scroller={scroller}
      endMarker={endMarker}
      bar={
        <PlanBar
          approval={approval}
          decide={decide}
          ready={ready}
          blocked={blocked()}
          afterwards={
            goesOutLater(asker) ?? afterwards[session.runningPolicy ?? session.approvalPolicy]
          }
          actsAlone={['edit', 'auto'].includes(session.approvalPolicy)}
          suggestedChange={cut ? shorterPlan : ''}
        />
      }
    >
      <RequestPlace approval={approval} session={session} computer={asker.name} />
      {approval.status === 'pending' ? <AskerNotices asker={asker} /> : null}
      <AnswerText whole>{approval.summary}</AnswerText>
      <PlanOpinions approval={approval} session={session} />
    </RequestPage>
  );
}
