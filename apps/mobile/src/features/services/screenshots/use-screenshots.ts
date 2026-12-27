import { t } from '@lingui/core/macro';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';
import { use } from 'react';
import type { Screenshots } from 'tsynapse-native';

import { PageIsShown } from '@/events/shown-age';
import { useSingleMutation } from '@/queries/use-single-mutation';

import type { Computer } from './use-computers';

const stateKey = ['screenshots'];

type TurnedOn = Awaited<ReturnType<Screenshots['turnOn']>>;

export function useScreenshots(screenshots: Screenshots) {
  const queryClient = useQueryClient();
  const { data: state } = useQuery({
    queryKey: stateKey,
    queryFn: () => screenshots.read(),
    networkMode: 'always',
    enabled: use(PageIsShown),
    staleTime: 0,
    refetchInterval: 5_000,
    refetchOnWindowFocus: 'always',
  });
  const onSettled = () => queryClient.invalidateQueries({ queryKey: stateKey });
  const sending = useSingleMutation<TurnedOn, Computer>({
    mutationKey: ['screenshots-on'],
    mutationFn: ({ id, name }) => screenshots.turnOn(id, name),
    onSuccess: (result) => {
      if (result !== 'other-folder') return;
      showToast({
        title: t`That was another folder`,
        message: t`Choose the folder with the name Screenshots.`,
        tone: 'error',
      });
    },
    onSettled,
  });
  const stopping = useSingleMutation({
    mutationKey: ['screenshots-off'],
    mutationFn: (_: undefined) => screenshots.turnOff(),
    onSettled,
  });
  return {
    state,
    sendTo: sending.mutate,
    stop: () => stopping.mutate(undefined),
    isPending: sending.isPending || stopping.isPending,
  };
}
