import type { AgentEvent } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';
import { createContext, use } from 'react';

import { useHub } from '@/hub/hub-session';

import { agentKeys } from '../../keys';
import type { TimelineSource } from '../timeline-sources';

import type { Step } from './step';

const StepSource = createContext<TimelineSource | undefined>(undefined);

export const StepsFrom = StepSource.Provider;

function useWholeEvent(event: AgentEvent | undefined) {
  const { api } = useHub();
  const source = use(StepSource);
  const sequence = event?.sequence ?? 0;
  const { data, isError, refetch } = useQuery({
    queryKey: agentKeys.step(source?.id ?? '', sequence),
    queryFn: async ({ signal }) => {
      const range = { after: sequence - 1, limit: 1, steps: 'whole' } as const;
      const read = await source?.read(api, range, signal);
      return read?.items.find((item) => item.sequence === sequence) ?? null;
    },
    enabled: source !== undefined && event?.shortened === true,
    staleTime: 'static',
  });
  return { event: data ?? event, isError, refetch };
}

export function useWholeStep(step: Step) {
  const started = useWholeEvent(step.started);
  const ended = useWholeEvent(step.ended);
  return {
    step: { ...step, started: started.event, ended: ended.event },
    failed: started.isError || ended.isError,
    retry: () => {
      if (started.isError) void started.refetch();
      if (ended.isError) void ended.refetch();
    },
  };
}
