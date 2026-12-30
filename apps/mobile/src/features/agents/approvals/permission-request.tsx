import { t } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { Fact, Facts } from '@/components/facts';
import { PlainText } from '@/components/plain-text-view';

import { FolderFact } from '../folder-fact';
import { nameOfAsker } from '../helpers/helper-words';
import { providerName } from '../names';
import { useComputers } from '../use-computers';
import { useOpenFor } from '../use-open-for';
import { WorktreeFacts } from '../worktrees/worktree-details';

import { useDecide } from './approval-queries';
import { whatWaits } from './asked-kind';
import { AskerNotices } from './asker-notices';
import { DangerNotice } from '../dangers/danger-notice';
import { DecisionBar } from './decision-bar';
import { doubleTap, inParts, isCut, requestSize } from './request';
import { RequestPage, type RequestProps } from './request-page';
import { goesOutLater, useAsker } from './use-asker';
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
  const from = useAsker(session);
  const asker = worker ? { ...from, isAway: false } : from;
  const { reachedEnd, scroller, endMarker } = useReadToEnd();
  const ready = useOpenFor(doubleTap);
  const decide = useDecide(approval.id, asker.isAway);
  const cut = isCut(approval.summary);

  const blocked = () => {
    if (cut) return t`It is too long to show here in full, so it can only be denied.`;
    if (asker.isLoading) return t`Looking up which computer asks…`;
    if (asker.isUnknown) return t`Without the computer it can only be denied.`;
    if (approval.dangers?.length && asker.isAway) {
      return t`A dangerous step can only be allowed while ${{ computer: asker.name }} is connected.`;
    }
    if (ready && !reachedEnd) return t`Read the request to its end to allow it.`;
    return undefined;
  };

  return (
    <RequestPage
      approval={approval}
      session={session}
      title={t`Request`}
      computer={asker.name}
      decide={decide}
      scroller={scroller}
      endMarker={endMarker}
      bar={
        <DecisionBar
          approval={approval}
          session={session}
          decide={decide}
          ready={ready}
          blocked={blocked()}
          later={goesOutLater(asker)}
          suggestedReason={cut ? splitRequest : ''}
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
          {session.title}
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
