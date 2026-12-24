import { Button } from '@tsynapse/ui';
import type { AgentEvent, AgentSession } from '@tsynapse/api';
import { ArrowDown } from '@tamagui/lucide-icons';
import { useIsFocused } from 'expo-router';
import { useEffect, useState } from 'react';
import { Spinner, Text, View, XStack, YStack } from 'tamagui';

import { useHub } from '@/hub/hub-session';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { Activity } from '../live/activity';
import { LiveMessage } from '../live/live-message';
import { withLiveRows, type LiveRow } from '../live/live-rows';
import { useLive } from '../live/use-live';
import { useSeenStore } from '../overview/seen-store';

import { EventRow } from './event-row';
import { useTimeline, type EarlierEvents, type LoadedTimeline } from './timeline';
import { TimelineList } from './timeline-list';
import { gap } from './timeline-list-props';
import { useAppVisible } from './use-app-visible';
import { useFollowEnd, type ScrollPlace } from './use-follow-end';

const dayChangeCheck = 10 * 60_000;

type TimelineRow = AgentEvent | 'news' | LiveRow;

type SessionTimelineProps = { readonly session: AgentSession; readonly standsStill: boolean };

type OutputProps = SessionTimelineProps & {
  readonly timeline: LoadedTimeline;
  readonly end: ReturnType<typeof useFollowEnd>;
};

function keyOf(row: TimelineRow): string {
  if (row === 'news') return row;
  return 'live' in row ? `live:${row.live}` : String(row.sequence);
}

function EarlierHeader({ available, removed, loading, failed, load }: EarlierEvents) {
  if (loading) return <Spinner p="$3" color="$color" />;
  if (!available) {
    return (
      <Text text="center" fontSize="$1" color="$textMuted">
        {removed
          ? 'What happened before was removed because of its age'
          : 'The start of the session'}
      </Text>
    );
  }
  return (
    <YStack items="center" gap="$2">
      {failed ? (
        <Text role="alert" color="$dangerText">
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
      <View flex={1} height={1} bg="$info" />
      <Text role="heading" fontSize="$1" fontWeight="600" color="$infoText">
        Since you looked
      </Text>
      <View flex={1} height={1} bg="$info" />
    </XStack>
  );
}

function withNewsLine(events: readonly AgentEvent[], after: number | undefined) {
  const index = after === undefined ? -1 : events.findIndex(({ sequence }) => sequence > after);
  if (index <= 0) return events;
  return [...events.slice(0, index), 'news' as const, ...events.slice(index)];
}

function useNewsLine(sessionId: string, newest: number, caughtUp: boolean) {
  const { hubUrl } = useHub();
  const [looked] = useState(() => useSeenStore.getState().byHub[hubUrl]?.sequences[sessionId]);
  const [newestAtOpening, setNewestAtOpening] = useState<number>();
  if (caughtUp && newestAtOpening === undefined) setNewestAtOpening(newest);
  return looked !== undefined && looked < (newestAtOpening ?? newest) ? looked : undefined;
}

function useLooking(sessionId: string, newest: number, looking: boolean) {
  const { hubUrl } = useHub();
  const look = useSeenStore((state) => state.look);
  useEffect(() => {
    if (looking) look(hubUrl, sessionId, newest);
  }, [looking, look, hubUrl, sessionId, newest]);
  return useSeenStore((state) => state.byHub[hubUrl]?.sequences[sessionId]) ?? newest;
}

function latestLabel(unseen: number, full: boolean): string {
  if (unseen === 0) return 'Latest';
  return full ? `${unseen}+ new` : `${unseen} new`;
}

function Output({ session, standsStill, timeline, end }: OutputProps) {
  const { events, earlier, caughtUp, full } = timeline;
  const live = useLive(session, events);
  const { list, following, moved, held, resized, jumpToEnd } = end;
  const newest = events.at(-1)?.sequence ?? 0;
  const now = useNow(dayChangeCheck);
  const newsAfter = useNewsLine(session.id, newest, caughtUp);
  const visible = useAppVisible();
  const focused = useIsFocused();
  const looked = useLooking(session.id, newest, visible && focused && following);
  const unseen = Math.max(0, newest - looked);

  const renderRow = (row: TimelineRow) => {
    if (row !== 'news' && 'live' in row) {
      const { live: id, block, event } = row;
      return <LiveMessage live={live.blocks} id={id} block={block} event={event} />;
    }
    return (
      <View pt={gap}>
        {row === 'news' ? (
          <NewsLine />
        ) : (
          <EventRow id={`${session.id}:${row.sequence}`} event={row} now={now} />
        )}
      </View>
    );
  };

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
        rows={withLiveRows(withNewsLine(events, newsAfter), live)}
        keyOf={keyOf}
        renderRow={renderRow}
        header={<EarlierHeader {...earlier} />}
        footer={<Activity state={session.state} standsStill={standsStill} live={live} />}
        onMoved={onMoved}
        onHeld={held}
        onResized={resized}
      />
      {following ? null : (
        <Button
          position="absolute"
          b="$3"
          self="center"
          rounded={22}
          look="primary"
          icon={ArrowDown}
          onPress={jumpToEnd}
        >
          {latestLabel(unseen, full)}
        </Button>
      )}
    </View>
  );
}

export function SessionTimeline({ session, standsStill }: SessionTimelineProps) {
  const end = useFollowEnd();
  const timeline = useTimeline(session.id, end.isFollowing);
  const { newest, full } = timeline;
  const { refetch } = newest;
  const mayGoOn = end.following && full;

  useEffect(() => {
    if (mayGoOn) void refetch();
  }, [mayGoOn, refetch]);

  return (
    <QueryView query={newest} loading="Loading output…" failed="Could not load the output">
      {() => <Output session={session} standsStill={standsStill} timeline={timeline} end={end} />}
    </QueryView>
  );
}
