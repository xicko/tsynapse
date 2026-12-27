import { Segments } from '@tsynapse/ui/choices/segments';
import { LineChart, type Line } from '@tsynapse/ui/content/line-chart';
import type { ComponentProps } from 'react';
import { YStack } from 'tamagui';

import { problemOf } from '@/hub/failure';

import { allPeriods, choicesOf, saidOf, type Period } from './periods';

type ChartProps = ComponentProps<typeof LineChart>;

type HistoryChartProps = Omit<ChartProps, 'lines' | 'empty' | 'busy' | 'problem' | 'onRetry'> & {
  readonly lines: readonly Line[] | undefined;
  readonly periods?: readonly Period[];
  readonly period: Period;
  readonly onPeriod: (period: Period) => void;
  readonly history: {
    readonly error: unknown;
    readonly isPlaceholderData: boolean;
    readonly refetch: () => unknown;
  };
};

const nothing: readonly Line[] = [];

export function HistoryChart({
  label,
  lines,
  periods = allPeriods,
  period,
  onPeriod,
  history: { error, isPlaceholderData, refetch },
  ...look
}: HistoryChartProps) {
  return (
    <YStack gap="$3">
      <Segments
        label="How far back"
        choices={choicesOf(periods)}
        selected={period}
        onSelect={onPeriod}
      />
      <LineChart
        {...look}
        label={`${label} in ${saidOf(period)}`}
        lines={lines ?? nothing}
        empty={`Nothing is known of ${saidOf(period)}.`}
        busy={(!lines && !error) || isPlaceholderData}
        problem={problemOf(error)}
        onRetry={() => void refetch()}
      />
    </YStack>
  );
}
