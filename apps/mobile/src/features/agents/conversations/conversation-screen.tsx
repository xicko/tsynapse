import { t } from '@lingui/core/macro';
import type { AgentConversation } from '@tsynapse/api';
import { SmoothHeight, Text } from '@tsynapse/ui';
import { Line } from '@tsynapse/ui/show/line';
import { useLocalSearchParams } from 'expo-router';
import { View } from 'tamagui';

import { PageColumn } from '@/components/page-column';
import { revealHidden } from '@/components/plain-text';
import { BesideList } from '@/navigation/details/beside-list';
import { PageTitle } from '@/navigation/details/page-title';
import { QueryView } from '@/queries/query-view';
import { fullTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { conversationKey, sequenceOf } from '../agent-routes';
import { PageWithBar } from '../bottom-bar';
import { providerName } from '../names';
import { useComputers } from '../use-computers';

import { useConversation, type ConversationPlace } from './conversation-queries';
import { ConversationTimeline } from './conversation-timeline';
import { GoOnBar } from './go-on-bar';

type AboutProps = { readonly nodeId: string; readonly conversation: AgentConversation };

function About({ nodeId, conversation }: AboutProps) {
  const { provider, directory, startedAt, changedAt } = conversation;
  const now = useNow();
  const computer = useComputers().nameOf(nodeId);
  const began = fullTime(startedAt ?? changedAt, now);
  return (
    <>
      <PageColumn kind="text" py="$2">
        <SmoothHeight>
          <Text fontSize="$2" color="$textMuted">
            {t`${{ agent: providerName(provider) }} on ${computer}, ${began}`}
          </Text>
        </SmoothHeight>
        <Text fontSize="$2" color="$textMuted" numberOfLines={2}>
          {revealHidden(directory)}
        </Text>
      </PageColumn>
      <Line />
    </>
  );
}

export function ConversationPage(place: ConversationPlace) {
  const query = useConversation(place);
  const { nodeId, conversationId, at } = place;
  const { error, errorUpdateCount, dataUpdatedAt, refetch } = query;
  return (
    <View flex={1} bg="$background">
      <QueryView
        query={{ data: query.data?.pages, error, errorUpdateCount, dataUpdatedAt, refetch }}
        loading={t`Asking the computer…`}
        failed={t`Could not read the conversation`}
      >
        {(parts) => {
          const [first] = parts;
          if (!first) return null;
          return (
            <PageWithBar>
              <PageTitle>{revealHidden(first.conversation.title)}</PageTitle>
              <About nodeId={nodeId} conversation={first.conversation} />
              <ConversationTimeline
                key={conversationId}
                id={conversationId}
                query={query}
                parts={parts}
                opensAtEnd={at === undefined}
              />
              <GoOnBar nodeId={nodeId} conversation={first.conversation} />
            </PageWithBar>
          );
        }}
      </QueryView>
    </View>
  );
}

type Address = { readonly nodeId: string; readonly conversationId: string; readonly at?: string };

export function ConversationScreen() {
  const { nodeId, conversationId, at } = useLocalSearchParams<Address>();
  const key = conversationKey(nodeId, conversationId);
  return (
    <BesideList list="/agents" itemId={key} as="conversation">
      <ConversationPage nodeId={nodeId} conversationId={conversationId} at={sequenceOf(at)} />
    </BesideList>
  );
}
