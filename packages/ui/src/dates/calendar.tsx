import { whenLoaded } from '../components/when-loaded';

import type { CalendarProps } from './parts/day-calendar';

export const Calendar = whenLoaded<CalendarProps>(
  async () => (await import('./parts/choosing')).DayCalendar,
);
