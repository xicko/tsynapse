import { scale } from '@tsynapse/ui';
import { Text, View, XStack } from 'tamagui';

import type { Helpers } from '../helpers/helper-queries';
import { HelperRow } from '../helpers/helper-row';
import { AnswerPartText } from '../text/answer-text';

import { EventRow } from './event-row';
import { StepsRowView } from './steps/steps-row';
import type { StoredRow } from './timeline-rows';

function NewsLine() {
  return (
    <XStack items="center" gap="$3">
      <View flex={1} height={scale.line.hairline} bg="$info" />
      <Text role="heading" fontSize="$1" fontWeight="600" color="$infoText">
        Since you looked
      </Text>
      <View flex={1} height={scale.line.hairline} bg="$info" />
    </XStack>
  );
}

type TimelineRowViewProps = {
  readonly id: string;
  readonly sessionId: string;
  readonly row: StoredRow;
  readonly helpers: Helpers | undefined;
  readonly isGoingOn: boolean;
  readonly now: number;
};

export function TimelineRowView(props: TimelineRowViewProps) {
  const { id, sessionId, row, helpers, isGoingOn, now } = props;
  switch (row.kind) {
    case 'news':
      return <Line tone="info" label="Since you looked" />;
    case 'answer':
      return <AnswerPartText part={row.part} />;
    case 'helper': {
      const [start] = row.events;
      return (
        <HelperRow sessionId={sessionId} start={start} helper={helpers?.byId.get(start.helperId)} />
      );
    }
    case 'steps':
      return <StepsRowView sessionId={id} row={row} isGoingOn={isGoingOn} now={now} />;
    case 'event': {
      const [event] = row.events;
      return <EventRow id={`${id}:${event.sequence.toString()}`} event={event} now={now} />;
    }
  }
}
