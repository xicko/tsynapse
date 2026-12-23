import type { AgentApproval } from '@tsynapse/api';
import { Text, XStack } from 'tamagui';

import { CardButton } from '../card-button';
import { folderName, providerName } from '../names';
import { openApproval } from '../open-agent';
import { useSession } from '../sessions/session-queries';
import { fold } from '../text/plain-text';
import { PlainText } from '../text/plain-text-view';
import { useComputers } from '../use-computers';

import { TimeLeft } from './time-left';

const preview = { lines: 2, characters: 200 };

type ApprovalCardProps = {
  readonly approval: AgentApproval;
  readonly shown?: boolean | undefined;
};

export function ApprovalCard({ approval, shown }: ApprovalCardProps) {
  const { data: session } = useSession(approval.sessionId);
  const { nameOf } = useComputers();
  const place = session
    ? [nameOf(session.nodeId), folderName(session.directory), providerName(session.provider)].join(
        ' · ',
      )
    : 'Loading where it asks…';
  return (
    <CardButton
      urgent
      label={`Review the request for ${approval.tool}, ${place}`}
      shown={shown}
      onPress={() => openApproval(approval.id)}
    >
      <XStack justify="space-between" items="center" gap="$3">
        <PlainText fontWeight="600" shrink={1} numberOfLines={1} select="none">
          {approval.tool}
        </PlainText>
        <TimeLeft until={approval.expiresAt} />
      </XStack>
      <PlainText code fontSize="$2" numberOfLines={2} select="none">
        {fold(approval.summary, preview).shown}
      </PlainText>
      <XStack justify="space-between" items="center" gap="$3">
        <Text fontSize="$2" color="$textMuted" numberOfLines={1} shrink={1}>
          {place}
        </Text>
        <Text fontSize="$2" fontWeight="600" color="$warningText">
          Review
        </Text>
      </XStack>
    </CardButton>
  );
}
