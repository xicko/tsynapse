import { t } from '@lingui/core/macro';
import type { AgentConversationPart } from '@tsynapse/api';
import { Button, Problem, Text } from '@tsynapse/ui';
import { Waiting } from '@tsynapse/ui/show/waiting';
import { View, YStack } from 'tamagui';

import { spaceBelow } from '@/components/page-column';
import { useToday } from '@/time/use-now';

import { EarlierHeader } from '../sessions/earlier-header';
import { LatestButton } from '../sessions/latest-button';
import { spaceAbove } from '../sessions/row-space';
import { SoftEnds } from '../sessions/soft-ends';
import { TimelineList } from '../sessions/timeline-list';
import { TimelineRowView } from '../sessions/timeline-row-view';
import type { ScrollPlace } from '../sessions/use-follow-end';
import { useFollowEnd } from '../sessions/use-follow-end';
import { TalkText } from '../text/answer/text-sizes';

import type { useConversation } from './conversation-queries';
import { conversationRows, usedText, type ConversationRow } from './conversation-rows';

const keyOf = ({ key }: ConversationRow) => key;

type LaterProps = { readonly query: ReturnType<typeof useConversation> };

function Later({ query }: LaterProps) {
  const { hasNextPage, isFetchingNextPage, isFetchNextPageError, fetchNextPage } = query;
  return (
    <YStack items="center" gap="$2" pt="$4" pb={spaceBelow}>
      {isFetchingNextPage ? <Waiting wordless label={t`Loading what was said next`} /> : null}
      {isFetchNextPageError && !isFetchingNextPage ? (
        <Problem>{t`Could not load what was said next.`}</Problem>
      ) : null}
      {hasNextPage && !isFetchingNextPage ? (
        <Button onPress={() => void fetchNextPage()}>{t`Show later`}</Button>
      ) : null}
      {hasNextPage || isFetchingNextPage ? null : (
        <Text fontSize="$1" color="$textMuted">
          {t`The end of the conversation`}
        </Text>
      )}
    </YStack>
  );
}

type ConversationTimelineProps = LaterProps & {
  readonly id: string;
  readonly parts: readonly AgentConversationPart[];
  readonly opensAtEnd: boolean;
};

export function ConversationTimeline({ id, query, parts, opensAtEnd }: ConversationTimelineProps) {
  const { list, following, moved, held, resized, jumpToEnd } = useFollowEnd(opensAtEnd);
  const today = useToday();
  const { hasPreviousPage, isFetchingPreviousPage, isFetchPreviousPageError } = query;
  const { hasNextPage, isFetchingNextPage, isFetchNextPageError } = query;
  const rows = conversationRows(parts.flatMap(({ items }) => items));
  const loadEarlier = () => void query.fetchPreviousPage();

  const onMoved = (place: ScrollPlace) => {
    const { offset, viewport, content } = place;
    const movedUp = moved(place);
    const left = content - viewport - offset;
    if (movedUp && offset < viewport && hasPreviousPage && !isFetchPreviousPageError) {
      if (!isFetchingPreviousPage) loadEarlier();
    } else if (!movedUp && left < viewport && hasNextPage && !isFetchNextPageError) {
      if (!isFetchingNextPage) void query.fetchNextPage();
    }
  };

  const renderRow = (row: ConversationRow) =>
    row.kind === 'used' ? (
      <Text pt="$3" fontSize="$1" color="$textMuted" text="center">
        {usedText(row.tools)}
      </Text>
    ) : (
      <View pt={spaceAbove(row)}>
        <TimelineRowView
          id={id}
          sessionId={id}
          row={row}
          helpers={undefined}
          isGoingOn={false}
          now={today}
        />
      </View>
    );

  return (
    <View flex={1}>
      <TalkText>
        <TimelineList<ConversationRow>
          ref={list}
          rows={rows}
          opensAt={opensAtEnd ? 'end' : 'start'}
          follows={following && !hasNextPage}
          keyOf={keyOf}
          renderRow={renderRow}
          header={
            <EarlierHeader
              earlier={{
                available: hasPreviousPage,
                loading: isFetchingPreviousPage,
                failed: isFetchPreviousPageError,
                removed: false,
                load: loadEarlier,
              }}
              start={t`The start of the conversation`}
              removed=""
            />
          }
          footer={<Later query={query} />}
          onMoved={onMoved}
          onHeld={held}
          onResized={resized}
        />
      </TalkText>
      <SoftEnds />
      {following || hasNextPage ? null : (
        <LatestButton onPress={jumpToEnd}>{t`Latest`}</LatestButton>
      )}
    </View>
  );
}
