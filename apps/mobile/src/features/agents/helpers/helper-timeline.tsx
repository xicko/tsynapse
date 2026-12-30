import { t } from '@lingui/core/macro';
import type { AgentHelper } from '@tsynapse/api';
import { scale, StateRing } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import { useEffect, useMemo } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { spaceBelow } from '@/components/page-column';
import { PlainText } from '@/components/plain-text-view';
import { QueryView } from '@/queries/query-view';
import { useToday } from '@/time/use-now';

import { EarlierHeader } from '../sessions/earlier-header';
import { LatestButton } from '../sessions/latest-button';
import { spaceAbove } from '../sessions/row-space';
import { SoftEnds } from '../sessions/soft-ends';
import { StepsFrom } from '../sessions/steps/whole-step';
import { useTimeline, type LoadedTimeline } from '../sessions/timeline';
import { TimelineList } from '../sessions/timeline-list';
import { TimelineRowView } from '../sessions/timeline-row-view';
import { timelineRows, type TimelineRow } from '../sessions/timeline-rows';
import { eventsOfHelper } from '../sessions/timeline-sources';
import { useFollowEnd } from '../sessions/use-follow-end';
import { useForgetEarlier } from '../sessions/use-forget-earlier';
import { shownRows } from '../shown/shown-rows';
import { useShownWorkStore } from '../shown/shown-work';
import { useKeepPlace } from '../shown/use-keep-place';
import { useShownKey } from '../shown/use-shown-key';
import { TalkText } from '../text/answer/text-sizes';

import type { Helpers } from './helper-queries';
import { HelperTask } from './helper-task';
import { endingOf, signOf } from './helper-words';

const lineHeight = scale.size.true;

const keyOf = ({ key }: TimelineRow) => key;

type HelperTimelineProps = {
  readonly sessionId: string;
  readonly helper: AgentHelper;
  readonly task: string;
  readonly helpers: Helpers | undefined;
};

type StepsProps = HelperTimelineProps & {
  readonly timeline: LoadedTimeline;
  readonly end: ReturnType<typeof useFollowEnd>;
};

function State({ helper }: { readonly helper: AgentHelper }) {
  return (
    <XStack items="center" gap="$2" minH={lineHeight} mb={spaceBelow}>
      <StateRing state={signOf(helper)} />
      <PlainText
        flex={1}
        minW={0}
        fontSize="$2"
        color={helper.state === 'failed' ? '$dangerText' : '$textMuted'}
      >
        {endingOf(helper) ?? t`Working`}
      </PlainText>
    </XStack>
  );
}

function Steps({ sessionId, helper, task, helpers, timeline, end }: StepsProps) {
  const { events, pageStarts, earlier } = timeline;
  const { list, following, moved, held, resized, jumpToEnd } = end;
  const today = useToday();
  useForgetEarlier(earlier, end);
  const shown = useShownWorkStore((state) => state.shown);
  const rows = shownRows(timelineRows(events, { pageStarts }), shown);
  useKeepPlace(rows, end);
  useShownKey(useIsFocused());

  const renderRow = (row: TimelineRow) => {
    if (row.kind === 'live') return <View />;
    const [event] = row.events;
    return (
      <View key={shown} pt={spaceAbove(row)}>
        {row.kind === 'event' && event?.kind === 'prompt' ? (
          <HelperTask id={`${helper.id}:${event.sequence.toString()}`} title={t`Then asked to do`}>
            {event.text ?? ''}
          </HelperTask>
        ) : (
          <TimelineRowView
            id={helper.id}
            sessionId={sessionId}
            row={row}
            helpers={helpers}
            isGoingOn={helper.state === 'working'}
            now={today}
          />
        )}
      </View>
    );
  };

  return (
    <View flex={1}>
      <TalkText>
        <TimelineList<TimelineRow>
          ref={list}
          rows={rows}
          opensAt="end"
          follows={following}
          keyOf={keyOf}
          renderRow={renderRow}
          header={
            <YStack>
              <HelperTask id={`${helper.id}:task`} title={t`Asked by the agent to do`}>
                {task}
              </HelperTask>
              <EarlierHeader
                earlier={earlier}
                start={t`The start of the helper`}
                removed={t`Its first steps were removed to save space`}
              />
            </YStack>
          }
          footer={<State helper={helper} />}
          onMoved={(place) => {
            const movedUp = moved(place);
            if (movedUp && place.offset < place.viewport && earlier.available && !earlier.failed) {
              earlier.load();
            }
          }}
          onHeld={held}
          onResized={resized}
        />
      </TalkText>
      <SoftEnds />
      {following ? null : <LatestButton onPress={jumpToEnd}>{t`Latest`}</LatestButton>}
    </View>
  );
}

export function HelperTimeline(props: HelperTimelineProps) {
  const { sessionId, helper } = props;
  const end = useFollowEnd();
  const source = useMemo(() => eventsOfHelper(sessionId, helper.id), [sessionId, helper.id]);
  const timeline = useTimeline(source, end.isFollowing);
  const { newest, full } = timeline;
  const { refetch } = newest;
  const mayGoOn = end.following && full;

  useEffect(() => {
    if (mayGoOn) void refetch();
  }, [mayGoOn, refetch]);

  return (
    <QueryView query={newest} loading={t`Loading its steps…`} failed={t`Could not load its steps`}>
      {() => (
        <StepsFrom value={source}>
          <Steps {...props} timeline={timeline} end={end} />
        </StepsFrom>
      )}
    </QueryView>
  );
}
