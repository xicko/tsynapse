import { useState } from 'react';

import { Clock } from '../clock';
import { SpanCalendar } from '../span-calendar';
import type { ChoosingProps } from './pick';
import { dateSpanOf, dateSpanText } from './spans';
import { TwoParts, useHalves, type Side } from './two-parts';

export function ChooseDates({ label, value, request, onChange }: ChoosingProps) {
  return (
    <SpanCalendar
      takesFocus
      label={label}
      value={dateSpanOf(value)}
      earliest={request.earliest}
      latest={request.latest}
      onFirstDay={() => onChange(undefined)}
      onChange={(span) => onChange(dateSpanText(span))}
    />
  );
}

export function ChooseTimes({ label, value, onChange }: ChoosingProps) {
  const [side, setSide] = useState<Side>('first');
  const { first: from, second: to, change } = useHalves({ value, between: '/', onChange });
  return (
    <TwoParts
      side={side}
      names={{ first: from ? `From ${from}` : 'From', second: to ? `To ${to}` : 'To' }}
      onSide={setSide}
    >
      {side === 'first' ? (
        <Clock label={`${label}, from`} value={from} onChange={(first) => change({ first })} />
      ) : (
        <Clock label={`${label}, to`} value={to} onChange={(second) => change({ second })} />
      )}
    </TwoParts>
  );
}
