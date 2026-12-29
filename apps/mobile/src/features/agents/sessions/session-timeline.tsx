import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { Line } from '@tsynapse/ui/show/line';
import { useIsFocused } from 'expo-router';
import { useEffect, useEffectEvent, useMemo, useState } from 'react';
import { View } from 'tamagui';

import { useAwaited } from '@/queries/awaited-parts';
import { QueryView } from '@/queries/query-view';
import { useToday } from '@/time/use-now';

import { AnswerForksOf } from '../forks/answer-forks';
import { ForkOrigin } from '../forks/fork-links';
import { useHelpers } from '../helpers/helper-queries';
import { Activity } from '../live/activity';
import { LiveMessage } from '../live/live-message';
import { useLive } from '../live/use-live';
import { NextMessage } from '../next-message/next-message';
import { AnswerOpinionsOf } from '../opinions/answer-opinions';
import { newestRunning, shownRows } from '../shown/shown-rows';
import { useShownWorkStore } from '../shown/shown-work';
import { useFillView } from '../shown/use-fill-view';
import { useKeepPlace } from '../shown/use-keep-place';
import { useShownKey } from '../shown/use-shown-key';
import { useFoldingHead, useHoldsHead } from '../room/room-to-read';
import type { FoldedRow } from '../rewind/forgotten';
import { ForgottenRow } from '../rewind/forgotten-row';
import { RewindsOf } from '../rewind/rewinds';
import { useForgotten } from '../rewind/use-forgotten';

import { createArrivals } from './arrivals';
import { ArrivingRow } from './arriving-row';
import { EarlierHeader } from './earlier-header';
import { LatestButton } from './latest-button';
import { useSoughtLetter } from './letters/use-sought-letter';
import { StepsFrom } from './steps/whole-step';
import { useTimeline, type LoadedTimeline } from './timeline';
import { TimelineList } from './timeline-list';
import { gap } from './timeline-list-props';
import { TimelineRowView } from './timeline-row-view';
import { timelineRows } from './timeline-rows';
import { eventsOfSession } from './timeline-sources';
import { useAppVisible } from './use-app-visible';
import { useFollowEnd, type ScrollPlace } from './use-follow-end';
import { useForgetEarlier } from './use-forget-earlier';
import { useLooking, useNewsLine } from './use-looking';

const goingOn: readonly AgentSession['state'][] = ['working', 'waiting'];

type SessionTimelineProps = {
  readonly session: AgentSession;
  readonly standsStill: boolean;
  readonly from?: number | undefined;
  readonly isShown?: boolean | undefined;
};

type OutputProps = SessionTimelineProps & {
  readonly timeline: LoadedTimeline;
  readonly end: ReturnType<typeof useFollowEnd>;
};

const keyOf = ({ key }: FoldedRow) => key;

const arrivalsForEach = () => ({
  answers: createArrivals(),
  steps: createArrivals(),
  everything: createArrivals(),
});

const countNewer = (rows: readonly FoldedRow[], looked: number) =>
  rows.reduce(
    (count, { events }) => count + events.filter(({ sequence }) => sequence > looked).length,
    0,
  );

function latestLabel(unseen: number, full: boolean): string {
  if (unseen === 0) return t`Latest`;
  return full ? t`${unseen}+ new` : t`${unseen} new`;
}

