import { t } from '@lingui/core/macro';
import { useState } from 'react';

import { DayCalendar } from './day-calendar';
import { shortDay } from './day-text';
import { HoursAndMinutes } from './hours-and-minutes';
import type { ChoosingProps } from './pick';
import { TwoParts, useHalves, type Side } from './two-parts';

export function ChooseMoment({ label, value, request, onChange }: ChoosingProps) {
  const [side, setSide] = useState<Side>('first');
  const { first: day, second: time, change } = useHalves({ value, between: 'T', onChange });
  return (
    <TwoParts
      side={side}
      names={{ first: day ? shortDay(day) : t`Day`, second: time ?? t`Time` }}
      onSide={setSide}
    >
      {side === 'first' ? (
        <DayCalendar
          takesFocus
          label={label}
          value={day}
          earliest={request.earliest?.slice(0, 10)}
          latest={request.latest?.slice(0, 10)}
          onChange={(first) => {
            change({ first });
            setSide('second');
          }}
        />
      ) : (
        <HoursAndMinutes label={label} value={time} onChange={(second) => change({ second })} />
      )}
    </TwoParts>
  );
}
