import type { DaysCalendarProps } from './parts/several-days';
import { whenLoaded } from './parts/when-loaded';

export const DaysCalendar = whenLoaded<DaysCalendarProps>(
  async () => (await import('./parts/choosing')).SeveralDays,
);