function Output({ session, standsStill, from, isShown = true, timeline, end }: OutputProps) {
  const { events, pageStarts, earlier, caughtUp, full } = timeline;
  const live = useLive(session, events);
  useForgetEarlier(earlier, end);
  useSoughtLetter(session.id, events, from);
  const { list, following, moved, held, jumpToEnd } = end;
  const head = useFoldingHead();
  useHoldsHead('reading further up', !following);
  const newest = events.at(-1)?.sequence ?? 0;
  const today = useToday();
  const newsAfter = useNewsLine(session, newest, caughtUp);
  const visible = useAppVisible();
  const focused = useIsFocused();
  const isSeen = isShown && visible && focused;
  const looked = useLooking(session, newest, isSeen && following);
  const hasHelpers = events.some(({ helperId }) => helperId);
  const { data: helpers } = useHelpers(session.id, hasHelpers);

  const shown = useShownWorkStore((state) => state.shown);
  const all = timelineRows(events, { newsAfter, pageStarts, live });
  const flat = shownRows(all, shown, from);
  const { rows, toggle } = useForgotten(session, flat, from);
  const unseen = countNewer(rows, looked);
  useKeepPlace(rows, end);
  useShownKey(focused && isShown);
  const resized = useFillView(earlier, end);
  const [{ [shown]: arrivals }] = useState(arrivalsForEach);
  const keys = rows.map(keyOf);
  const newKeys = arrivals.newIn(keys);
  const lastKey = keys.at(-1);
  const sawRows = useEffectEvent(() => arrivals.saw(keys));
  useEffect(() => sawRows(), [lastKey]);

  const renderStored = (row: Exclude<FoldedRow, { kind: 'live' }>) => {
    if (row.kind === 'forgotten') {
      return <ForgottenRow isOpen={row.isOpen} onToggle={() => toggle(row.part)} />;
    }
    if (row.kind === 'forgottenEnd') return <Line label={t`The session continues here`} />;
    return (
      <TimelineRowView
        id={session.id}
        sessionId={session.id}
        row={row}
        helpers={helpers}
        isGoingOn={goingOn.includes(session.state)}
        now={today}
      />
    );
  };

  const renderRow = (row: FoldedRow) =>
    row.kind === 'live' ? (
      <LiveMessage live={live.blocks} id={row.id} block={row.block} event={row.event} />
    ) : (
      <ArrivingRow key={shown} id={row.key} arrivals={arrivals} isNew={newKeys.includes(row.key)}>
        <View pt={row.kind === 'helper' && row.isBelowAnother ? 0 : gap}>{renderStored(row)}</View>
      </ArrivingRow>
    );

  const onMoved = (place: ScrollPlace) => {
    const movedUp = moved(place);
    if (movedUp && place.offset < place.viewport && earlier.available && !earlier.failed) {
      earlier.load();
    }
  };

  return (
    <View flex={1}>
      <TimelineList<FoldedRow>
        ref={list}
        rows={rows}
        opensAt={from === undefined ? 'end' : 'start'}
        follows={following}
        keyOf={keyOf}
        renderRow={renderRow}
        header={
          <EarlierHeader
            earlier={earlier}
            start={t`The start of the session`}
            removed={t`What happened before was removed because of its age`}
            origin={<ForkOrigin session={session} />}
          />
        }
        footer={
          <Activity
            session={session}
            events={events}
            step={newestRunning(all)}
            standsStill={standsStill}
            live={live}
            isSeen={isSeen}
          />
        }
        onMoved={onMoved}
        onHeld={(isHeld) => {
          head?.hold('finger', isHeld);
          held(isHeld);
        }}
        onResized={resized}
      />
      <NextMessage session={session} isAtEnd={following} />
      {following ? null : (
        <LatestButton onPress={jumpToEnd}>{latestLabel(unseen, full)}</LatestButton>
      )}
    </View>
  );
}

export function SessionTimeline({ session, standsStill, from, isShown }: SessionTimelineProps) {
  const end = useFollowEnd(from === undefined);
  const source = useMemo(() => eventsOfSession(session.id), [session.id]);
  const timeline = useTimeline(source, end.isFollowing, from);
  const { newest, full } = timeline;
  const { refetch } = newest;
  const mayGoOn = end.following && full;
  useAwaited(newest.isLoading);

  useEffect(() => {
    if (mayGoOn) void refetch();
  }, [mayGoOn, refetch]);

  return (
    <QueryView query={newest} loading={t`Loading output…`} failed={t`Could not load the output`}>
      {() => (
        <StepsFrom value={source}>
          <AnswerForksOf session={session} events={timeline.events}>
            <AnswerOpinionsOf session={session}>
              <RewindsOf session={session}>
                <Output
                  session={session}
                  standsStill={standsStill}
                  from={from}
                  isShown={isShown}
                  timeline={timeline}
                  end={end}
                />
              </RewindsOf>
            </AnswerOpinionsOf>
          </AnswerForksOf>
        </StepsFrom>
      )}
    </QueryView>
  );
}
