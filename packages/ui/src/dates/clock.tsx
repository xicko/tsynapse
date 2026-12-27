import { whenLoaded } from '../components/when-loaded';

import type { ClockProps } from './parts/hours-and-minutes';

export const Clock = whenLoaded<ClockProps>(
  async () => (await import('./parts/choosing')).HoursAndMinutes,
);
