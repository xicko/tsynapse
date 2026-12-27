import type { CalendarProps } from './parts/day-calendar';
import { whenLoaded } from './parts/when-loaded';

export const Calendar = whenLoaded<CalendarProps>(
  async () => (await import('./parts/choosing')).DayCalendar,
);
