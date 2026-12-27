import type { SpanCalendarProps } from './parts/span-days';
import { whenLoaded } from './parts/when-loaded';

export const SpanCalendar = whenLoaded<SpanCalendarProps>(
  async () => (await import('./parts/choosing')).SpanDays,
);
