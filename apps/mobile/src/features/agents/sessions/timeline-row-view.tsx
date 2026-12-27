import { t } from '@lingui/core/macro';
import { Line } from '@tsynapse/ui/show/line';

import type { Helpers } from '../helpers/helper-queries';
import { HelperRow } from '../helpers/helper-row';
import { AnswerPartText } from '../text/answer-text';

import { EventRow } from './event-row';
import { StepsRowView } from './steps/steps-row';
import type { StoredRow } from './timeline-rows';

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
      return <Line tone="info" label={t`Since you looked`} />;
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
      return (
        <EventRow
          id={`${id}:${event.sequence.toString()}`}
          event={event}
          isUnread={isGoingOn && row.isUnread}
          now={now}
        />
      );
    }
  }
}
