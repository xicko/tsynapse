import { t } from '@lingui/core/macro';
import type { AgentConversationHit } from '@tsynapse/api';
import { Name, oneLineOrTwo, Text } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { shortTime } from '@/time/format-time';

import { CardButton } from '../card-button';
import { folderName, providerName } from '../names';
import { openConversation } from '../open-agent';
import { ExcerptText } from '../overview/excerpt-text';

type ConversationCardProps = {
  readonly nodeId: string;
  readonly hit: AgentConversationHit;
  readonly now: number;
  readonly shown: boolean | undefined;
};

export function ConversationCard({ nodeId, hit, now, shown }: ConversationCardProps) {
  const { conversation, excerpt } = hit;
  const { id, title, provider, directory, changedAt } = conversation;
  const place = [providerName(provider), folderName(directory)].join(' · ');
  const when = shortTime(changedAt, now);
  return (
    <CardButton
      label={[t`Read`, title, place, when].join(', ')}
      shown={shown}
      onPress={() => openConversation(nodeId, id, excerpt?.position)}
    >
      <Name fontWeight="600" lines={2}>
        {revealHidden(title)}
      </Name>
      {excerpt ? <ExcerptText excerpt={excerpt} /> : null}
      <XStack justify="space-between" gap="$3">
        <Text flex={1} minW={0} fontSize="$2" color="$textMuted" numberOfLines={oneLineOrTwo()}>
          {place}
        </Text>
        <Text shrink={0} fontSize="$2" color="$textMuted">
          {when}
        </Text>
      </XStack>
    </CardButton>
  );
}
