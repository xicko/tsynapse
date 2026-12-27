import { whenLoaded } from '../components/when-loaded';

import type { DaysCalendarProps } from './parts/several-days';

export const DaysCalendar = whenLoaded<DaysCalendarProps>(
  async () => (await import('./parts/choosing')).SeveralDays,
);
