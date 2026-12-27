import type { AgentEvent } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';
import { createContext, use, useEffect, useState } from 'react';

import { PageIsShown } from '@/events/shown-age';
import { useHub } from '@/hub/hub-session';

import { agentKeys } from '../../keys';
import { useOpensAll } from '../../shown/shown-work';
import type { TimelineSource } from '../timeline-sources';

import type { Step } from './step';

const StepSource = createContext<TimelineSource | undefined>(undefined);

export const StepsFrom = StepSource.Provider;

export const staysBeforeLoading = 150;
const keptAwayFromScreen = 60_000;

type Loading = { readonly mayLoad: boolean; readonly keptFor?: number };

function useLoading(): Loading {
  const comesByItself = useOpensAll();
  const isPageShown = use(PageIsShown);
  const [hasStayed, setHasStayed] = useState(false);
  useEffect(() => {
    if (!comesByItself) return undefined;
    const timer = setTimeout(() => setHasStayed(true), staysBeforeLoading);
    return () => clearTimeout(timer);
  }, [comesByItself]);
  return comesByItself
    ? { mayLoad: hasStayed && isPageShown, keptFor: keptAwayFromScreen }
    : { mayLoad: true };
}

function useWholeEvent(event: AgentEvent | undefined, { mayLoad, keptFor }: Loading) {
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
    enabled: mayLoad && source !== undefined && event?.shortened === true,
    staleTime: 'static',
    ...(keptFor === undefined ? {} : { gcTime: keptFor }),
  });
  return { event: data ?? event, isError, refetch };
}

export function useWholeStep(step: Step) {
  const loading = useLoading();
  const started = useWholeEvent(step.started, loading);
  const ended = useWholeEvent(step.ended, loading);
  return {
    step: { ...step, started: started.event, ended: ended.event },
    failed: started.isError || ended.isError,
    retry: () => {
      if (started.isError) void started.refetch();
      if (ended.isError) void ended.refetch();
    },
  };
}
