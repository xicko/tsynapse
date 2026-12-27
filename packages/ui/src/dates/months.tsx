import type { MonthsProps } from './parts/twelve-months';
import { whenLoaded } from './parts/when-loaded';

export const Months = whenLoaded<MonthsProps>(
  async () => (await import('./parts/choosing')).TwelveMonths,
);
