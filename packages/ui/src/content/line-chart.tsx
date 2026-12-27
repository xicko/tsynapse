import { lazy, Suspense } from 'react';

import { SmoothHeight } from '../components/reveal';

import type { LineChartProps } from './chart/drawn-line-chart';
import type { Line } from './chart/points';
import { InsteadOfRows } from './shown/instead';

export type { Line };

const DrawnLineChart = lazy(async () => {
  const drawn = await import('./chart/drawn-line-chart');
  return { default: drawn.DrawnLineChart };
});

export function LineChart(props: LineChartProps) {
  return (
    <SmoothHeight>
      <Suspense
        fallback={
          <InsteadOfRows busy empty={props.empty} problem={undefined} onRetry={undefined} />
        }
      >
        <DrawnLineChart {...props} />
      </Suspense>
    </SmoothHeight>
  );
}
