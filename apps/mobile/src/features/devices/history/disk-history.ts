import { t } from '@lingui/core/macro';
import type { DiskHistory } from '@tsynapse/api';
import { keepPreviousData, useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { deviceKeys } from '../keys';

import { askedFor, stepOf, type Period } from './periods';
import { useLooks } from './use-looks';

const minute = 60_000;
const toldEvery = 75 * minute;

export function useDiskHistory(deviceId: string, period: Period) {
  const { api } = useHub();
  return useQuery({
    queryKey: deviceKeys.diskHistory(deviceId, period),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/nodes/{nodeId}/disk-history', {
          params: { path: { nodeId: deviceId }, query: askedFor(period) },
          signal,
        }),
      ),
    enabled: useLooks(),
    refetchInterval: stepOf(period),
    placeholderData: keepPreviousData,
    retry: false,
  });
}

export function roomOver({ from, until, disks }: DiskHistory, name: string | undefined) {
  const items = disks.find((disk) => disk.name === name)?.items ?? [];
  return {
    lines: [
      {
        name: t`Free`,
        points: items.map(({ at, freeBytes }) => ({ at: Date.parse(at), value: freeBytes })),
      },
    ],
    from: Date.parse(from),
    until: Date.parse(until),
    low: 0,
    longestStep: toldEvery,
  };
}
