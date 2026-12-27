import { t } from '@lingui/core/macro';
import type { BatteryHistory, Device } from '@tsynapse/api';
import { Text, withoutPicture } from '@tsynapse/ui';
import { useMemo, useState } from 'react';
import { YStack } from 'tamagui';

import { percentShown } from '@/features/agents/load/load-words';
import { useNode } from '@/features/nodes/nodes-queries';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { FactRow } from '../fact-section';
import { HistoryChart } from '../history/history-chart';
import { askedFor, type Period } from '../history/periods';
import { useVitalHistory } from '../vitals/vital-queries';

import { levelsOf } from './battery-levels';
import { fastFalls, type Fall } from './fast-falls';
import { useBatteryHistory } from './use-battery-history';

const dayOrWeek = ['day', 'week'] as const satisfies readonly Period[];

type FallsProps = {
  readonly falls: readonly Fall[];
  readonly workIn?: ((fall: Fall) => number | undefined) | undefined;
};

function Falls({ falls, workIn }: FallsProps) {
  const now = useNow();
  return (
    <YStack>
      <Text fontSize="$2" fontWeight="600" color="$textMuted">{t`Fell fastest`}</Text>
      {falls.map((fall) => {
        const { from, until, high, low } = fall;
        const work = workIn?.(fall);
        const fell = t`${high}% to ${low}%`;
        return (
          <FactRow
            key={from}
            label={`${clockTime(from, now)} – ${clockTime(until, until)}`}
            icon={withoutPicture('a list of times, all the same')}
            value={
              work === undefined
                ? fell
                : t`${fell}, processor ${{ percentShown: percentShown(work) }}`
            }
          />
        );
      })}
    </YStack>
  );
}

function FallsOfComputer({ deviceId, falls }: FallsProps & { readonly deviceId: string }) {
  const { data } = useVitalHistory(deviceId, 'week');
  const workIn = ({ from, until }: Fall) => {
    if (!data) return undefined;
    const during = data.items.flatMap(({ minute, processor }) => {
      const at = Date.parse(minute);
      return processor !== undefined && at >= from && at < until + data.step ? [processor] : [];
    });
    return during.length > 0
      ? during.reduce((sum, one) => sum + one, 0) / during.length
      : undefined;
  };
  return <Falls falls={falls} workIn={workIn} />;
}

function FallsOf({ device, history }: BatteryChartProps & { readonly history: BatteryHistory }) {
  const falls = useMemo(() => fastFalls(history), [history]);
  const node = useNode(device.id);
  if (falls.length === 0) return null;
  return node ? <FallsOfComputer deviceId={device.id} falls={falls} /> : <Falls falls={falls} />;
}

type BatteryChartProps = { readonly device: Device };

export function BatteryChart({ device }: BatteryChartProps) {
  const [period, setPeriod] = useState<Period>('week');
  const history = useBatteryHistory(device.id);
  const { data } = history;
  const shown = useMemo(() => data && levelsOf(data, askedFor(period).minutes), [data, period]);
  return (
    <YStack gap="$4">
      <HistoryChart
        {...shown}
        label={t`Battery`}
        lines={shown?.lines}
        periods={dayOrWeek}
        period={period}
        onPeriod={setPeriod}
        history={history}
        format={percentShown}
      />
      {data ? <FallsOf device={device} history={data} /> : null}
    </YStack>
  );
}
