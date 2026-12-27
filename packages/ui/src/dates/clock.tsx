import type { ClockProps } from './parts/hours-and-minutes';
import { whenLoaded } from './parts/when-loaded';

export const Clock = whenLoaded<ClockProps>(
  async () => (await import('./parts/choosing')).HoursAndMinutes,
);
