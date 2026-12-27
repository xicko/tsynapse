import { whenLoaded } from '../components/when-loaded';

import type { MonthsProps } from './parts/twelve-months';

export const Months = whenLoaded<MonthsProps>(
  async () => (await import('./parts/choosing')).TwelveMonths,
);
