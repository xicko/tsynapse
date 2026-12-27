import { useMemo, useState } from 'react';

import { formatBytes } from '@/features/files/file-facts';

import { roomOver, useDiskHistory } from './disk-history';
import { HistoryChart } from './history-chart';
import type { Period } from './periods';

type DiskChartProps = {
  readonly deviceId: string;
  readonly disk: string | undefined;
  readonly label: string;
};

export function DiskChart({ deviceId, disk, label }: DiskChartProps) {
  const [period, setPeriod] = useState<Period>('week');
  const history = useDiskHistory(deviceId, period);
  const { data } = history;
  const shown = useMemo(() => data && roomOver(data, disk), [data, disk]);
  return (
    <HistoryChart
      {...shown}
      label={label}
      lines={shown?.lines}
      period={period}
      onPeriod={setPeriod}
      history={history}
      format={formatBytes}
    />
  );
}
