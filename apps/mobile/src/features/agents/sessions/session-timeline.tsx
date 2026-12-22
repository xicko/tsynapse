import type { AgentEvent, AgentSession } from '@tsynapse/api';
import { ArrowDown } from '@tamagui/lucide-icons';
import { useIsFocused } from 'expo-router';
import { useEffect, useState } from 'react';
import { Button, Spinner, Text, View, XStack, YStack } from 'tamagui';

import { useHub } from '@/hub/hub-session';

import { useSeenStore } from '../overview/seen-store';

import { EventRow } from './event-row';
import type { EarlierEvents } from './timeline';
import { TimelineList } from './timeline-list';
import { useAppVisible } from './use-app-visible';
import { useFollowEnd, type ScrollPlace } from './use-follow-end';

type TimelineRow = AgentEvent | 'news';

type SessionTimelineProps = {
  readonly session: AgentSession;
  readonly events: readonly AgentEvent[];
  readonly earlier: EarlierEvents;
};

function keyOf(row: TimelineRow): string {
  return row === 'news' ? row : String(row.sequence);
}

function EarlierHeader({ available, loading, failed, load }: EarlierEvents) {
  if (loading) return <Spinner p="$3" color="$color" />;
  if (!available) {
    return (
      <Text text="center" fontSize="$1" color="$color9">
        The start of the session
      </Text>
    );
  }
  return (
    <YStack items="center" gap="$2">
      {failed ? (
        <Text role="alert" color="$red10">
          Could not load what happened before.
        </Text>
      ) : null}
      <Button onPress={load}>Show earlier</Button>
    </YStack>
  );
}

function NewsLine() {
  return (
    <XStack items="center" gap="$3">
      <View flex={1} height={1} bg="$blue8" />
      <Text role="heading" fontSize="$1" fontWeight="600" color="$blue9">
        Since you looked
      </Text>
      <View flex={1} height={1} bg="$blue8" />
    </XStack>
  );
}

function withNewsLine(events: readonly AgentEvent[], after: number | undefined) {
  const index = after === undefined ? -1 : events.findIndex(({ sequence }) => sequence > after);
  if (index <= 0) return events;
  return [...events.slice(0, index), 'news' as const, ...events.slice(index)];
}

function useNewsLine(sessionId: string, newest: number) {
  const { hubUrl } = useHub();
  const [news] = useState(() => {
    const looked = useSeenStore.getState().byHub[hubUrl]?.sequences[sessionId];
    return looked !== undefined && looked < newest ? looked : undefined;
  });
  return news;
}

function useLooking(sessionId: string, newest: number, looking: boolean) {
  const { hubUrl } = useHub();
  const look = useSeenStore((state) => state.look);
  useEffect(() => {
    if (looking) look(hubUrl, sessionId, newest);
  }, [looking, look, hubUrl, sessionId, newest]);
  return useSeenStore((state) => state.byHub[hubUrl]?.sequences[sessionId]) ?? newest;
}

export function SessionTimeline({ session, events, earlier }: SessionTimelineProps) {
  const { list, following, moved, resized, jumpToEnd } = useFollowEnd();
  const newest = events.at(-1)?.sequence ?? 0;
  const newsAfter = useNewsLine(session.id, newest);
  const visible = useAppVisible();
  const focused = useIsFocused();
  const looked = useLooking(session.id, newest, visible && focused && following);
  const unseen = Math.max(0, newest - looked);

  const onMoved = (place: ScrollPlace) => {
    const movedUp = moved(place);
    if (movedUp && place.offset < place.viewport && earlier.available && !earlier.failed) {
      earlier.load();
    }
  };

  return (
    <View flex={1}>
      <TimelineList<TimelineRow>
        ref={list}
        rows={withNewsLine(events, newsAfter)}
        keyOf={keyOf}
        renderRow={(row) =>
          row === 'news' ? (
            <NewsLine />
          ) : (
            <EventRow id={`${session.id}:${row.sequence}`} event={row} />
          )
        }
        header={<EarlierHeader {...earlier} />}
        onMoved={onMoved}
        onResized={resized}
      />
      {following ? null : (
        <Button
          position="absolute"
          b="$3"
          self="center"
          rounded={22}
          themeInverse
          icon={ArrowDown}
          onPress={jumpToEnd}
        >
          {unseen > 0 ? `${unseen} new` : 'Latest'}
        </Button>
      )}
    </View>
  );
}
