import { t } from '@lingui/core/macro';
import { useState } from 'react';

import { HoursAndMinutes } from './hours-and-minutes';
import type { ChoosingProps } from './pick';
import { SpanDays } from './span-days';
import { dateSpanOf, dateSpanText } from './spans';
import { TwoParts, useHalves, type Side } from './two-parts';

export function ChooseDates({ label, value, request, onChange }: ChoosingProps) {
  return (
    <SpanDays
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
      names={{
        first: from ? t`From ${from}` : t({ message: 'From', context: 'a span begins' }),
        second: to ? t`To ${to}` : t({ message: 'To', context: 'a span ends' }),
      }}
      onSide={setSide}
    >
      {side === 'first' ? (
        <HoursAndMinutes
          label={t`${label}, from`}
          value={from}
          onChange={(first) => change({ first })}
        />
      ) : (
        <HoursAndMinutes
          label={t`${label}, to`}
          value={to}
          onChange={(second) => change({ second })}
        />
      )}
    </TwoParts>
  );
}
