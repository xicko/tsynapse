import { t } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { Fact, Facts } from '@/components/facts';
import { PlainText } from '@/components/plain-text-view';

import { FolderFact } from '../folder-fact';
import { nameOfAsker } from '../helpers/helper-words';
import { providerName } from '../names';
import { useComputers } from '../use-computers';
import { WorktreeFacts } from '../worktrees/worktree-details';

import { whatWaits } from './asked-kind';
import { AskerNotices } from './asker-notices';
import { DangerNotice } from '../dangers/danger-notice';
import { sessionName } from '../session-name';
import { DecisionBar } from './decision-bar';
import { inParts, isCut, requestSize } from './request';
import { RequestPage, type RequestProps } from './request-page';
import { useDecision } from './use-decision';
import { useReadToEnd } from './use-read-to-end';

const splitRequest = 'This is too long for me to read before I allow it. Do it in smaller steps.';

function Request({ summary }: { readonly summary: string }) {
  const size = requestSize(summary);
  return (
    <YStack gap="$2">
      <Text role="heading" fontSize="$3" color="$textMuted">
        {size ? t`The whole request, ${size}` : t`The whole request`}
      </Text>
      <YStack p="$3" rounded="$4" bg="$inset">
        {summary === '' ? (
          <Text color="$textMuted">{t`The request has no arguments.`}</Text>
        ) : (
          inParts(summary).map((part, index) => (
            <PlainText key={index} code fontSize="$2">
              {part}
            </PlainText>
          ))
        )}
      </YStack>
    </YStack>
  );
}

export function PermissionRequest({ approval, session }: RequestProps) {
  const { worker } = approval;
  const { nameOf } = useComputers();
  const { reachedEnd, scroller, endMarker } = useReadToEnd();
  const decision = useDecision(approval, session, reachedEnd);
  const { asker } = decision;

  return (
    <RequestPage
      approval={approval}
      session={session}
      title={t`Request`}
      computer={asker.name}
      decide={decision.decide}
      scroller={scroller}
      endMarker={endMarker}
      bar={
        <DecisionBar
          approval={approval}
          decision={decision}
          suggestedReason={isCut(approval.summary) ? splitRequest : ''}
        />
      }
    >
      <Facts>
        <Fact label={t`Computer`} icon="computer">
          {asker.name}
        </Fact>
        <FolderFact session={session} />
        <WorktreeFacts session={session} />
        <Fact label={t`Agent`} icon="agents">
          {providerName(session.provider)}
        </Fact>
        {approval.helper ? (
          <Fact label={t`Helper`} icon="helper">
            {nameOfAsker(approval.helper)}
          </Fact>
        ) : null}
        <Fact label={t`Session`} icon="session">
          {sessionName(session)}
        </Fact>
        <Fact label={t`Tool`} icon="tool">
          {whatWaits(approval)}
        </Fact>
      </Facts>
      {worker ? (
        <Facts>
          <Fact label={t`Worker`} icon="agents">
            {worker.name}
          </Fact>
          <Fact label={t`Starts on`} icon="computer">
            {nameOf(worker.nodeId)}
          </Fact>
          <Fact label={t`Project`} icon="folder">
            {worker.project}
          </Fact>
        </Facts>
      ) : null}
      <DangerNotice dangers={approval.dangers} />
      {approval.status === 'pending' ? <AskerNotices asker={asker} /> : null}
      <Request summary={approval.summary} />
    </RequestPage>
  );
}
