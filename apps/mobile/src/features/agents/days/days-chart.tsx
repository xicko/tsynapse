import { LineChart, type Line } from '@tsynapse/ui/content/line-chart';
import type { ComponentProps } from 'react';

import { problemOf } from '@/hub/failure';

type DaysChartProps = Pick<ComponentProps<typeof LineChart>, 'label' | 'empty' | 'format'> & {
  readonly lines: readonly Line[] | undefined;
  readonly query: { readonly error: unknown; readonly refetch: () => unknown };
};

const nothing: readonly Line[] = [];

export function DaysChart({ lines, query: { error, refetch }, ...look }: DaysChartProps) {
  return (
    <LineChart
      {...look}
      lines={lines ?? nothing}
      busy={!lines && !error}
      problem={problemOf(error)}
      onRetry={() => void refetch()}
    />
  );
}
