import { Card } from '@tsynapse/ui';
import { BarChart } from '@tsynapse/ui/content/bar-chart';
import { type Line, LineChart } from '@tsynapse/ui/content/line-chart';
import { ThinLine } from '@tsynapse/ui/content/thin-line';
import { useMemo } from 'react';
import { YStack } from 'tamagui';

import type { SomeExamples } from '../../catalog';
import { nothingHappens, type ShownProps } from '../../example';
import type { MockData } from '../../mock-data';
import { mockNow } from '../../mock-parts';

const minute = 60_000;

const day = 24 * 60 * minute;

const megabytes = (value: number) => `${value.toFixed(1)} MB/s`;

function pointsFrom(count: number, share: number, step: number, offset = 0) {
  const until = step === day ? new Date(mockNow).setHours(0, 0, 0, 0) : mockNow - (mockNow % step);
  return Array.from({ length: count }, (_, index) => {
    const turn = index / 9 + offset;
    const value = 12 * share * (1.2 + Math.sin(turn) + Math.sin(turn * 2.7) / 3);
    const isKnown = index % 47 < 38 || count < 40;
    return { at: until - (count - 1 - index) * step, value: isKnown ? value : undefined };
  });
}

const amountOf = ({ items }: MockData) => (items.length === 1 ? 1 : items.length * 12);

function linesFrom(data: MockData, names: readonly string[]): readonly Line[] {
  return names.map((name, index) => ({
    name,
    points: pointsFrom(amountOf(data), data.share / (index + 1), 5 * minute, index),
  }));
}

function LineCharts({ data }: ShownProps) {
  const several = useMemo(
    () =>
      linesFrom(
        data,
        data.items.slice(0, 5).map(({ title }) => title),
      ),
    [data],
  );
  const one = useMemo(
    (): readonly Line[] => [
      { name: 'Requests', points: pointsFrom(30, data.count, day).map(whole) },
    ],
    [data],
  );
  return (
    <YStack gap="$4">
      <Card>
        <LineChart label="Network" lines={several} format={megabytes} empty="No values yet" />
      </Card>
      <Card>
        <LineChart label="Requests of each day" lines={one} empty="No values yet" />
      </Card>
    </YStack>
  );
}

const whole = ({ at, value }: Line['points'][number]) => ({
  at,
  value: value === undefined ? undefined : Math.round(value),
});

const known: readonly Line[] = [{ name: 'Received', points: pointsFrom(60, 0.4, minute) }];

const nothing: readonly Line[] = [];

const BusyLineCharts = () => (
  <YStack gap="$4">
    <Card>
      <LineChart busy label="Being read again" lines={known} empty="No values yet" />
    </Card>
    <Card>
      <LineChart busy label="The first time" lines={nothing} empty="No values yet" />
    </Card>
  </YStack>
);

const LineChartWithProblem = ({ data }: ShownProps) => (
  <Card>
    <LineChart
      label="From before"
      lines={known}
      empty="No values yet"
      problem={data.problem}
      onRetry={nothingHappens}
    />
  </Card>
);

const EmptyLineChart = () => (
  <Card>
    <LineChart label="Nothing yet" lines={nothing} empty="No values yet" />
  </Card>
);

const barsFrom = (data: MockData) =>
  data.items.slice(0, 8).map(({ key, title }, index) => ({
    key,
    name: title,
    value: Math.round((data.count * 40) / (index + 1)),
  }));

const BarCharts = ({ data }: ShownProps) => (
  <Card>
    <BarChart label="Files of each computer" bars={barsFrom(data)} empty="No files yet" />
  </Card>
);

const BusyBarCharts = ({ data }: ShownProps) => (
  <YStack gap="$4">
    <Card>
      <BarChart
        busy
        label="Bars that are read again"
        bars={barsFrom(data).slice(0, 2)}
        empty="No files yet"
      />
    </Card>
    <Card>
      <BarChart busy label="Bars for the first time" bars={[]} empty="No files yet" />
    </Card>
  </YStack>
);

const BarChartWithProblem = ({ data }: ShownProps) => (
  <Card>
    <BarChart
      label="Bars from before"
      bars={barsFrom(data).slice(0, 2)}
      empty="No files yet"
      problem={data.problem}
      onRetry={nothingHappens}
    />
  </Card>
);

const EmptyBarChart = () => (
  <Card>
    <BarChart label="No bars yet" bars={[]} empty="No files yet" />
  </Card>
);

function ThinLines({ data }: ShownProps) {
  const points = useMemo(() => pointsFrom(60, data.share, minute), [data]);
  return (
    <Card>
      <ThinLine points={points} />
    </Card>
  );
}

const cannotBeOff = 'a chart shows, and there is nothing to turn off';

export const drawn = {
  LineChart: {
    Shown: LineCharts,
    states: {
      disabled: cannotBeOff,
      busy: BusyLineCharts,
      error: LineChartWithProblem,
      empty: EmptyLineChart,
    },
  },
  BarChart: {
    Shown: BarCharts,
    states: {
      disabled: cannotBeOff,
      busy: BusyBarCharts,
      error: BarChartWithProblem,
      empty: EmptyBarChart,
    },
  },
  ThinLine: { Shown: ThinLines, states: 'only shows' },
} satisfies SomeExamples<'charts'>;
