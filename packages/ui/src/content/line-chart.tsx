import { SmoothHeight } from '../components/reveal';
import { whenLoaded } from '../components/when-loaded';

import type { LineChartProps } from './chart/drawn-line-chart';
import type { Line } from './chart/points';
import { InsteadOfRows } from './shown/instead';

export type { Line };

const DrawnWhenLoaded = whenLoaded<LineChartProps>(
  async () => (await import('./chart/drawn-line-chart')).DrawnLineChart,
  ({ empty }) => <InsteadOfRows busy empty={empty} problem={undefined} onRetry={undefined} />,
);

export function LineChart(props: LineChartProps) {
  return (
    <SmoothHeight>
      <DrawnWhenLoaded {...props} />
    </SmoothHeight>
  );
}
