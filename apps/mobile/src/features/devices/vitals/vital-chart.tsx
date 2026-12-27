import { useMemo } from 'react';

import { HistoryChart } from '../history/history-chart';
import type { Period } from '../history/periods';

import { chartOf, type VitalPart } from './vital-line';
import { useVitalHistory } from './vital-queries';
import { formatOf } from './vital-words';

type VitalChartProps = {
  readonly deviceId: string;
  readonly part: VitalPart;
  readonly label: string;
  readonly period: Period;
  readonly onPeriod: (period: Period) => void;
};

export function VitalChart({ deviceId, part, ...choice }: VitalChartProps) {
  const history = useVitalHistory(deviceId, choice.period);
  const { data } = history;
  const shown = useMemo(() => data && chartOf(part, data), [part, data]);
  return (
    <HistoryChart
      {...shown}
      {...choice}
      lines={shown?.lines}
      history={history}
      format={formatOf[part]}
    />
  );
}
