import type { AgentAccount } from '@tsynapse/api';
import { useMemo } from 'react';

import { linesOfLimits } from './day-lines';
import { useLimitDays } from './day-queries';
import { DaysChart } from './days-chart';

const inPercent = (points: number) => `${points < 10 ? points.toFixed(1) : Math.round(points)}%`;

type LimitDaysProps = { readonly account: Pick<AgentAccount, 'id' | 'limits'> };

export function LimitDays({ account: { id, limits } }: LimitDaysProps) {
  const query = useLimitDays();
  const { data } = query;
  const lines = useMemo(() => data && linesOfLimits(data, id, limits), [data, id, limits]);
  return (
    <DaysChart
      label="Used of the limits on each day"
      empty="Nothing was used in the last 7 days, or it was not read yet."
      format={inPercent}
      lines={lines}
      query={query}
    />
  );
}
