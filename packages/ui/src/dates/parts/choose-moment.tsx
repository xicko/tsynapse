import { useState } from 'react';

import { Calendar } from '../calendar';
import { Clock } from '../clock';
import { shortDay } from './day-text';
import type { ChoosingProps } from './pick';
import { TwoParts, useHalves, type Side } from './two-parts';

export function ChooseMoment({ label, value, request, onChange }: ChoosingProps) {
  const [side, setSide] = useState<Side>('first');
  const { first: day, second: time, change } = useHalves({ value, between: 'T', onChange });
  return (
    <TwoParts
      side={side}
      names={{ first: day ? shortDay(day) : 'Day', second: time ?? 'Time' }}
      onSide={setSide}
    >
      {side === 'first' ? (
        <Calendar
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
        <Clock label={label} value={time} onChange={(second) => change({ second })} />
      )}
    </TwoParts>
  );
}
