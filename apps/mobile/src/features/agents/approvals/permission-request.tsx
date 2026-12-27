import { Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { Fact, Facts } from '@/components/facts';

import { FolderFact } from '../folder-fact';
import { nameOfAsker } from '../helpers/helper-words';
import { providerName } from '../names';
import { PlainText } from '../text/plain-text-view';
import { useOpenFor } from '../use-open-for';
import { WorktreeFacts } from '../worktrees/worktree-details';

import { useDecide } from './approval-queries';
import { AskerNotices } from './asker-notices';
import { DecisionBar } from './decision-bar';
import { doubleTap, inParts, isCut, requestSize } from './request';
import { RequestPage, type RequestProps } from './request-page';
import { useAsker } from './use-asker';
import { useReadToEnd } from './use-read-to-end';

const splitRequest = 'This is too long for me to read before I allow it. Do it in smaller steps.';

function Request({ summary }: { readonly summary: string }) {
  const size = requestSize(summary);
  return (
    <YStack gap="$2">
      <Text role="heading" fontSize="$3" color="$textMuted">
        {size ? `The whole request, ${size}` : 'The whole request'}
      </Text>
      <YStack
        p="$3"
        rounded="$4"
        bg="$surface"
        borderWidth="$line.hairline"
        borderColor="$borderColor"
      >
        {summary === '' ? (
          <Text color="$textMuted">The request has no arguments.</Text>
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
  const asker = useAsker(session);
  const { reachedEnd, scroller, endMarker } = useReadToEnd();
  const ready = useOpenFor(doubleTap);
  const decide = useDecide(approval.id);
  const cut = isCut(approval.summary);

  const blocked = () => {
    if (cut) return 'It is too long to show here in full, so it can only be denied.';
    if (asker.isLoading) return 'Looking up which computer asks…';
    if (asker.isUnknown) return 'Without the computer it can only be denied.';
    if (asker.isAway)
      return `${asker.name} is not connected and cannot hear a yes. A no waits for it.`;
    if (!reachedEnd || !ready) return 'Read the request to its end to allow it.';
    return undefined;
  };

  return (
    <RequestPage
      approval={approval}
      session={session}
      title="Request"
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
          suggestedReason={cut ? splitRequest : ''}
        />
      }
    >
      <Facts>
        <Fact label="Computer">{asker.name}</Fact>
        <FolderFact session={session} />
        <WorktreeFacts session={session} />
        <Fact label="Agent">{providerName(session.provider)}</Fact>
        {approval.helper ? <Fact label="Helper">{nameOfAsker(approval.helper)}</Fact> : null}
        <Fact label="Session">{session.title}</Fact>
        <Fact label="Tool">{approval.tool}</Fact>
      </Facts>
      {approval.status === 'pending' ? <AskerNotices asker={asker} /> : null}
      <Request summary={approval.summary} />
    </RequestPage>
  );
}
