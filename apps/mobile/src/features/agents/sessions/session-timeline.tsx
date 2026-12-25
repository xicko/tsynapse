import { Button } from '@tsynapse/ui';
import type { AgentSession } from '@tsynapse/api';
import { ArrowDown } from '@tamagui/lucide-icons';
import { useIsFocused } from 'expo-router';
import { useEffect, useState } from 'react';
import { Spinner, Text, View, XStack, YStack } from 'tamagui';

import { useHub } from '@/hub/hub-session';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { Activity } from '../live/activity';
import { LiveMessage } from '../live/live-message';
import { useLive } from '../live/use-live';
import { useSeenStore } from '../overview/seen-store';
import { AnswerPartText } from '../text/answer-text';

import { EventRow } from './event-row';
import { StepsRowView } from './steps/steps-row';
import { useTimeline, type EarlierEvents, type LoadedTimeline } from './timeline';
import { TimelineList } from './timeline-list';
import { gap } from './timeline-list-props';
import { timelineRows, type StoredRow, type TimelineRow } from './timeline-rows';
import { useAppVisible } from './use-app-visible';
import { useFollowEnd, type ScrollPlace } from './use-follow-end';
import { useForgetEarlier } from './use-forget-earlier';

const dayChangeCheck = 10 * 60_000;
const earlierHeight = 76;
const goingOn: readonly AgentSession['state'][] = ['working', 'waiting'];

type SessionTimelineProps = {
  readonly session: AgentSession;
  readonly standsStill: boolean;
  readonly from?: number | undefined;
};

type OutputProps = SessionTimelineProps & {
  readonly timeline: LoadedTimeline;
  readonly end: ReturnType<typeof useFollowEnd>;
};

const keyOf = ({ key }: TimelineRow) => key;

function EarlierHeader({ available, removed, loading, failed, load }: EarlierEvents) {
  return (
    <YStack minH={earlierHeight} items="center" justify="center" gap="$2">
      {loading ? <Spinner color="$color" /> : null}
      {failed && !loading ? (
        <Text role="alert" color="$dangerText">
          Could not load what happened before.
        </Text>
      ) : null}
      {available && !loading ? <Button onPress={load}>Show earlier</Button> : null}
      {available || loading ? null : (
        <Text text="center" fontSize="$1" color="$textMuted">
          {removed
            ? 'What happened before was removed because of its age'
            : 'The start of the session'}
        </Text>
      )}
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

type RowViewProps = {
  readonly session: AgentSession;
  readonly row: StoredRow;
  readonly now: number;
};

function RowView({ session, row, now }: RowViewProps) {
  switch (row.kind) {
    case 'news':
      return <NewsLine />;
    case 'answer':
      return <AnswerPartText part={row.part} />;
    case 'steps':
      return (
        <StepsRowView
          sessionId={session.id}
          row={row}
          isGoingOn={goingOn.includes(session.state)}
          now={now}
        />
      );
    case 'event': {
      const [event] = row.events;
      return <EventRow id={`${session.id}:${event.sequence.toString()}`} event={event} now={now} />;
    }
  }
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

function Output({ session, standsStill, from, timeline, end }: OutputProps) {
  const { events, pageStarts, earlier, caughtUp, full } = timeline;
  const live = useLive(session, events);
  useForgetEarlier(earlier, end);
  const { list, following, moved, held, resized, jumpToEnd } = end;
  const newest = events.at(-1)?.sequence ?? 0;
  const now = useNow(dayChangeCheck);
  const newsAfter = useNewsLine(session.id, newest, caughtUp);
  const visible = useAppVisible();
  const focused = useIsFocused();
  const looked = useLooking(session.id, newest, visible && focused && following);
  const unseen = Math.max(0, newest - looked);

  const renderRow = (row: TimelineRow) =>
    row.kind === 'live' ? (
      <LiveMessage live={live.blocks} id={row.id} block={row.block} event={row.event} />
    ) : (
      <View pt={gap}>
        <RowView session={session} row={row} now={now} />
      </View>
    );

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
        rows={timelineRows(events, { newsAfter, pageStarts, live })}
        opensAt={from === undefined ? 'end' : 'start'}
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

export function SessionTimeline({ session, standsStill, from }: SessionTimelineProps) {
  const end = useFollowEnd(from === undefined);
  const timeline = useTimeline(session.id, end.isFollowing, from);
  const { newest, full } = timeline;
  const { refetch } = newest;
  const mayGoOn = end.following && full;

  useEffect(() => {
    if (mayGoOn) void refetch();
  }, [mayGoOn, refetch]);

  return (
    <QueryView query={newest} loading="Loading output…" failed="Could not load the output">
      {() => (
        <Output
          session={session}
          standsStill={standsStill}
          from={from}
          timeline={timeline}
          end={end}
        />
      )}
    </QueryView>
  );
}
