import { whenLoaded } from '../components/when-loaded';

import type { SpanCalendarProps } from './parts/span-days';

export const SpanCalendar = whenLoaded<SpanCalendarProps>(
  async () => (await import('./parts/choosing')).SpanDays,
);
