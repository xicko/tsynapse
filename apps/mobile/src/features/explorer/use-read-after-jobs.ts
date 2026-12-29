import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef } from 'react';

import { readAgain, useJobs } from './explorer-queries';
import { hasEnded } from './job-words';

export function useReadAfterJobs(deviceId: string): void {
  const queryClient = useQueryClient();
  const { data } = useJobs(deviceId);
  const ended = data
    ?.filter(hasEnded)
    .map(({ id }) => id)
    .join(' ');
  const before = useRef<string>(undefined);
  useEffect(() => {
    const isNews = before.current !== undefined && ended !== undefined && ended !== before.current;
    before.current = ended ?? before.current;
    if (isNews) void readAgain(queryClient, deviceId);
  }, [ended, deviceId, queryClient]);
}
