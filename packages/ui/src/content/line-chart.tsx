import { ChartLine, Table } from '@tamagui/lucide-icons';
import { useCallback, useMemo, useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { IconButton } from '../components/icon-button';
import { Reveal, SmoothHeight } from '../components/reveal';
import { Swap } from '../components/swap';
import { faded } from '../theme/faded';
import { oneOff } from '../theme/one-off';

import { LinePlot } from './chart/line-plot';
import { planOf } from './chart/plan';
import type { Line } from './chart/points';
import type { Range } from './chart/range';
import { inWords, Readout } from './chart/readout';
import { useReading } from './chart/use-reading';
import { ValuesTable } from './chart/values-table';
import { whenOf } from './chart/words-of-time';
import { InsteadOfRows, ProblemWithRetry } from './shown/instead';

export type { Line };

type LineChartProps = Range & {
  readonly label: string;
  readonly lines: readonly Line[];
  readonly empty: string;
  readonly format?: (value: number) => string;
  readonly busy?: boolean;
  readonly problem?: string | undefined;
  readonly onRetry?: () => void;
};

const height = oneOff(176, 'a line needs room to go up and down');
const edge = 5;
const inFull = (value: number) => value.toLocaleString('en');

export function LineChart({
  label,
  lines,
  empty,
  from,
  until,
  low,
  high,
  longestStep,
  format = inFull,
  busy = false,
  problem,
  onRetry,
}: LineChartProps) {
  const [width, setWidth] = useState(0);
  const [isTable, setTable] = useState(false);
  const plan = useMemo(
    () => planOf(lines, { from, until, low, high, longestStep }, { width, height, edge }),
    [lines, from, until, low, high, longestStep, width],
  );
  const { moments } = plan;
  const timeOf = useCallback(
    (at: number) =>
      whenOf(
        at,
        moments.map((moment) => moment.at),
      ),
    [moments],
  );
  const { index, isRead, read, moment } = useReading(plan);
  if (!moment) {
    return (
      <SmoothHeight>
        <InsteadOfRows busy={busy} problem={problem} empty={empty} onRetry={onRetry} />
      </SmoothHeight>
    );
  }
  const shown = { when: timeOf(moment.at), lines, moment, format };
  return (
    <SmoothHeight>
      <YStack role="figure" aria-label={label} aria-busy={busy}>
        <Reveal open={Boolean(problem)}>
          <ProblemWithRetry problem={problem} onRetry={onRetry} />
        </Reveal>
        <YStack
          gap="$3"
          animation="quick"
          animateOnly={['opacity']}
          opacity={busy ? faded.waiting : 1}
        >
          <XStack gap="$2">
            <Readout {...shown} />
            <IconButton
              large
              label={isTable ? 'Show as a line' : 'Show as a table'}
              icon={isTable ? ChartLine : Table}
              iconColor="$textMuted"
              onPress={() => setTable(!isTable)}
            />
          </XStack>
          <Swap at={isTable ? 'table' : 'line'}>
            {isTable ? (
              <ValuesTable
                label={label}
                lines={lines}
                moments={moments}
                format={format}
                whenOf={timeOf}
              />
            ) : (
              <LinePlot
                label={label}
                said={inWords(shown)}
                plan={plan}
                width={width}
                height={height}
                index={index}
                isRead={isRead}
                format={format}
                onRead={read}
                onWidth={setWidth}
              />
            )}
          </Swap>
        </YStack>
      </YStack>
    </SmoothHeight>
  );
}
