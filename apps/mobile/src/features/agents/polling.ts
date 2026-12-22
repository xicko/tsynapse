import { useEventsStatus } from '@/events/use-events-status';

export function usePollingWithoutEvents(interval: number): number | false {
  return useEventsStatus() === 'open' ? false : interval;
}
