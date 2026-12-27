import { t } from '@lingui/core/macro';
import type { AgentAccount } from '@tsynapse/api';
import { useMemo } from 'react';

import { linesOfLimits } from './day-lines';
import { useLimitDays } from './day-queries';
import { DaysChart } from './days-chart';

const inPercent = (points: number) => `${Number(points.toFixed(points < 10 ? 1 : 0))}%`;

type LimitDaysProps = { readonly account: Pick<AgentAccount, 'id' | 'limits'> };

export function LimitDays({ account: { id, limits } }: LimitDaysProps) {
  const query = useLimitDays();
  const { data } = query;
  const lines = useMemo(() => data && linesOfLimits(data, id, limits), [data, id, limits]);
  return (
    <DaysChart
      label={t`Used of the limits on each day`}
      empty={t`Nothing is known of these days yet.`}
      format={inPercent}
      lines={lines}
      query={query}
    />
  );
}
